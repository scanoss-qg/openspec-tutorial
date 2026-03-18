"""
Sample Python file with vulnerable cryptographic usage.
Used as test fixture for CryptoScan.
"""

import hashlib
from Crypto.Cipher import DES


def hash_password(password: str) -> str:
    # VULNERABLE: MD5 is broken for security purposes
    return hashlib.md5(password.encode()).hexdigest()


def encrypt_data(key: bytes, data: bytes) -> bytes:
    # VULNERABLE: DES is broken and should not be used
    cipher = DES.new(key, DES.MODE_ECB)
    return cipher.encrypt(data)


def safe_hash(data: str) -> str:
    # SECURE: SHA-256 is recommended
    return hashlib.sha256(data.encode()).hexdigest()
