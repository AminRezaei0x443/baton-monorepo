pub trait StrType: AsRef<str> {}
impl<T> StrType for T where T: AsRef<str> {}
