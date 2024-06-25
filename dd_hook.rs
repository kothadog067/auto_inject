use serde::Deserialize;
use std::env::{args_os, current_exe, set_var, var, vars_os};
use std::ffi::{CString, OsStr, OsString};
use std::os::unix::ffi::OsStrExt;
use std::path::Path;
use std::process::{Command, Output, Stdio};
use std::ptr;

use libc::{c_char, c_int};
use nix::sys::signal::{sigaction, SaFlags, SigAction, SigHandler, SigSet, Signal};
use nix::unistd::alarm;

#[cfg(not(unix))]
compile_error!("This platform is not supported.");

// Timeout for the injection logic in seconds
const DEFAULT_TIMEOUT_SEC: u32 = 1;

// Path to the installation directory, this varies depending on whether the installer
// is packaged in deb/rpms vs OCI images.
static INSTALL_PATH: &str = env!("INSTALL_PATH");

macro_rules! debugln {
    ($($arg:tt)*) => {
        if debug_enabled() {
            eprintln!($($arg)*);
        }
    }
}

fn debug_enabled() -> bool {
    unsafe { DEBUG_LEVEL > 0 }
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

#[derive(Debug, Deserialize)]
struct ProcessOutput {
    envs: Vec<Vec<u8>>,
}

fn parse_process_output(output: &[u8]) -> Result<ProcessOutput, rmp_serde::decode::Error> {
    rmp_serde::from_slice(&output)
}

fn falsy(s: &[u8]) -> bool {
    matches!(s, b"false" | b"0" | b"n" | b"N" | b"FALSE")
}

extern "C" fn alarm_handler(_: c_int) {
    debugln!("handling SIGALRM, arg processing timed out")
}

fn datadog_hook() {
    let path: OsString;
    match current_exe() {
        Ok(exe_path) => {
            debugln!("executable Path: {}", exe_path.display());
            path = exe_path.into_os_string();
        }
        Err(e) => {
            debugln!("failed to get executable path: {}", e);
            return;
        }
    }
    let argv: Vec<OsString> = args_os().collect();
    let envp: Vec<(OsString, OsString)> = vars_os().collect();

    debugln!("calling go processor");
    let process_path = Path::new(INSTALL_PATH).join("inject").join("process");
    if !process_path.exists() {
        debugln!("process binary not found");
        return;
    }
    // stderr only on debug mode
    let stderr = if debug_enabled() {
        Stdio::inherit()
    } else {
        Stdio::null()
    };
    let child = Command::new(process_path)
        .arg(path)
        .args(argv)
        .envs(envp)
        .stdin(Stdio::piped())
        .stdout(Stdio::piped())
        .stderr(stderr)
        .spawn();

    let output: Output;
    match child {
        Ok(child_output) => {
            let res_output = child_output.wait_with_output();
            match res_output {
                Ok(o) => output = o,
                Err(e) => {
                    debugln!("failed to wait for process: {}", e);
                    return;
                }
            }
        }
        Err(e) => {
            debugln!("failed to spawn process: {}", e);
            return;
        }
    };
    if !output.status.success() {
        let stderr = String::from_utf8_lossy(&output.stderr); // Decode the stderr to a string.
        if let Some(code) = output.status.code() {
            // Extract the exit code if available.
            debugln!("command executed with failing error code: {}", code);
            debugln!("error output: {}", stderr); // Print the error output.
            return;
        } else {
            debugln!("command terminated by signal");
            debugln!("error output: {}", stderr);
            return;
        }
    }
    let parsed_output: ProcessOutput;
    match parse_process_output(&output.stdout) {
        Ok(o) => parsed_output = o,
        Err(e) => {
            debugln!("failed to parse process output: {}", e);
            return;
        }
    }
    for env in parsed_output.envs.iter() {
        // Convert Vec<u8> to OsString
        if let Some((key, value)) = split_env(env) {
            set_var(key, value);
        } else {
            debugln!("invalid format for environment variable: {:?}", env);
        }
    }
}

fn split_env(bytes: &Vec<u8>) -> Option<(&OsStr, &OsStr)> {
    if let Some(pos) = bytes.iter().position(|&b| b == b'=') {
        let (left, right) = bytes.split_at(pos);
        let right = &right[1..]; // Skip the delimiter
        Some((OsStr::from_bytes(left), OsStr::from_bytes(right)))
    } else {
        None
    }
}

fn with_sigalrm<T, F: FnOnce() -> T>(f: F) {
    // Set a timeout fo/ the injection logic to make sure it doesn't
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
            debugln!("failed to set alarm handler: {}", e);
            return;
        }
    }
    f();
    // Cancel any set alarm so that it is not called after the execve in which case the
    // signal handler will no longer exist and will likely crash the program.
    alarm::cancel();
}

static mut DEBUG_LEVEL: i32 = 0;

fn instrument_with_sigalarm() {
    match var("DD_APM_INSTRUMENTATION_DEBUG") {
        Ok(val) => {
            if !falsy(val.as_bytes()) {
                unsafe {
                    DEBUG_LEVEL = 1;
                }
                debugln!("debug mode enabled");
            }
        }
        Err(_e) => (),
    }
    match var("DD_INSTRUMENT_SERVICE_WITH_APM") {
        Ok(val) => {
            if falsy(val.as_bytes()) {
                debugln!("flag set, not injecting");
                return;
            }
        }
        Err(_e) => (),
    }

    debugln!("waiting...");
    with_sigalrm(|| datadog_hook());
    debugln!("done waiting!");
}

#[no_mangle]
pub fn instrument_datadog() {
    let _ = std::panic::catch_unwind(|| {
        instrument_with_sigalarm();
    });
}
