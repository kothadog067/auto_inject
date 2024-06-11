use std::{ffi::OsStr, os::unix::prelude::OsStrExt};

use crate::glob_match;

include!(concat!(env!("OUT_DIR"), "/deny_fullpath.rs"));
include!(concat!(env!("OUT_DIR"), "/deny_cmd.rs"));
include!(concat!(env!("OUT_DIR"), "/deny_pattern.rs"));

#[derive(Debug, PartialEq, Eq)]
pub enum DenyResult {
    DeniedFullPath,
    DeniedCmd,
    DeniedPattern,
    Pass,
}
 
pub fn is_denied(path: &OsStr) -> DenyResult {
    let path = path.as_bytes();
    if DENY_FULLPATH.contains(path) {
        return DenyResult::DeniedFullPath;
    }
    let cmd = basename(path);
    if DENY_CMD.contains(cmd) {
        return DenyResult::DeniedCmd;
    }
    for pat in &DENY_PATTERN {
        if glob_match::glob_match_bytes(pat, path) {
            return DenyResult::DeniedPattern;
        }
    }
    DenyResult::Pass
}

fn basename(path: &[u8]) -> &[u8] {
    let separator_pos = path
        .into_iter()
        .rev()
        .position(|&c| c as char == std::path::MAIN_SEPARATOR)
        .unwrap_or(path.len());
    &path[path.len() - separator_pos..]
}

#[cfg(test)]
mod tests {
    use crate::deny::{basename, is_denied};

    use super::DenyResult;

    #[test]
    fn test_deny_list() {
        let cases: &[(&str, DenyResult)] = &[
            ("/usr/bin/ls", DenyResult::DeniedFullPath),
            ("/usr/local/bin/jps", DenyResult::DeniedCmd),
            (
                "/home/babar/.vscode-server/binary",
                DenyResult::DeniedPattern,
            ),
            ("/usr/local/bin/java", DenyResult::Pass),
        ];
        for c in cases {
            assert_eq!(is_denied(c.0.as_ref()), c.1)
        }
    }

    #[test]
    fn test_basename() {
        let cases: &[(&[u8], &[u8])] = &[
            (b"", b""),
            (b"/var/run", b"run"),
            (b"./foo", b"foo"),
            (b"bar", b"bar"),
            (b"baz/", b""),
        ];
        for c in cases {
            let actual = basename(c.0);
            assert_eq!(
                c.1,
                actual,
                "expcted {:?} got {:?}",
                std::str::from_utf8(c.1),
                std::str::from_utf8(actual)
            );
        }
    }
}
