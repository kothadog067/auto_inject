mod env;

use serde::Deserialize;
use serde_json;
use std::ffi::{CStr, CString};
use std::mem;
use std::panic;
use std::path::Path;
use std::process::{Command, Stdio};
use std::ptr;

use libc::{c_char, c_int, dlsym, RTLD_NEXT};
use nix::sys::signal::{sigaction, SaFlags, SigAction, SigHandler, SigSet, Signal};
use nix::unistd::alarm;

// global debug mode flag to enable debug logging in the timeout alarm handler
// DO NOT USE for any other purpose. Instead, pass debug_mode as an argument to functions.
static mut DEBUG_MODE: bool = false;

// Timeout for the injection logic in seconds
static DEFAULT_TIMEOUT_SEC: u32 = 1;
static mut PATH: *const c_char = ptr::null();
static mut ARGV: *const *const c_char = ptr::null();
static mut ENVP: *const *const c_char = ptr::null();

static mut REAL_EXECVE: Option<
    unsafe extern "C" fn(*const c_char, *const *const c_char, *const *const c_char) -> c_int,
> = None;

static INSTALL_PATH: &str = env!("INSTALL_PATH");

macro_rules! debugln {
    ($debug_mode:expr, $($arg:tt)*) => {
        if $debug_mode {
            eprintln!($($arg)*);
        }
    }
}

macro_rules! fatalln {
    ($debug_mode:expr, $($arg:tt)*) => {{
        if $debug_mode {
            eprintln!($($arg)*);
        }
        unsafe { short_circuit(); }
    }}
}

pub fn convert_to_char_ptr_array(strings: Vec<String>) -> *const *const c_char {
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

unsafe fn sys_execve(
    path: *const c_char,
    argv: *const *const c_char,
    envp: *const *const c_char,
) -> ! {
    // Call the real execve with the updated env vars
    if let Some(real_execve) = REAL_EXECVE {
        real_execve(path, argv, envp);
    }
    panic!("execve failed");
}

// Short circuit the execve call and call the real execve with the original arguments and
// environment.
unsafe fn short_circuit() -> ! {
    sys_execve(PATH, ARGV, ENVP);
}

#[derive(Debug, Deserialize)]
struct ProcessOutput {
    #[serde(alias = "fileName")]
    filename: String,
    args: Vec<String>,
    envs: Vec<String>,
}

fn parse_process_output(
    output: String,
) -> Result<(String, Vec<String>, Vec<String>), serde_json::Error> {
    let output: Result<ProcessOutput, serde_json::Error> = serde_json::from_str(&output);
    output.map(|o| (o.filename, o.args, o.envs))
}

fn datadog_hook(
    debug: bool,
    filename: &str,
    args: Vec<&str>,
    envs: Vec<(&str, &str)>,
) -> (String, Vec<String>, Vec<String>) {
    let mut process_args: Vec<&str> = vec![filename];
    for arg in args.iter() {
        process_args.push(arg);
    }

    debugln!(debug, "calling go processor");
    let process_path = Path::new(INSTALL_PATH).join("inject").join("process");
    if !process_path.exists() {
        fatalln!(debug, "process binary not found");
    }

    let child = Command::new(process_path)
        .args(&process_args)
        .envs(envs.clone())
        .stdout(Stdio::piped())
        .spawn();

    match child {
        Ok(child) => match child.wait_with_output() {
            Ok(output) => match String::from_utf8(output.stdout) {
                Ok(output) => match parse_process_output(output) {
                    Ok((out_filename, args, envs)) => {
                        return (out_filename, args, envs);
                    }
                    Err(e) => {
                        fatalln!(debug, "failed to parse process output: {}", e);
                    }
                },
                Err(e) => {
                    fatalln!(debug, "failed to parse utf-8 output: {}", e);
                }
            },
            Err(e) => {
                fatalln!(debug, "failed to parse output: {}", e);
            }
        },
        Err(e) => {
            fatalln!(debug, "failed to wait for child: {}", e);
        }
    }
}

fn falsy(s: &str) -> bool {
    matches!(s, "false" | "0" | "n" | "N" | "FALSE")
}

fn parse_args<'a>(argv: *const *const c_char) -> Vec<&'a str> {
    let mut args: Vec<&str> = vec![];
    let mut i = 0;
    loop {
        let arg = unsafe { *argv.offset(i) };
        if arg.is_null() {
            break;
        }
        let c_str = unsafe { CStr::from_ptr(arg) };
        let str_slice = c_str.to_str().unwrap();
        args.push(str_slice);
        i += 1;
    }
    args
}

extern "C" fn alarm_handler(_: c_int) {
    unsafe {
        debugln!(DEBUG_MODE, "timed out");
        sys_execve(PATH, ARGV, ENVP);
    }
}

unsafe fn datadog_execve(
    path: *const c_char,
    argv: *const *const c_char,
    envp: *const *const c_char,
) -> (CString, *const *const c_char, *const *const c_char) {
    let mut debug_mode = false;
    let mut enabled = true;
    let mut env: Vec<(&str, &str)> = vec![];
    let args: Vec<&str> = parse_args(argv);

    for e in env::EnvpIter::new(envp) {
        let Some((k, v)) = e else {
            continue;
        };
        let strk = std::str::from_utf8(k).unwrap();
        let strv = std::str::from_utf8(v).unwrap();
        env.push((strk, strv));
        match strk {
            "DD_APM_INSTRUMENTATION_DEBUG" => {
                debug_mode = !falsy(strv);
                DEBUG_MODE = debug_mode;
                debugln!(debug_mode, "debug enabled")
            }
            "DD_INSTRUMENT_SERVICE_WITH_APM" => {
                enabled = !falsy(strv);
            }
            _ => {}
        }
    }

    // Set a timeout for the injection logic to make sure it doesn't
    // block the process for too long.
    //     nix::unistd doesn't provide a `ualarm` so we're stuck with seconds
    //     with the current approach :(
    let sa = SigAction::new(
        SigHandler::Handler(alarm_handler),
        SaFlags::SA_RESTART,
        SigSet::empty(),
    );
    match sigaction(Signal::SIGALRM, &sa) {
        Ok(_) => {
            alarm::set(DEFAULT_TIMEOUT_SEC);
        }
        Err(e) => {
            fatalln!(debug_mode, "failed to set alarm handler: {}", e);
        }
    }

    if !enabled {
        debugln!(debug_mode, "flag set, not injecting");
        short_circuit();
    }

    let filename = CStr::from_ptr(path).to_str().unwrap();
    debugln!(debug_mode, "waiting...");
    let (result_fn, result_args, result_env) = datadog_hook(debug_mode, filename, args, env);
    debugln!(debug_mode, "done waiting!");

    let result_fn = CString::new(result_fn).unwrap();
    let result_args = convert_to_char_ptr_array(result_args);
    let result_envs = convert_to_char_ptr_array(result_env);
    return (result_fn, result_args, result_envs);
}

#[no_mangle]
pub unsafe extern "C" fn execve(
    path: *const c_char,
    argv: *const *const c_char,
    envp: *const *const c_char,
) -> c_int {
    PATH = path;
    ARGV = argv;
    ENVP = envp;

    // Catch any panics to safely short-circuit in the case of an error.
    let result = panic::catch_unwind(|| {
        let (result_fn, args, envs) = datadog_execve(path, argv, envp);

        // Cancel any set alarm so that it is not called after the execve in which case the
        // signal handler will no longer exist and will likely crash the program.
        alarm::cancel();

        (result_fn, args, envs)
    });
    match result {
        Ok((result_fn, result_args, result_envs)) => {
            sys_execve(result_fn.as_ptr(), result_args, result_envs);
        }
        Err(_) => {
            short_circuit();
        }
    }
}

// This function will be called automatically when the library is loaded
#[ctor::ctor]
fn init() {
    // Load the real execve function
    unsafe {
        REAL_EXECVE = Some(mem::transmute(dlsym(
            RTLD_NEXT,
            b"execve\0".as_ptr() as *const _,
        )));
    }
}
