// Rust prost definitions mirroring ibc-go multihop proof envelope the chain expects.

#[derive(Clone, PartialEq, ::prost::Message)]
pub struct MerklePath {
    #[prost(string, repeated, tag = "1")]
    pub key_path: ::prost::alloc::vec::Vec<::prost::alloc::string::String>,
}

#[derive(Clone, PartialEq, ::prost::Message)]
pub struct MultihopProof {
    // bytes of ibc.core.commitment.v1.MerkleProof
    #[prost(bytes = "vec", tag = "2")]
    pub proof: ::prost::alloc::vec::Vec<u8>,
    // underlying value stored at the key
    #[prost(bytes = "vec", tag = "3")]
    pub value: ::prost::alloc::vec::Vec<u8>,
    // prefixed (ibc applied) merkle path segments
    #[prost(message, optional, tag = "4")]
    pub prefixed_key: ::core::option::Option<MerklePath>,
}

#[derive(Clone, PartialEq, ::prost::Message)]
pub struct RepeatedMultihopProofs {
    #[prost(message, repeated, tag = "1")]
    pub proofs: ::prost::alloc::vec::Vec<MultihopProof>,
}

#[derive(Clone, PartialEq, ::prost::Message)]
pub struct PolicyProof {
    #[prost(string, tag = "1")]
    pub policy_type: ::prost::alloc::string::String,
    #[prost(message, repeated, tag = "2")]
    pub repeated_proofs: ::prost::alloc::vec::Vec<RepeatedMultihopProofs>,
}

#[derive(Clone, PartialEq, ::prost::Message)]
pub struct MsgMultihopProofs {
    #[prost(message, optional, tag = "2")]
    pub key_proof: ::core::option::Option<MultihopProof>,
    #[prost(message, repeated, tag = "3")]
    pub connection_proofs: ::prost::alloc::vec::Vec<MultihopProof>,
    #[prost(message, repeated, tag = "4")]
    pub consensus_proofs: ::prost::alloc::vec::Vec<MultihopProof>,
    // consensus_blocks (5) and validator sets (7) omitted (left empty)
    #[prost(uint64, repeated, tag = "6")]
    pub consensus_heights: ::prost::alloc::vec::Vec<u64>,
    #[prost(message, repeated, tag = "8")]
    pub policy_proofs: ::prost::alloc::vec::Vec<PolicyProof>,
}
