use std::{
    env,
    fs::File,
    io::{BufRead, BufReader, BufWriter, Write},
    path::Path,
};

fn codegen_map_from_txt_list(path: &Path, map: &mut phf_codegen::Set<&'static [u8]>) {
    let reader = BufReader::new(File::open(path).unwrap());

    for line in reader.lines() {
        let line = line.unwrap();
        let trimmed = line.trim();
        if trimmed.is_empty() || trimmed.starts_with("#") {
            continue;
        }
        map.entry(Box::leak(
            trimmed.to_owned().into_bytes().into_boxed_slice(),
        ));
    }
}

fn write_map_to_file(codegen_file_base: &str, map: phf_codegen::Set<&'static [u8]>) {
    let out_file_path: std::path::PathBuf =
        Path::new(&env::var("OUT_DIR").unwrap()).join(format!("{codegen_file_base}.rs"));
    let mut out_file = BufWriter::new(File::create(&out_file_path).unwrap());
    write!(
        &mut out_file,
        "pub static {}: phf::Set<&'static [u8]> = {};",
        codegen_file_base.to_uppercase(),
        map.build()
    )
    .unwrap();
}

fn main() {
    let mut full_path_set = phf_codegen::Set::new();
    codegen_map_from_txt_list(
        "preload_go/cmd/deny_builder/deny_list/deny.txt".as_ref(),
        &mut full_path_set,
    );
    codegen_map_from_txt_list(
        "preload_go/cmd/deny_builder/extended_deny.txt".as_ref(),
        &mut full_path_set,
    );
    write_map_to_file("deny_fullpath", full_path_set);

    let mut cmd_names_set = phf_codegen::Set::new();
    codegen_map_from_txt_list(
        "preload_go/cmd/deny_builder/cmd_deny_list.txt".as_ref(),
        &mut cmd_names_set,
    );
    write_map_to_file("deny_cmd", cmd_names_set);

    let mut pattern_deny_set = phf_codegen::Set::new();
    codegen_map_from_txt_list(
        "preload_go/cmd/deny_builder/pattern_deny_list.txt".as_ref(),
        &mut pattern_deny_set,
    );
    write_map_to_file("deny_pattern", pattern_deny_set);
}
