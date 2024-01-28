mod deny;
mod ffi_util;
mod logging;

use std::mem;
use std::ptr;

use crate::logging::update_log_level;
use libc::{c_char, c_int, dlsym, execve as libc_execve, geteuid, RTLD_NEXT};
use log::{debug, info, warn};
use nix::sys::signal::{sigaction, SaFlags, SigAction, SigHandler, SigSet, Signal};
use nix::unistd::alarm;
use serde_yaml;

static mut REAL_EXECVE: Option<
    unsafe extern "C" fn(*const c_char, *const *const c_char, *const *const c_char) -> c_int,
> = None;

// Timeout for the injection logic in seconds
static DEFAULT_TIMEOUT_SEC: u32 = 1;
static DEFAULT_CONFIG_PATH: &str = "/etc/datadog-agent/inject/config.yaml";
static LOG_LEVEL_ENV_VAR: &str = "DD_INJECT_LOG_LEVEL";

static mut _PATH: *const c_char = ptr::null();
static mut _ARGV: *const *const c_char = ptr::null();
static mut _ENVP: *const *const c_char = ptr::null();

// Configuration object
#[derive(Debug)]
struct Config {
    timeout: u32,
    installation_path: String,
    log_level: String,
    log_files: Vec<String>,
}

impl Config {
    fn new() -> Config {
        Config {
            timeout: DEFAULT_TIMEOUT_SEC,
            installation_path: String::from("/opt/datadog/apm/library"),
            log_level: String::from("warn"),
            log_files: vec![String::from("stderr")],
        }
    }

    fn resolve_config() -> Config {
        let mut config = Config::new();
        let config_path = DEFAULT_CONFIG_PATH;
        let config_file = std::fs::File::open(config_path);
        if let Ok(file) = config_file {
            let reader = std::io::BufReader::new(file);
            let yaml: serde_yaml::Value = serde_yaml::from_reader(reader).unwrap();
            if let Some(timeout) = yaml["timeout"].as_i64() {
                config.timeout = timeout as u32;
            }
            if let Some(installation_path) = yaml["installation_path"].as_str() {
                config.installation_path = String::from(installation_path);
            }
        } else {
            warn!(
                "failed to read config file '{}', using defaults",
                config_path
            );
        }
        config
    }
}

fn datadog_hook(config: Config, mut envs: Vec<String>) -> Vec<String> {
    // Add the datadog env vars
    envs.push(String::from(
        "DD_TRACE_AGENT_URL=unix:///opt/datadog/apm/inject/run/apm.socket",
    ));

    // Python library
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

fn get_env_log_level(envs: &Vec<String>) -> &str {
    let log_level = envs.iter().find(|s| s.starts_with(LOG_LEVEL_ENV_VAR));
    if let Some(level) = log_level {
        let level = level.split("=").last().unwrap();
        match level {
            "debug" => "debug",
            "info" => "info",
            "warn" => "warn",
            "error" => "error",
            _ => "info",
        }
    } else {
        "warn"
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
    let rpath = ffi_util::convert_to_string(path);
    let mut envs: Vec<String> = ffi_util::convert_to_vec_of_strings(envp);

    // Initialize the logger
    // ENSURE TO DO AS LITTLE AS POSSIBLE ABOVE THIS LINE SO THAT LOGS
    // ARE NOT LOST.
    let log_level = get_env_log_level(&envs);
    match logging::init_logger(log_level) {
        Ok(_) => {
            debug!("initialized logger with level {}", log_level);
        }
        Err(err) => {
            eprintln!("ddinject: failed to initialize logger; exiting: {}", err);
            sys_execve(path, argv, envp);
            return 0;
        }
    }

    // If the user is not root then assume the process should be instrumented
    if geteuid() == 0 {
        info!("skipping hook for root process '{}'", rpath);
        sys_execve(path, argv, envp);
    }
    if deny::is_on_process_deny_list(&rpath) {
        info!("process '{}' on deny list, skipping", rpath);
        sys_execve(path, argv, envp);
    }

    info!("instrumenting process '{}'", rpath);
    let config = Config::resolve_config();
    update_log_level(config.log_level.as_str());

    debug!("resolved config: {:?}", config);
    envs = datadog_hook(config, envs.clone());

    debug!("updated environment: {:?}", envs);
    sys_execve(path, argv, ffi_util::convert_to_char_ptr_array(envs));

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
