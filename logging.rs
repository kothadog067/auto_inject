use log::{Level, Metadata, Record};

struct SimpleLogger;

impl log::Log for SimpleLogger {
    fn enabled(&self, metadata: &Metadata) -> bool {
        metadata.level() <= Level::Debug
    }

    fn log(&self, record: &Record) {
        // TODO? to avoid the injector polluting the stdout of a process
        // we could log to a file and only output something like:
        //      "something went wrong, see /path/to/log/file"
        if self.enabled(record.metadata()) {
            println!(
                "ddinject: {:width$} - {}",
                record.level(),
                record.args(),
                width = 5
            );
        }
    }

    fn flush(&self) {}
}

pub fn init_logger(level: &str) -> Result<(), Box<log::SetLoggerError>> {
    // Initialize the logger
    match log::set_logger(&SimpleLogger) {
        Ok(_) => {
            match level {
                "debug" => log::set_max_level(log::LevelFilter::Debug),
                "info" => log::set_max_level(log::LevelFilter::Info),
                "warn" => log::set_max_level(log::LevelFilter::Warn),
                "error" => log::set_max_level(log::LevelFilter::Error),
                _ => log::set_max_level(log::LevelFilter::Info),
            }
            Ok(())
        }
        Err(err) => {
            return Err(Box::new(err));
        }
    }
}

pub fn update_log_level(level: &str) {
    match level {
        "debug" => log::set_max_level(log::LevelFilter::Debug),
        "info" => log::set_max_level(log::LevelFilter::Info),
        "warn" => log::set_max_level(log::LevelFilter::Warn),
        "error" => log::set_max_level(log::LevelFilter::Error),
        _ => log::set_max_level(log::LevelFilter::Info),
    }
}
