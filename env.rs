use libc::c_char;
use std::ffi::CStr;

pub struct EnvpIter<'a> {
    current: *const *const c_char,
    _marker: std::marker::PhantomData<&'a ()>,
}

impl<'a> EnvpIter<'a> {
    // # Safety
    // * envp needs to be a null terminated array of null terminated char* strings
    pub unsafe fn new(envp: *const *const c_char) -> Self {
        Self {
            current: envp,
            _marker: std::marker::PhantomData,
        }
    }
}

impl<'a> Iterator for EnvpIter<'a> {
    type Item = Option<(&'a [u8], &'a [u8])>;

    fn next(&mut self) -> Option<Self::Item> {
        unsafe {
            if (*self.current).is_null() {
                return None;
            }
            let c_str = CStr::from_ptr(*self.current);
            let mut parts = c_str.to_bytes().splitn(2, |&c| c == b'=');
            self.current = self.current.add(1);
            if let (Some(key), Some(value)) = (parts.next(), parts.next()) {
                Some(Some((key, value)))
            } else {
                Some(None)
            }
        }
    }
}
