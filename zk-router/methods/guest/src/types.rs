use crate::proof::Readable;
use anyhow::Result;
impl Readable for u64 {
    fn read(buf: &[u8]) -> Result<u64> {
        let data: [u8; 8] = buf.try_into()?;
        let x = u64::from_be_bytes(data);
        Ok(x)
    }
}