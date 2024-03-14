mod env;

use std::mem;

use libc::{c_char, c_int, dlsym, execve as libc_execve, RTLD_NEXT};

static mut REAL_EXECVE: Option<
    unsafe extern "C" fn(*const c_char, *const *const c_char, *const *const c_char) -> c_int,
> = None;

macro_rules! debug {
    ($debug_mode:expr, $($arg:tt)*) => {
        if $debug_mode {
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

fn falsy(s: &str) -> bool {
    matches!(s, "false" | "0" | "n" | "N" | "FALSE")
}

#[no_mangle]
pub unsafe extern "C" fn execve(
    path: *const c_char,
    argv: *const *const c_char,
    envp: *const *const c_char,
) -> c_int {
    let mut debug_mode = false;

    for e in env::EnvpIter::new(envp) {
        let Some((k, v)) = e else {
            continue;
        };
        match k {
            b"DD_APM_INSTRUMENTATION_DEBUG" => {
                debug_mode = !falsy(std::str::from_utf8(v).unwrap());
                debug!(debug_mode, "debug enabled")
            }
            b"DD_INSTRUMENT_SERVICE_WITH_APM" => {
                if falsy(std::str::from_utf8(v).unwrap()) {
                    debug!(debug_mode, "flag set, not injecting");
                    sys_execve(path, argv, envp);
                    return 0;
                }
            }
            _ => {}
        }
    }

    sys_execve(path, argv, envp);

    1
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
