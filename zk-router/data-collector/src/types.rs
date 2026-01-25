use crate::proof::Readable;
use anyhow::Result;
use prost::Message;

impl Readable for u64 {
    fn read(buf: &[u8]) -> Result<u64> {
        let data: [u8; 8] = buf.try_into()?;
        let x = u64::from_be_bytes(data);
        Ok(x)
    }
}

#[derive(Default)]
pub(crate) struct RMsg<T> where T: Message + Default {
    pub data: T
}
#[derive(Clone, PartialEq, ::prost::Message)]
pub struct Untyped {
    #[prost(string, tag = "1")]
    pub type_url: String,
    #[prost(bytes = "vec", tag = "2")]
    pub value: Vec<u8>,
}

#[derive(Default)]
pub(crate) struct AMsg<T> where T: Message + Default {
    pub data: T
}

impl<T> Readable for RMsg<T>
    where
        T: prost::Message + Default,
{
    fn read(buf: &[u8]) -> Result<Self> where Self: Default {
        let x = T::decode(buf)?;
        Ok(RMsg{data:x})
    }
}

impl<T> Readable for AMsg<T>
    where
        T: prost::Message + Default,
{
    fn read(buf: &[u8]) -> Result<Self> where Self: Default {
        let x = Untyped::decode(buf)?;
        let t = T::decode(x.value.as_slice())?;
        Ok(AMsg{data:t})
    }
}