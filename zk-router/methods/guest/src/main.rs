use risc0_zkvm::guest::env;

mod types;
mod util;
mod proof;
mod tdata;
mod verify;
use crate::verify::verify;

use crate::proof::DataWithProof;
use crate::tdata::get_proof_data;

fn main() {
    let input: u32 = env::read();

    for _ in 0..1 {
        let header = hex::decode("3130beec5e1cac0dd084b8372dca7a6eeaca51be6e4ef3f26aef4281c84e6f5d").unwrap();
        let proof = DataWithProof::<u64>::from_bytes(get_proof_data()).unwrap();
        let verified_seq = proof.read(Some(header)).unwrap();
    }
    env::commit(&verified_seq);

    verify();
}
