use std::ffi::CStr;
use std::ffi::CString;
use std::ptr;

use libc::c_char;

pub fn convert_to_string(ptr: *const c_char) -> String {
    // Safety: Ensure that the input pointer is not null
    if ptr.is_null() {
        return String::new();
    }

    // Safety: Convert the *const c_char to a CStr
    let c_str = unsafe { CStr::from_ptr(ptr) };

    // Convert the CStr to a Rust String
    c_str.to_string_lossy().into_owned()
}

pub fn convert_to_vec_of_strings(ptr: *const *const std::os::raw::c_char) -> Vec<String> {
    // Safety: Ensure that the input pointer is not null
    if ptr.is_null() {
        return Vec::new();
    }

    // Safety: Dereference the outer pointer to get an array of *const c_char
    let mut current_ptr = ptr;
    let mut result = Vec::new();

    // Iterate over the array until a null pointer is encountered
    while !current_ptr.is_null() {
        // Safety: Dereference the inner pointer to get a *const c_char
        let c_str_ptr = unsafe { *current_ptr };
        if c_str_ptr.is_null() {
            break;
        }

        // Safety: Convert the *const c_char to a CStr
        let c_str = unsafe { CStr::from_ptr(c_str_ptr) };

        // Convert the CStr to a Rust String and append it to the result vector
        result.push(c_str.to_string_lossy().into_owned());

        // Move to the next pointer in the array
        current_ptr = unsafe { current_ptr.add(1) };
    }

    result
}

pub fn convert_to_char_ptr_array(strings: Vec<String>) -> *const *const c_char {
    // Allocate memory for an array of *mut c_char
    let mut char_ptr_array: Vec<*mut c_char> = Vec::with_capacity(strings.len() + 1); // +1 for the null pointer

    // Convert each string to a CString and store its *mut c_char in the array
    for s in strings {
        let c_str = CString::new(s).expect("CString::new failed");
        let c_str_ptr = c_str.into_raw();
        char_ptr_array.push(c_str_ptr);
    }

    // Add a null pointer at the end of the array to indicate the end
    char_ptr_array.push(ptr::null_mut());

    // Transfer ownership of the Vec to a Box to prevent its deallocation
    let boxed_array = char_ptr_array.into_boxed_slice();

    // Get a raw pointer to the boxed slice
    let raw_ptr = Box::into_raw(boxed_array) as *const *const c_char;

    raw_ptr
}
