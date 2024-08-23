use std::env;
use std::ffi::{CStr, OsStr};
use std::io;
use std::os::unix::ffi::OsStrExt;
use std::os::unix::process::ExitStatusExt;
use std::path::Path;
use std::process::{Command, Stdio};
use std::fs;
use std::time::UNIX_EPOCH;
use std::time::SystemTime;

use serde::Deserialize;

use libc::{c_char, c_int, getppid};
use nix::sys::signal::{sigaction, SaFlags, SigAction, SigHandler, SigSet, Signal};
use nix::unistd::alarm;
use rand::Rng;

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

#[derive(Debug, Deserialize)]
struct Env<'a> {
    k: &'a [u8],
    v: &'a [u8],
}

#[derive(Debug, Deserialize)]
struct ProcessOutput<'a> {
    #[serde(borrow)]
    envs: Vec<Env<'a>>,
}

fn parse_process_output<'a>(
    output: &'a [u8],
) -> Result<ProcessOutput<'a>, rmp_serde::decode::Error> {
    rmp_serde::from_slice(&output)
}

fn falsy(s: &[u8]) -> bool {
    matches!(s, b"false" | b"0" | b"n" | b"N" | b"FALSE")
}

// Implement read_to_end manually, instead of using io::Read::read_to_end because the latter
// will continue and retry reads on EINTR, which ignores signals such as sigchld and sigalrm.
// This function reads 8Kib at a time because this was previously the default.
fn read_to_end<R: io::Read>(mut r: R, buf: &mut Vec<u8>) -> io::Result<usize> {
    const DEFAULT_READ: usize = 8192;

    let start_len = buf.len();
    let mut cursor: usize = start_len;

    loop {
        // Make sure we always have more than DEFAULT_READ bytes available at the end of the buffer
        if buf.len() - cursor < DEFAULT_READ {
            buf.resize(cursor + DEFAULT_READ, 0);
        }

        // read until error or EOF
        let read = match r.read(&mut buf[cursor..]) {
            Ok(r) => r,
            Err(e) => {
                buf.truncate(cursor);
                return Err(e);
            }
        };
        if read == 0 {
            break;
        }
        cursor += read;
    }
    buf.truncate(cursor);
    Ok(cursor - start_len)
}

extern "C" fn alarm_handler(_: c_int) {
    debugln!("handling SIGALRM, arg processing timed out")
}

fn inject_process(libc_version: *const c_char) -> io::Result<Vec<u8>> {
    let path = match env::current_exe() {
        Ok(exe_path) => {
            debugln!("executable Path: {}", exe_path.display());
            exe_path.into_os_string()
        }
        Err(e) => {
            debugln!("failed to get executable path: {}", e);
            return Err(e);
        }
    };

    debugln!("calling go processor");
    let process_path = Path::new(INSTALL_PATH).join("inject").join("process");
    let mut cmd = Command::new(process_path);
    cmd.arg("inject")
        .arg(OsStr::from_bytes(unsafe {
            CStr::from_ptr(libc_version).to_bytes()
        }))
        .arg(path);

    for arg in env::args_os() {
        cmd.arg(&arg);
    }

    cmd.stdin(Stdio::piped())
        .stdout(Stdio::piped())
        .stderr(if debug_enabled() {
            Stdio::inherit()
        } else {
            Stdio::null()
        })
        .env("DD_INSTRUMENT_SERVICE_WITH_APM", "false");

    let (mut child, output) = with_sigalrm(|| {
        let mut child = cmd.spawn()?;
        let mut output = Vec::new();

        // Close stdin before doing anything to make sure the inject process is nit stuck waiting on it.
        drop(child.stdin.take());
        if let Some(mut stdout) = child.stdout.take() {
            // Read stdout to end
            let _ = read_to_end(&mut stdout, &mut output)
                .inspect_err(|e| debugln!("received err while waiting on output: {e}"));
        }
        Ok((child, output))
    })
    .and_then(|r| r)
    .inspect_err(|e| debugln!("Failed to get inject process output: {e}"))?;

    // Send a sigkill to the inject process and ignore any error
    if let Err(e) = child.kill() {
        debugln!("Error sending sigkill to inject process: {e}")
    }

    // Since we sent a sigkill this will not block
    let status = child.wait()?;
    if !status.success() {
        if let Some(code) = status.code() {
            debugln!("command failed terminated with error code: {}", code);
        } else {
            debugln!("command failed terminated by signal: {:?}", status.signal());
        }
    }

    Ok(output)
}

fn datadog_hook(libc_version: *const c_char) {
    let stdout = match inject_process(libc_version) {
        Ok(stdout) => stdout,
        Err(e) => {
            debugln!("Failed to get inject process output: {e}");
            return;
        }
    };
    let parsed_output = match parse_process_output(&stdout) {
        Ok(o) => o,
        Err(e) => {
            debugln!("failed to parse process output: {}", e);
            return;
        }
    };
    for env in parsed_output.envs.iter() {
        env::set_var(OsStr::from_bytes(&env.k), OsStr::from_bytes(&env.v));
    }
}

fn with_sigalrm<T, F: FnOnce() -> T>(f: F) -> io::Result<T> {
    // Set a timeout for the injection logic to make sure it doesn't
    // block the process for too long.
    //     nix::unistd doesn't provide a `ualarm` so we're stuck with seconds
    //     with the current approach :(
    let sa = SigAction::new(
        SigHandler::Handler(alarm_handler),
        SaFlags::empty(),
        SigSet::empty(),
    );

    let previous_sigaction = match unsafe { sigaction(Signal::SIGALRM, &sa) } {
        Ok(old) => old,
        Err(e) => {
            debugln!("failed to set alarm handler: {}", e);
            return Err(e.into());
        }
    };

    alarm::set(DEFAULT_TIMEOUT_SEC);

    // DeferGuard implements a drop function that cancels the alarm
    // and remove the signal handler.
    // This is called when the struct is dropped at the end of this function scope, even if
    // we are unwinding the stack because of a panic.
    struct DeferGuard {
        previous_sigaction: SigAction,
    }
    impl Drop for DeferGuard {
        fn drop(&mut self) {
            // Cancel the alarm
            alarm::cancel();
            // Restore the previous signal handler to keep original process behaviour
            if let Err(e) = unsafe { sigaction(Signal::SIGALRM, &self.previous_sigaction) } {
                debugln!("failed to restore previous alarm handler: {}", e);
            }
        }
    }
    let _defer_guard = DeferGuard { previous_sigaction };

    let start = debug_enabled().then(std::time::Instant::now);
    let res = f();
    if let Some(start) = start {
        let end = std::time::Instant::now();
        debugln!("Operation took {}ms", end.duration_since(start).as_millis())
    }
    Ok(res)
}

static mut DEBUG_LEVEL: i32 = 0;

fn instrument_with_sigalarm(libc_version: *const c_char) {
    match env::var("DD_APM_INSTRUMENTATION_DEBUG") {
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
    setup_trace_envs();

    debugln!("waiting...");
    datadog_hook(libc_version);
    debugln!("done waiting!");
}

fn setup_trace_envs() {
    if env::var("DD_TRACE_PROCESS").is_err() {
        return;
    }
    if env::var("DD_TRACE_ID").is_err() {
        let trace_id: u64 = rand::thread_rng().gen();
        let trace_id_str = trace_id.to_string();
        env::set_var("DD_TRACE_ID", trace_id_str);
    }
    match env::var("DD_ROOT_PID") {
        Ok(_) => (),
        Err(_) => {
            let parent_pid = unsafe { getppid() };
            env::set_var("DD_ROOT_PID", parent_pid.to_string());
            set_offset();
        }
    }
}

fn set_offset() {
   let now = match SystemTime::now().duration_since(UNIX_EPOCH) {
        Ok(duration) => duration.as_nanos(),
        Err(e) => {
            debugln!("Failed to get current time: {}", e);
            return;
        }
    };
    let stat_content = match fs::read_to_string("/proc/self/stat") {
        Ok(content) => content,
        Err(e) => {
            debugln!("Failed to read /proc/self/stat: {}", e);
            return;
        }
    };
    let stat_parts: Vec<&str> = stat_content.split_whitespace().collect();
       let start_time_ticks: u64 = match stat_parts.get(21) {
        Some(&start_time_str) => match start_time_str.parse() {
            Ok(ticks) => ticks,
            Err(e) => {
                debugln!("Failed to parse start time ticks: {}", e);
                return;
            }
        },
        None => {
            debugln!("Failed to find start time ticks in /proc/self/stat");
            return;
        }
    };

    let clk_tck = unsafe { libc::sysconf(libc::_SC_CLK_TCK) as u64 };
    let offset = now - (u128::from(start_time_ticks) * 1_000_000_000) / u128::from(clk_tck);

    env::set_var("DD_OFFSET", offset.to_string());
    env::set_var("DD_SC_CLK_TCK", clk_tck.to_string());
}

fn get_parent_id() -> String {
    let root_pid = env::var("DD_ROOT_PID").unwrap_or_else(|_| "0".to_string());
    let parent_pid = unsafe { getppid() };
    let str_ppid = parent_pid.to_string();
    if str_ppid == root_pid {
        "0".to_string()
    } else {
        str_ppid
    }
}

fn post_process_span() {
    match env::var("DD_APM_INSTRUMENTATION_DEBUG") {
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
    let process_path = Path::new(INSTALL_PATH).join("inject").join("process");
    let mut cmd = Command::new(process_path);
    cmd.arg("trace")
        .stdin(Stdio::piped())
        .stdout(Stdio::piped())
        .stderr(if debug_enabled() {
            Stdio::inherit()
        } else {
            Stdio::null()
        })
        .env("DD_PARENT_PID", get_parent_id())
    ;

    let mut child = match cmd.spawn() {
        Ok(child) => child,
        Err(e) => {
            debugln!("Failed to start process: {}", e);
            return;
        }
    };
    let exit_status = match child.wait() {
        Ok(status) => status,
        Err(e) => {
            debugln!("Failed to wait on process: {}", e);
            return;
        }
    };

    if exit_status.success() {
        debugln!("Process completed successfully.");
    } else {
        match exit_status.code() {
            Some(code) => debugln!("Process exited with error code: {}", code),
            None => debugln!("Process terminated by signal."),
        }
    }

}

#[no_mangle]
pub fn instrument_datadog(libc_version: *const c_char) {
    let _ = std::panic::catch_unwind(|| {
        instrument_with_sigalarm(libc_version);
    });
}

#[no_mangle]
pub fn trace_datadog() {
    let _ = std::panic::catch_unwind(|| {
        post_process_span();
    });
}
