use log::{warn};
use serde_yaml;

pub(crate) static DEFAULT_TIMEOUT_SEC: u32 = 1;
static DEFAULT_CONFIG_PATH: &str = "/etc/datadog-agent/inject/config.yaml";

// Configuration object
#[derive(Debug)]
pub struct Config {
    pub timeout: u32,
    pub installation_path: String,
    pub log_level: String,
    pub log_files: Vec<String>,
}

impl Config {
    pub fn new() -> Config {
        Config {
            timeout: DEFAULT_TIMEOUT_SEC,
            installation_path: String::from("/opt/datadog/apm/library"),
            log_level: String::from("warn"),
            log_files: vec![String::from("stderr")],
        }
    }

    pub(crate) fn resolve_config() -> Config {
        // TODO: need to resolve the config from the environment
        // TODO: configuration provenance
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
                "failed to read config file '{}', relying on defaults",
                config_path
            );
        }
        config
    }
}
