import ecdsa
from hashlib import sha256


def generate_key():
    sk = ecdsa.SigningKey.generate(
        curve=ecdsa.SECP256k1, hashfunc=sha256
    )  # The default is sha1
    vk: ecdsa.VerifyingKey = sk.get_verifying_key()
    return (sk, vk)


def load_keypair(secret: str):
    sb = bytes.fromhex(secret)
    sk = ecdsa.SigningKey.from_string(sb, curve=ecdsa.SECP256k1, hashfunc=sha256)
    vk: ecdsa.VerifyingKey = sk.get_verifying_key()
    return (sk, vk)


def sign(signing_key: ecdsa.SigningKey, data: str):
    sig = signing_key.sign(data.encode("utf-8"))
    return sig


def sign_b(signing_key: ecdsa.SigningKey, data: bytes):
    sig = signing_key.sign(data)
    return sig


def verify(verifying_key: ecdsa.VerifyingKey, data: str, sig: bytes):
    return verifying_key.verify(sig, data.encode("utf-8"))
