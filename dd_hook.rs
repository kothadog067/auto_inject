mod env;

use std::mem;
use std::process::Command;

use libc::{c_char, c_int, dlsym, RTLD_NEXT};
use uuid::Uuid;

static mut REAL_EXECVE: Option<
    unsafe extern "C" fn(*const c_char, *const *const c_char, *const *const c_char) -> c_int,
> = None;

macro_rules! debugln {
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
    }
    panic!("execve failed");
}

#[derive(Debug)]
struct ProcessOutput {
    args: Vec<String>,
    envs: Vec<String>,
}

#[derive(Debug)]
enum ProcessReturn {
    ErrorCode(i32),
}

fn datadog_hook(debug: bool, filename: &str, args: Vec<&str>, envs: Vec<(&str, &str)>) {
    let guid = Uuid::new_v4().to_string();
    let mut process_args: Vec<&str> = vec![guid.as_str(), filename];
    for arg in args.iter() {
        process_args.push(arg);
    }

    debugln!(debug, "calling go processor");
    let child = Command::new("/opt/datadog/apm/inject/process")
        .args(&process_args)
        .envs(envs.clone())
        .spawn()
        .expect("failed to spawn ddprocess")
        .wait();
    debugln!(debug, "done with go process");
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
        let c_str = unsafe { std::ffi::CStr::from_ptr(arg) };
        let str_slice = c_str.to_str().unwrap();
        args.push(str_slice);
        i += 1;
    }
    args
}

#[no_mangle]
pub unsafe extern "C" fn execve(
    path: *const c_char,
    argv: *const *const c_char,
    envp: *const *const c_char,
) -> c_int {
    let filename = std::ffi::CStr::from_ptr(path).to_str().unwrap();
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
                debugln!(debug_mode, "debug enabled")
            }
            "DD_INSTRUMENT_SERVICE_WITH_APM" => {
                enabled = !falsy(strv);
            }
            _ => {}
        }
    }

    if !enabled {
        debugln!(debug_mode, "flag set, not injecting");
        sys_execve(path, argv, envp);
        return 0;
    }

    datadog_hook(debug_mode, filename, args, env);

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
