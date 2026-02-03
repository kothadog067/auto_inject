#!/usr/bin/env python3
"""
KMS RSA Signer for ddinjector manifest signing

Provides KMS-backed RSA-4096 signing for ddinjector manifests using the same
AWS infrastructure as the existing code signing workflow.
"""

import sys
import struct
import binascii
import logging
from typing import Dict, Any
from pathlib import Path
import json

import click
import boto3
import botocore.credentials as creds
from s3path import S3Path
from cryptography.hazmat.primitives import serialization
from cryptography.hazmat.primitives.asymmetric import rsa

# Configuration (same as original script)
S3_PREFIX = "s3://"
WCS_S3_BUCKET = "windows-code-signing-certificates/"
WCS_S3_PREFIX = WCS_S3_BUCKET + "certs/"
WCS_S3_CONFIG = S3_PREFIX + WCS_S3_PREFIX + "config.json"
WCS_LOCAL_BASE = Path.home() / ".wcs"
WCS_LOCAL_S3_BASE = WCS_LOCAL_BASE / "s3"

logging.basicConfig(level=logging.INFO)


class KMSException(Exception):
    pass


def s3_file_to_local(
    s3_file: S3Path, local_store: Path, force_download: bool = False
) -> Path:
    """
    Take a path to an s3 file and map it to a unique and consistent location in the local file system.
    """
    local_file = local_store / s3_file.relative_to(s3_file.anchor)
    # Create the directory if necessary
    local_file.parent.mkdir(parents=True, exist_ok=True)
    if (not local_file.exists()) or force_download:
        local_file.write_bytes(s3_file.read_bytes())
    return local_file


def s3_string_to_s3_path(s3_path: str) -> S3Path:
    return S3Path("/" + s3_path[len(S3_PREFIX) :])


def load_kms_config(
    config_path: str,
    local_store: Path = WCS_LOCAL_S3_BASE,
    force_download: bool = False,
) -> Dict[str, Any]:
    """
    Load KMS configuration from S3 or local path.
    """
    if config_path.startswith(S3_PREFIX):
        config_path = s3_string_to_s3_path(config_path)
        config = s3_file_to_local(
            config_path, local_store, force_download=force_download
        )
    else:
        config = Path(config_path)

    config_dict = json.loads(config.read_text())
    return {"kms_key": config_dict["kms_id"], "aws_region": config_dict["region"]}


class KMSRSASigner:
    def __init__(self, kms_key: str, aws_region: str):
        self.kms_key = kms_key
        self.aws_region = aws_region
        self.kms_client = self._create_kms_client()

    def _get_aws_credentials(self):
        """
        Get AWS credentials using the same method as the original script.
        """
        role_fetcher = creds.InstanceMetadataFetcher(timeout=10, num_attempts=200)
        provider = creds.InstanceMetadataProvider(iam_role_fetcher=role_fetcher)
        credential_data = provider.load().get_frozen_credentials()
        return credential_data

    def _create_kms_client(self):
        """
        Create KMS client with EC2 instance credentials.
        """
        credentials = self._get_aws_credentials()
        return boto3.client(
            "kms",
            region_name=self.aws_region,
            aws_access_key_id=credentials.access_key,
            aws_secret_access_key=credentials.secret_key,
            aws_session_token=credentials.token,
        )

    def sign_hash(self, hash_bytes: bytes) -> bytes:
        """
        Sign a SHA-256 hash using KMS RSA-4096 key.

        Args:
            hash_bytes: 32-byte SHA-256 hash

        Returns:
            512-byte RSA-4096 signature
        """
        if len(hash_bytes) != 32:
            raise KMSException(f"Hash must be exactly 32 bytes, got {len(hash_bytes)}")

        try:
            response = self.kms_client.sign(
                KeyId=self.kms_key,
                Message=hash_bytes,
                MessageType="DIGEST",  # We're passing a pre-computed hash
                SigningAlgorithm="RSASSA_PKCS1_V1_5_SHA_256",
            )
            signature = response["Signature"]

            if len(signature) != 512:
                raise KMSException(
                    f"Expected 512-byte signature for RSA-4096, got {len(signature)}"
                )

            return signature

        except Exception as e:
            raise KMSException(f"Failed to sign hash with KMS: {e}") from e

    def get_public_key(self) -> bytes:
        """
        Get RSA-4096 public key from KMS and convert to BCRYPT_RSAKEY_BLOB format.

        Returns:
            Public key in BCRYPT_RSAKEY_BLOB format for use with BCrypt APIs
        """
        try:
            response = self.kms_client.get_public_key(KeyId=self.kms_key)
            der_public_key = response["PublicKey"]

            # Parse DER-encoded public key
            public_key = serialization.load_der_public_key(der_public_key)

            if not isinstance(public_key, rsa.RSAPublicKey):
                raise KMSException("KMS key is not an RSA key")

            # Use shared converter function
            blob = convert_rsa_public_key_to_bcrypt_blob(public_key)
            logging.info(f"Generated BCRYPT_RSAKEY_BLOB from KMS: {len(blob)} bytes")
            return blob

        except Exception as e:
            raise KMSException(f"Failed to get public key from KMS: {e}") from e


# Shared utility functions
def convert_rsa_public_key_to_bcrypt_blob(public_key):
    """
    Convert RSA public key to BCRYPT_RSAKEY_BLOB format.

    This function is used by both KMS and local key paths to ensure
    consistent output format.

    Args:
        public_key: RSAPublicKey object from cryptography library

    Returns:
        bytes: Public key in BCRYPT_RSAKEY_BLOB format for BCrypt APIs

    Raises:
        ValueError: If key is not RSA-4096 or has invalid format
    """
    if not isinstance(public_key, rsa.RSAPublicKey):
        raise ValueError("Key is not an RSA public key")

    # Get RSA parameters
    public_numbers = public_key.public_numbers()

    # Convert to bytes (big-endian)
    modulus_bytes = public_numbers.n.to_bytes(
        (public_numbers.n.bit_length() + 7) // 8, "big"
    )
    exponent_bytes = public_numbers.e.to_bytes(
        (public_numbers.e.bit_length() + 7) // 8, "big"
    )

    # Verify this is RSA-4096
    if len(modulus_bytes) != 512:
        raise ValueError(
            f"Expected RSA-4096 (512-byte modulus), got {len(modulus_bytes)} bytes"
        )

    # Create BCRYPT_RSAKEY_BLOB structure
    # BCRYPT_RSAKEY_BLOB: Magic(4) + BitLength(4) + cbPublicExp(4) + cbModulus(4) + cbPrime1(4) + cbPrime2(4)
    # Followed by: PublicExponent + Modulus

    magic = 0x31415352  # 'RSA1' magic for public key
    bit_length = len(modulus_bytes) * 8  # 4096 bits
    cb_public_exp = len(exponent_bytes)
    cb_modulus = len(modulus_bytes)
    cb_prime1 = 0  # Not used for public key
    cb_prime2 = 0  # Not used for public key

    # Pack the header (little-endian)
    header = struct.pack(
        "<LLLLLL",
        magic,
        bit_length,
        cb_public_exp,
        cb_modulus,
        cb_prime1,
        cb_prime2,
    )

    # Build the complete blob
    blob = header + exponent_bytes + modulus_bytes
    return blob


# Local key management functions
# These functions provide the same interface as KMS but use local files for development


def get_local_key_dir():
    """Get directory for storing local keys."""
    import os

    home_dir = os.path.expanduser("~")
    key_dir = os.path.join(home_dir, ".ddinjector")
    os.makedirs(key_dir, exist_ok=True)
    return key_dir


def get_local_private_key_path():
    """Get path to local private key file."""
    import os

    return os.path.join(get_local_key_dir(), "local_private_key.pem")


def get_local_public_key_path():
    """Get path to local public key file."""
    import os

    return os.path.join(get_local_key_dir(), "local_public_key.bin")


def generate_local_rsa_keypair():
    """Generate RSA-4096 keypair for local development."""
    logging.info("Generating RSA-4096 keypair for local development...")

    # Generate RSA-4096 key
    private_key = rsa.generate_private_key(
        public_exponent=65537,
        key_size=4096,
    )

    # Serialize private key
    private_pem = private_key.private_bytes(
        encoding=serialization.Encoding.PEM,
        format=serialization.PrivateFormat.PKCS8,
        encryption_algorithm=serialization.NoEncryption(),
    )

    # Get public key in BCRYPT format
    public_key_blob = convert_rsa_public_key_to_bcrypt_blob(private_key.public_key())

    # Save keys
    private_key_path = get_local_private_key_path()
    public_key_path = get_local_public_key_path()

    with open(private_key_path, "wb") as f:
        f.write(private_pem)

    with open(public_key_path, "wb") as f:
        f.write(public_key_blob)

    logging.info("Generated local keys:")
    logging.info(f"  Private key: {private_key_path}")
    logging.info(f"  Public key: {public_key_path}")

    return private_key, public_key_blob


def load_local_private_key():
    """Load local private key from file."""
    import os

    private_key_path = get_local_private_key_path()

    if not os.path.exists(private_key_path):
        logging.info("Local private key not found, generating new keypair...")
        private_key, _ = generate_local_rsa_keypair()
        return private_key

    with open(private_key_path, "rb") as f:
        private_key = serialization.load_pem_private_key(
            f.read(),
            password=None,
        )

    logging.info(f"Loaded local private key from: {private_key_path}")
    return private_key


def load_local_public_key():
    """Load local public key and convert to BCRYPT format."""
    import os

    public_key_path = get_local_public_key_path()

    if not os.path.exists(public_key_path):
        logging.info("Local public key not found, generating new keypair...")
        _, public_key_blob = generate_local_rsa_keypair()
        return public_key_blob

    with open(public_key_path, "rb") as f:
        public_key_blob = f.read()

    logging.info(
        f"Loaded local public key from: {public_key_path} ({len(public_key_blob)} bytes)"
    )
    return public_key_blob


def sign_with_local_key(hash_bytes: bytes) -> bytes:
    """Sign hash with local private key."""
    from cryptography.hazmat.primitives.asymmetric import padding
    from cryptography.hazmat.primitives.asymmetric.utils import Prehashed
    from cryptography.hazmat.primitives import hashes

    private_key = load_local_private_key()

    # Sign the pre-computed hash directly (no additional hashing)
    # Use Prehashed to indicate the input is already a SHA-256 hash
    signature = private_key.sign(
        hash_bytes, padding.PKCS1v15(), Prehashed(hashes.SHA256())
    )

    logging.info(f"Signed hash with local key: {len(signature)} bytes")
    return signature


@click.command()
@click.option(
    "--config",
    default=str(WCS_S3_CONFIG),
    show_default=True,
    help="KMS config path (s3:// or local)",
)
@click.option(
    "--force-reload-config",
    default=False,
    is_flag=True,
    help="Force reload config from S3",
)
@click.option(
    "--use-local",
    default=False,
    is_flag=True,
    help="Use local dummy keys instead of KMS",
)
@click.argument("hash_hex", required=True)
def sign(config, force_reload_config, use_local, hash_hex):
    """
    Sign a SHA-256 hash using KMS RSA-4096 key.

    HASH_HEX: 64-character hex string representing 32-byte SHA-256 hash
    """
    try:
        # Validate and convert hex hash
        if len(hash_hex) != 64:
            raise KMSException(
                f"Hash must be 64 hex characters (32 bytes), got {len(hash_hex)}"
            )

        try:
            hash_bytes = binascii.unhexlify(hash_hex)
        except binascii.Error as e:
            raise KMSException(f"Invalid hex string: {e}") from e

        if use_local:
            # Use local key for signing
            logging.info("Using local key for signing...")
            signature = sign_with_local_key(hash_bytes)
        else:
            # Load configuration
            logging.info("Loading KMS configuration...")
            kms_config = load_kms_config(config, force_download=force_reload_config)
            logging.info(
                f"KMS Key: {kms_config['kms_key']}, Region: {kms_config['aws_region']}"
            )

            # Create signer and sign hash
            signer = KMSRSASigner(kms_config["kms_key"], kms_config["aws_region"])
            signature = signer.sign_hash(hash_bytes)

        # Write binary signature to stdout
        sys.stdout.buffer.write(signature)
        logging.info(f"Signing complete. Signature: {len(signature)} bytes")

    except Exception as e:
        logging.error(f"Signing failed: {e}")
        raise KMSException(
            "An error occurred while signing. Check the logs for details."
        ) from e


@click.command()
@click.option(
    "--config",
    default=str(WCS_S3_CONFIG),
    show_default=True,
    help="KMS config path (s3:// or local)",
)
@click.option(
    "--force-reload-config",
    default=False,
    is_flag=True,
    help="Force reload config from S3",
)
@click.option(
    "--use-local",
    default=False,
    is_flag=True,
    help="Use local dummy keys instead of KMS",
)
def get_public_key(config, force_reload_config, use_local):
    """
    Get RSA-4096 public key from KMS in BCRYPT_RSAKEY_BLOB format.
    """
    try:
        if use_local:
            # Use local public key
            logging.info("Using local public key...")
            public_key_blob = load_local_public_key()
        else:
            # Load configuration
            logging.info("Loading KMS configuration...")
            kms_config = load_kms_config(config, force_download=force_reload_config)
            logging.info(
                f"KMS Key: {kms_config['kms_key']}, Region: {kms_config['aws_region']}"
            )

            # Create signer and get public key
            signer = KMSRSASigner(kms_config["kms_key"], kms_config["aws_region"])
            public_key_blob = signer.get_public_key()

        # Write binary public key to stdout
        sys.stdout.buffer.write(public_key_blob)
        logging.info(
            f"Public key retrieval complete. Key: {len(public_key_blob)} bytes"
        )

    except Exception as e:
        logging.error(f"Public key retrieval failed: {e}")
        raise KMSException(
            "An error occurred while getting public key. Check the logs for details."
        ) from e


@click.group()
def cli():
    """KMS RSA Signer for ddinjector manifest signing"""
    pass


cli.add_command(sign)
cli.add_command(get_public_key, name="get-public-key")

if __name__ == "__main__":
    cli()
