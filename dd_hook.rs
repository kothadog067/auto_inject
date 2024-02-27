mod ffi_util;

use std::mem;
use std::ptr;

use libc::{c_char, c_int, dlsym, execve as libc_execve, RTLD_NEXT};
use nix::sys::signal::{sigaction, SaFlags, SigAction, SigHandler, SigSet, Signal};

static mut REAL_EXECVE: Option<
    unsafe extern "C" fn(*const c_char, *const *const c_char, *const *const c_char) -> c_int,
> = None;

// Timeout for the injection logic in seconds
static DEFAULT_TIMEOUT_SEC: u32 = 1;

static INSTRUMENT_ENV_VAR: &str = "DD_INSTRUMENT_SERVICE_WITH_APM";
static DEBUG_ENV_VAR: &str = "DD_APM_INSTRUMENTATION_DEBUG";
static mut DEBUG_MODE: bool = false;

static mut _PATH: *const c_char = ptr::null();
static mut _ARGV: *const *const c_char = ptr::null();
static mut _ENVP: *const *const c_char = ptr::null();

macro_rules! debug {
    ($($arg:tt)*) => {
        if unsafe { DEBUG_MODE } {
            eprintln!($($arg)*);
        }
    }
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

fn falsy(s: &String) -> bool {
    s == "false" || s == "0"
}


fn getenv(envs: &Vec<(String, String)>, key: &str) -> Option<String> {
    envs.iter()
        .find(|(k, _)| k == key)
        .map(|(_, v)| v.to_owned())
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

    // Convert the envp to a Rust type for safety and convenience
    let envs = match ffi_util::parse_envp(envp) {
        Ok(envs) => envs,
        Err(_e) => {
            sys_execve(path, argv, envp);
            return 1;
        }
    };

    // Enable debug mode as soon as possible to get debug logs
    if let Some(enabled) = getenv(&envs, DEBUG_ENV_VAR) {
        unsafe {
            DEBUG_MODE = !falsy(&enabled);
        }
        debug!("debug enabled")
    }

    if let Some(enabled) = getenv(&envs, INSTRUMENT_ENV_VAR) {
        if falsy(&enabled) {
            debug!("flag set, not injecting");
            sys_execve(path, argv, envp);
            return 0;
        }
    }

    sys_execve(path, argv, envp);

    1
}

// This function will be called automatically when the library is loaded
#[ctor::ctor]
fn init() {
    let sa = SigAction::new(
        SigHandler::Handler(alarm_handler),
        SaFlags::SA_RESTART,
        SigSet::empty(),
    );

    // Load the real execve function
    unsafe {
        REAL_EXECVE = Some(mem::transmute(dlsym(
            RTLD_NEXT,
            b"execve\0".as_ptr() as *const _,
        )));
        match sigaction(Signal::SIGALRM, &sa) {
            Ok(_) => {}
            Err(e) => {
                eprintln!("failed to set alarm handler: {}", e);
            }
        }
    }
}
