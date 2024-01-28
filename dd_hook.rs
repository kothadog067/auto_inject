use std::ffi::CStr;
use std::ffi::CString;
use std::mem;
use std::ptr;

use libc::{c_char, c_int, dlsym, execve as libc_execve, geteuid, RTLD_NEXT};
use log::{debug, info, warn, Level, Metadata, Record};
use nix::sys::signal::{sigaction, SaFlags, SigAction, SigHandler, SigSet, Signal};
use nix::unistd::alarm;

static mut REAL_EXECVE: Option<
    unsafe extern "C" fn(*const c_char, *const *const c_char, *const *const c_char) -> c_int,
> = None;

// Timeout for the injection logic in seconds
static DEFAULT_TIMEOUT_SEC: u32 = 1;

static mut _PATH: *const c_char = ptr::null();
static mut _ARGV: *const *const c_char = ptr::null();
static mut _ENVP: *const *const c_char = ptr::null();

struct SimpleLogger;
impl log::Log for SimpleLogger {
    fn enabled(&self, metadata: &Metadata) -> bool {
        metadata.level() <= Level::Debug
    }

    fn log(&self, record: &Record) {
        // TODO? to avoid the injector polluting the stdout of a process
        // we could log to a file and only output something like:
        //      "something went wrong, see /path/to/log/file"
        if self.enabled(record.metadata()) {
            println!("ddinject: {} - {}", record.level(), record.args());
        }
    }

    fn flush(&self) {}
}

fn init_logger(envs: &Vec<String>) {
    // Initialize the logger
    if let Err(_) = log::set_logger(&SimpleLogger) {
        eprintln!("ddinject: failed to initialize logger");
        return;
    }

    let log_level = envs.iter().find(|s| s.starts_with("DD_INJECT_LOG_LEVEL="));
    if let Some(level) = log_level {
        let level = level.split("=").last().unwrap();
        match level {
            "debug" => log::set_max_level(log::LevelFilter::Debug),
            "info" => log::set_max_level(log::LevelFilter::Info),
            "warn" => log::set_max_level(log::LevelFilter::Warn),
            "error" => log::set_max_level(log::LevelFilter::Error),
            _ => log::set_max_level(log::LevelFilter::Info),
        }
    } else {
        log::set_max_level(log::LevelFilter::Warn);
    }
}

// Configuration object
#[derive(Debug)]
struct Config {
    timeout: u32,
    installation_path: String,
}

impl Config {
    fn new() -> Config {
        Config {
            timeout: DEFAULT_TIMEOUT_SEC,
            installation_path: String::from("/opt/datadog/apm/library"),
        }
    }
}

fn convert_to_vec_of_strings(ptr: *const *const std::os::raw::c_char) -> Vec<String> {
    // Safety: Ensure that the input pointer is not null
    if ptr.is_null() {
        return Vec::new();
    }

    // Safety: Dereference the outer pointer to get an array of *const c_char
    let mut current_ptr = ptr;
    let mut result = Vec::new();

    // Iterate over the array until a null pointer is encountered
    while !current_ptr.is_null() {
        // Safety: Dereference the inner pointer to get a *const c_char
        let c_str_ptr = unsafe { *current_ptr };
        if c_str_ptr.is_null() {
            break;
        }

        // Safety: Convert the *const c_char to a CStr
        let c_str = unsafe { CStr::from_ptr(c_str_ptr) };

        // Convert the CStr to a Rust String and append it to the result vector
        result.push(c_str.to_string_lossy().into_owned());

        // Move to the next pointer in the array
        current_ptr = unsafe { current_ptr.add(1) };
    }

    result
}
fn convert_to_char_ptr_array(strings: Vec<String>) -> *const *const c_char {
    // Allocate memory for an array of *mut c_char
    let mut char_ptr_array: Vec<*mut c_char> = Vec::with_capacity(strings.len() + 1); // +1 for the null pointer

    // Convert each string to a CString and store its *mut c_char in the array
    for s in strings {
        let c_str = CString::new(s).expect("CString::new failed");
        let c_str_ptr = c_str.into_raw();
        char_ptr_array.push(c_str_ptr);
    }

    // Add a null pointer at the end of the array to indicate the end
    char_ptr_array.push(ptr::null_mut());

    // Transfer ownership of the Vec to a Box to prevent its deallocation
    let boxed_array = char_ptr_array.into_boxed_slice();

    // Get a raw pointer to the boxed slice
    let raw_ptr = Box::into_raw(boxed_array) as *const *const c_char;

    raw_ptr
}

fn datadog_hook(config: Config, mut envs: Vec<String>) -> Vec<String> {
    // Add the datadog agent env vars
    envs.push(String::from(
        "DD_TRACE_AGENT_URL=unix:///opt/datadog/apm/inject/run/apm.socket",
    ));
    envs.push(format!("PYTHONPATH={}/python", config.installation_path));
    envs
}

unsafe fn sys_execve(path: *const c_char, argv: *const *const c_char, envp: *const *const c_char) {
    // Call the real execve with the updated env vars
    if let Some(real_execve) = REAL_EXECVE {
        real_execve(path, argv, envp);
    } else {
        // If for some reason the real execve function is not available,
        // calling libc::execve directly is also an option.
        libc_execve(path, argv, envp);
    }
}

extern "C" fn alarm_handler(_: nix::libc::c_int) {
    warn!(
        "injector timeout ({} seconds) reached, aborting",
        DEFAULT_TIMEOUT_SEC
    );
    unsafe {
        sys_execve(_PATH, _ARGV, _ENVP);
    }
}

#[no_mangle]
pub unsafe extern "C" fn execve(
    path: *const c_char,
    argv: *const *const c_char,
    envp: *const *const c_char,
) -> c_int {
    _PATH = path;
    _ARGV = argv;
    _ENVP = envp;

    // Set a timeout for the injection logic to make sure it doesn't
    // block the process for too long.
    //     nix::unistd doesn't provide a `ualarm` so we're stuck to seconds
    //     with the current approach :(
    alarm::set(DEFAULT_TIMEOUT_SEC);

    // Convert the envp to a Rust type for safety and convenience
    let mut envs: Vec<String> = convert_to_vec_of_strings(envp);

    // Initialize the logger
    // ENSURE TO DO AS LITTLE AS POSSIBLE ABOVE THIS LINE SO THAT LOGS
    // ARE NOT LOST.
    init_logger(&envs);

    // If the user is not root then assume the process should be instrumented
    if geteuid() != 0 {
        info!("instrumenting process");
        let config = Config::new();
        envs = datadog_hook(config, envs.clone());
    } else {
        info!("skipping hook for root process");
    }

    debug!("updated_envp: {:?}", envs);

    sys_execve(path, argv, convert_to_char_ptr_array(envs));
    // The control should never reach here if execve is successful.
    // You can handle errors or return values as needed.
    0
}

// This function will be called automatically when the library is loaded
#[ctor::ctor]
fn init() {
    // Load the real execve function
    let sa = SigAction::new(
        SigHandler::Handler(alarm_handler),
        SaFlags::SA_RESTART,
        SigSet::empty(),
    );
    unsafe {
        REAL_EXECVE = Some(mem::transmute(dlsym(
            RTLD_NEXT,
            b"execve\0".as_ptr() as *const _,
        )));
        match sigaction(Signal::SIGALRM, &sa) {
            Ok(_) => {
                debug!("set alarm handler");
            }
            Err(e) => {
                eprintln!("failed to set alarm handler: {}", e);
            }
        }
    }
}
