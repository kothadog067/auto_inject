use std::ffi::CStr;

use libc::c_char;


pub fn parse_envp(
    envp: *const *const c_char,
) -> Result<Vec<(String, String)>, std::str::Utf8Error> {
    let mut env_vars = Vec::new();
    let mut current = envp;

    // Loop until we hit a null pointer, indicating the end of the array
    while unsafe { !(*current).is_null() } {
        let c_str = unsafe { CStr::from_ptr(*current) };
        let str_slice = c_str.to_str()?;

        // Split the string into a key and value at the '=' character
        let mut parts = str_slice.splitn(2, '=');
        if let (Some(key), Some(value)) = (parts.next(), parts.next()) {
            env_vars.push((key.to_owned(), value.to_owned()));
        }

        // Safely increment the pointer to the next environment variable
        current = unsafe { current.add(1) };
    }

    Ok(env_vars)
}
