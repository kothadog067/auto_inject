macro_rules! include_deny_list {
    ($file:expr) => {
        include_str!(concat!(env!("CARGO_MANIFEST_DIR"), "/", $file))
    };
}

pub fn is_on_process_deny_list(path: &str) -> bool {
    let deny_list = include_deny_list!("preload_go/cmd/deny_builder/deny_list/deny.txt");
    deny_list.contains(path)
}
