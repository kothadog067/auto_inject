#![feature(linkage)]

mod env;

use serde::Deserialize;
use std::ffi;
use std::ffi::{CStr, CString, OsStr};
use std::io;
use std::mem;
use std::os::unix::prelude::OsStrExt;
use std::panic;
use std::path::Path;
use std::process::{Command, Stdio};
use std::ptr;
use std::sync::atomic::{AtomicBool, Ordering};

use libc::{c_char, c_int, exit, RTLD_NEXT};
use nix::sys::signal::{sigaction, SaFlags, SigAction, SigHandler, SigSet, Signal};
use nix::unistd::alarm;

// global debug mode flag to enable debug logging in the timeout alarm handler
// DO NOT USE for any other purpose. Instead, pass debug_mode as an argument to functions.
static DEBUG_MODE: AtomicBool = AtomicBool::new(false);

// Timeout for the injection logic in seconds
const DEFAULT_TIMEOUT_SEC: u32 = 1;

std::arch::global_asm!(".symver dlsym_glibc,dlsym@GLIBC_2.17");

extern "C" {
    #[linkage = "extern_weak"]
    static dlsym:
        Option<unsafe extern "C" fn(*mut ffi::c_void, *const ffi::c_char) -> *mut ffi::c_void>;

    #[linkage = "extern_weak"]
    static dlsym_glibc:
        Option<unsafe extern "C" fn(*mut ffi::c_void, *const ffi::c_char) -> *mut ffi::c_void>;
}

static mut REAL_EXECVE: Option<
    unsafe extern "C" fn(*const c_char, *const *const c_char, *const *const c_char) -> c_int,
> = None;

// Path to the installation directory, this varies depending on whether the installer
// is packaged in deb/rpms vs OCI images.
static INSTALL_PATH: &str = env!("INSTALL_PATH");

#[derive(Debug, Clone, Copy)]
struct ExecContext {
    path: *const c_char,
    argv: *const *const c_char,
    envp: *const *const c_char,
    debug: bool,
    enabled: bool,
}

macro_rules! debugln {
    ($exec_ctx:expr, $($arg:tt)*) => {
        if $exec_ctx.debug {
            eprintln!($($arg)*);
        }
    }
}

impl ExecContext {
    fn new(path: *const c_char, argv: *const *const c_char, envp: *const *const c_char) -> Self {
        let mut debug = false;
        let mut enabled = true;

        for e in unsafe { env::EnvpIter::new(envp) } {
            let Some((k, v)) = e else {
                continue;
            };
            match k {
                b"DD_APM_INSTRUMENTATION_DEBUG" => {
                    debug = !falsy(v);
                }
                b"DD_INSTRUMENT_SERVICE_WITH_APM" => {
                    enabled = !falsy(v);
                }
                _ => {}
            }
        }

        Self {
            path,
            argv,
            envp,
            debug,
            enabled,
        }
    }
}

pub fn convert_to_char_ptr_array(strings: Vec<Vec<u8>>) -> *const *const c_char {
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
) -> c_int {
    // Call the real execve with the updated env vars
    if let Some(real_execve) = REAL_EXECVE {
        real_execve(path, argv, envp)
    } else {
        // TODO(paullgdc) use raw syscall here
        eprintln!("execve does not exist");
        exit(1)
    }
}

#[derive(Debug, Deserialize)]
struct ProcessOutput {
    #[serde(alias = "fileName")]
    filename: Vec<u8>,
    args: Vec<Vec<u8>>,
    envs: Vec<Vec<u8>>,
}

fn parse_process_output(output: &[u8]) -> Result<ProcessOutput, rmp_serde::decode::Error> {
    rmp_serde::from_slice(&output)
}

fn datadog_hook(exec_ctx: ExecContext) -> Result<ProcessOutput, io::Error> {
    let filename: &OsStr = OsStr::from_bytes(unsafe { CStr::from_ptr(exec_ctx.path).to_bytes() });
    let args: Vec<&OsStr> = unsafe { parse_args(exec_ctx.argv) };
    let envs: Vec<(&OsStr, &OsStr)> = parse_envp(exec_ctx.envp);

    debugln!(exec_ctx, "calling go processor");
    let process_path = Path::new(INSTALL_PATH).join("inject").join("process");
    if !process_path.exists() {
        debugln!(exec_ctx, "process binary not found");
        return Err(io::Error::new(
            io::ErrorKind::Other,
            "process binary not found",
        ));
    }

    let child = Command::new(process_path)
        .arg(filename)
        .args(args)
        .envs(envs.iter().copied())
        .stdout(Stdio::piped())
        .spawn()
        .inspect_err_shim(|e| debugln!(exec_ctx, "failed to spawn process: {}", e))?;

    let output = child.wait_with_output()?;
    parse_process_output(&output.stdout)
        .inspect_err_shim(|e| debugln!(exec_ctx, "failed to parse process output: {}", e))
        .map_err(|e| io::Error::new(io::ErrorKind::Other, e))
}

fn falsy(s: &[u8]) -> bool {
    matches!(s, b"false" | b"0" | b"n" | b"N" | b"FALSE")
}

/// # SAFETY:
/// This functions expects a null terminated array of null terminated
/// char arrays.
unsafe fn parse_args<'a>(argv: *const *const c_char) -> Vec<&'a OsStr> {
    let mut args: Vec<&OsStr> = vec![];
    let mut arg_ptr: *const *const c_char = argv;
    loop {
        let arg = *arg_ptr;
        if arg.is_null() {
            break;
        }
        args.push(OsStr::from_bytes(CStr::from_ptr(arg).to_bytes()));
        arg_ptr = arg_ptr.offset(1);
    }
    args
}

fn parse_envp<'a>(envp: *const *const c_char) -> Vec<(&'a OsStr, &'a OsStr)> {
    let mut env: Vec<(&OsStr, &OsStr)> = vec![];

    for e in unsafe { env::EnvpIter::new(envp) } {
        let Some((k, v)) = e else {
            continue;
        };
        env.push((OsStr::from_bytes(k), OsStr::from_bytes(v)));
    }
    env
}

extern "C" fn alarm_handler(_: c_int) {
    if DEBUG_MODE.load(Ordering::Relaxed) {
        eprintln!("handling SIGALRM, arg processing timed out")
    }
}

fn datadog_execve(
    path: *const c_char,
    argv: *const *const c_char,
    envp: *const *const c_char,
) -> Result<(CString, *const *const c_char, *const *const c_char), io::Error> {
    let exec_ctx = ExecContext::new(path, argv, envp);
    if exec_ctx.debug {
        debugln!(exec_ctx, "debug enabled");
        DEBUG_MODE.store(true, Ordering::Relaxed);
    }
    if !exec_ctx.enabled {
        debugln!(exec_ctx, "flag set, not injecting");
        return Err(io::Error::new(
            io::ErrorKind::Other,
            "injection not enabled",
        ));
    }

    debugln!(exec_ctx, "waiting...");
    let process_out = with_sigalrm(exec_ctx, || datadog_hook(exec_ctx))??;
    debugln!(exec_ctx, "done waiting!");

    let result_fn = CString::new(process_out.filename).unwrap();
    let result_args = convert_to_char_ptr_array(process_out.args);
    let result_envs = convert_to_char_ptr_array(process_out.envs);
    return Ok((result_fn, result_args, result_envs));
}

fn with_sigalrm<T, F: FnOnce() -> T>(exec_ctx: ExecContext, f: F) -> Result<T, io::Error> {
    // Set a timeout for the injection logic to make sure it doesn't
    // block the process for too long.
    //     nix::unistd doesn't provide a `ualarm` so we're stuck with seconds
    //     with the current approach :(
    let sa = SigAction::new(
        SigHandler::Handler(alarm_handler),
        SaFlags::SA_RESTART,
        SigSet::empty(),
    );

    match unsafe { sigaction(Signal::SIGALRM, &sa) } {
        Ok(_) => {
            alarm::set(DEFAULT_TIMEOUT_SEC);
        }
        Err(e) => {
            debugln!(exec_ctx, "failed to set alarm handler: {}", e);
            return Err(io::Error::from_raw_os_error(e as i32));
        }
    }
    let res = f();
    // Cancel any set alarm so that it is not called after the execve in which case the
    // signal handler will no longer exist and will likely crash the program.
    alarm::cancel();

    Ok(res)
}

#[no_mangle]
pub unsafe extern "C" fn execve(
    path: *const c_char,
    argv: *const *const c_char,
    envp: *const *const c_char,
) -> c_int {
    // Catch any panics to safely short-circuit in the case of an error.
    // Note that only unwinding panics are caught.
    let result = panic::catch_unwind(|| datadog_execve(path, argv, envp));
    match result {
        Ok(Ok((result_fn, result_args, result_envs))) => {
            sys_execve(result_fn.as_ptr(), result_args, result_envs)
        }
        _ => sys_execve(path, argv, envp),
    }
}

/// Convenience trait to have and equivalent of Result::inspect_err
/// until it gets stabilized.
trait InspectResult<T> {
    fn inspect_err_shim<F: FnOnce(&T)>(self, f: F) -> Self;
}

impl<U, V> InspectResult<V> for std::result::Result<U, V> {
    #[inline]
    fn inspect_err_shim<F: FnOnce(&V)>(self, f: F) -> Self {
        if let Err(e) = &self {
            f(e);
        }
        self
    }
}

fn find_dlsym() -> unsafe extern "C" fn(*mut ffi::c_void, *const ffi::c_char) -> *mut ffi::c_void {
    unsafe { dlsym.or(dlsym_glibc).unwrap() }
}

// This function will be called automatically when the library is loaded
#[ctor::ctor]
fn init() {
    // Load the real execve function
    unsafe {
        REAL_EXECVE = Some(mem::transmute(libc::dlsym(
            RTLD_NEXT,
            b"execve\0".as_ptr() as *const _,
        )));
    }
}
