use std::env;
use std::ffi::{CStr, OsStr};
use std::io;
use std::os::unix::ffi::OsStrExt;
use std::os::unix::process::ExitStatusExt;
use std::path::Path;
use std::process::{Command, Stdio};

use serde::Deserialize;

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
    write_memfd(parsed_output.envs);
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
    match env::var("DD_INSTRUMENT_SERVICE_WITH_APM") {
        Ok(val) => {
            if falsy(val.as_bytes()) {
                debugln!("flag set, not injecting");
                return;
            }
        }
        Err(_e) => (),
    }

    debugln!("waiting...");
    datadog_hook(libc_version);
    debugln!("done waiting!");
}

#[no_mangle]
pub fn instrument_datadog(libc_version: *const c_char) {
    let _ = std::panic::catch_unwind(|| {
        instrument_with_sigalarm(libc_version);
    });
}

use memfd;
use std::io::Write;
use memfd::Memfd;
use std::cell::RefCell;

thread_local!(static F: RefCell<Option<Memfd>> = RefCell::new(None));

fn write_memfd(envs: Vec<Env>) {
        let opts = memfd::MemfdOptions::default();
        let mfd_result = opts.create("envs");
        let mfd = match mfd_result {
            Ok(mfd) => mfd,
            Err(error) => panic!("cannot create file: {error:?}"),
        };
        let mut f = mfd.as_file();
        for env in envs.iter() {
            f.write(env.k).expect("cannot write key");
            f.write(b"=").expect("cannot write =");
            f.write(env.v).expect("cannot write val");
            f.write(b"\n").expect("cannot write newline");
        }
        f.sync_all().expect("failed to sync");
        F.replace(Some(mfd));
}


#[cfg(test)]
mod tests {
    use super::*;
    use std::path::PathBuf;
    use std::fs;

    fn dump_dir<P: AsRef<Path>>(in_p : P) {
       // read the dir
       let paths = fs::read_dir(in_p).unwrap();

       println!("dir contents:");
       for path in paths {
           if let Ok(path) = path {
               if let Ok(metadata) = fs::metadata(path.path()) {
                   if let Ok(real_path) = fs::canonicalize(path.path()) {
                       println!("{:?} {:?} {:?} {:?}", path.path(), metadata.is_symlink(), metadata.len(), real_path);
                   } else {
                       println!("{:?} {:?} {:?}", path.path(), metadata.is_symlink(), metadata.len());
                   }
               }
           }
       }
    }

    fn find_file() -> Result<PathBuf, String> {
       // read the dir
       let paths = fs::read_dir("/proc/self/fd").unwrap();

       for path in paths {
           if let Ok(path) = path {
                   // the memfd created file has no path, so that's what we're
                   // looking for
                   if let Err(_) = fs::canonicalize(path.path()) {
                       return Ok(path.path());
                   }
           }
       }
       Err("not found".to_string())
    }

    #[test]
    fn make_process_output() {
        let po = ProcessOutput {
            envs: vec![
                Env{k: "key1".as_bytes(), v: "val1".as_bytes()},
                Env{k: "key2".as_bytes(), v: "val2".as_bytes()},
                Env{k: "key3".as_bytes(), v: "val3".as_bytes()},
            ]
        };
        dump_dir("/proc/self/fd");
        write_memfd(po.envs);
        dump_dir("/proc/self/fd");

       // find the file
       if let Ok(fr) = find_file() {
           // read the file
           let contents = fs::read_to_string(fr).expect("Should have been able to read the file");
           println!("file contents:");
           println!("{contents}");
           assert_eq!(contents,"key1=val1\nkey2=val2\nkey3=val3\n");
       } else {
           panic!("no file");
       }
    }
}
