from ibc_router.logic.signer import generate_key, load_keypair, sign, verify


def test_gen_key():
    r = generate_key()
    sk, pk = r
    sk = sk.to_string().hex()
    pk = pk.to_string().hex()
    print()
    print("SK:", sk, "\nPK:", pk)


def test_sign():
    sk, pk = load_keypair(
        "e59adaa5ddefddad4b66b954fabb0300db5820be0ea2e7e40963ceb7abbe6611"
    )
    sig = sign(sk, '{"route_info":...}')
    print()
    print("Signature:", sig.hex())


def test_verify():
    _, pk = load_keypair(
        "e59adaa5ddefddad4b66b954fabb0300db5820be0ea2e7e40963ceb7abbe6611"
    )
    sig = bytes.fromhex(
        "13722091c8b415ac41f1b7866104fa9a6a07b6f277fe4d58b0223c5740b64f2da8fae3d118d97f0768a29b974573f5c9bddb82b36538257b60361f76f82e2693"
    )
    res = verify(pk, '{"route_info":...}', sig)
    assert res
