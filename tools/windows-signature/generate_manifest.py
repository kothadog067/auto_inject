#!/usr/bin/env python3
"""
KMS Manifest Generator

Generates binary manifest files with KMS-signed hashes for DLL validation
in the ddinjector driver.
"""

import sys
import os
import hashlib
import logging
import argparse
import kms_rsa_signer

# Constants (must match crypto.h)
SHA256_HASH_SIZE = 32
RSA_SIGNATURE_SIZE = 512


def detect_architecture(dll_path: str) -> str:
    """Detect architecture from DLL path."""
    path_lower = dll_path.lower()

    if "win32" in path_lower or "x86" in path_lower:
        return "32"
    elif "x64" in path_lower or "amd64" in path_lower:
        return "64"
    else:
        raise ValueError(f"Cannot detect architecture from path: {dll_path}")


def compute_file_hash(file_path: str) -> bytes:
    """Compute SHA-256 hash of file."""
    sha256 = hashlib.sha256()

    with open(file_path, "rb") as f:
        while chunk := f.read(8192):
            sha256.update(chunk)

    return sha256.digest()


def create_manifest_structure() -> bytes:
    """Create simple manifest structure with placeholder signature."""
    # Build simple manifest structure - just signature placeholder
    manifest_data = bytearray()

    # Signature placeholder: 512 bytes of zeros (will be replaced)
    manifest_data.extend(b"\x00" * RSA_SIGNATURE_SIZE)

    return bytes(manifest_data)


def sign_dll_hash(
    dll_hash: bytes, manifest_bytes: bytes, use_local: bool = False
) -> bytes:
    """Sign DLL hash directly using KMS or local key and embed signature in manifest."""
    if len(dll_hash) != SHA256_HASH_SIZE:
        raise ValueError(
            f"DLL hash must be {SHA256_HASH_SIZE} bytes, got {len(dll_hash)}"
        )

    dll_hash_hex = dll_hash.hex()
    logging.info(f"DLL hash to sign: {dll_hash_hex}")

    try:
        if use_local:
            logging.info("Signing DLL hash with local key...")
            signature = kms_rsa_signer.sign_with_local_key(dll_hash)
        else:
            logging.info("Signing DLL hash with AWS KMS...")
            # Load KMS configuration
            kms_config = kms_rsa_signer.load_kms_config(
                str(kms_rsa_signer.WCS_S3_CONFIG), force_download=False
            )
            # Create signer and sign hash
            signer = kms_rsa_signer.KMSRSASigner(
                kms_config["kms_key"], kms_config["aws_region"]
            )
            signature = signer.sign_hash(dll_hash)

        if len(signature) != RSA_SIGNATURE_SIZE:
            raise RuntimeError(
                f"Expected {RSA_SIGNATURE_SIZE}-byte signature, got {len(signature)}"
            )

        source = "local key" if use_local else "KMS"
        logging.info(f"{source} signature: {len(signature)} bytes")

        # Create final manifest with signature (should be exactly 512 bytes)
        final_manifest = bytearray(manifest_bytes)
        final_manifest[:] = signature

        return bytes(final_manifest)

    except Exception as e:
        source = "Local key" if use_local else "KMS"
        logging.error(f"{source} signing failed: {e}")
        raise


def generate_manifest(
    dll_path: str, output_path: str = None, use_local: bool = False
) -> bool:
    """Generate manifest file for DLL using KMS or local key."""
    logging.basicConfig(level=logging.INFO, format="%(levelname)s: %(message)s")

    try:
        # Validate input
        if not os.path.exists(dll_path):
            raise FileNotFoundError(f"DLL file not found: {dll_path}")

        # Detect architecture
        arch = detect_architecture(dll_path)
        logging.info(f"Detected architecture: {arch}-bit")

        # Determine output path
        if output_path is None:
            output_path = f"manifest_{arch}.bin"

        # Compute DLL hash
        logging.info(f"Computing SHA-256 hash of: {dll_path}")
        dll_hash = compute_file_hash(dll_path)
        dll_hash_hex = dll_hash.hex()
        logging.info(f"DLL hash: {dll_hash_hex}")

        # Create manifest structure
        logging.info("Creating manifest structure...")
        manifest_bytes = create_manifest_structure()

        # Sign DLL hash
        signed_manifest = sign_dll_hash(dll_hash, manifest_bytes, use_local)

        # Write to file
        with open(output_path, "wb") as f:
            f.write(signed_manifest)

        logging.info(f"Generated manifest: {output_path}")
        logging.info(f"Manifest size: {len(signed_manifest)} bytes")

        return True

    except Exception as e:
        logging.error(f"Failed to generate manifest: {e}")
        return False


def main():
    """Main entry point."""
    parser = argparse.ArgumentParser(
        description="Generate binary manifest files with signed DLL hashes",
        formatter_class=argparse.RawDescriptionHelpFormatter,
        epilog="""Examples:
  python generate_manifest.py builds/test_dll/x64/Debug/test_dll_64.dll
  python generate_manifest.py builds/test_dll/Win32/Debug/test_dll_32.dll manifest_32.bin
  python generate_manifest.py test_dll_64.dll --use-local""",
    )

    parser.add_argument("dll_path", help="Path to the DLL file to process")
    parser.add_argument(
        "output_path",
        nargs="?",
        help="Output manifest file path (default: manifest_{arch}.bin)",
    )
    parser.add_argument(
        "--use-local", action="store_true", help="Use local dummy keys instead of KMS"
    )

    args = parser.parse_args()

    success = generate_manifest(args.dll_path, args.output_path, args.use_local)
    sys.exit(0 if success else 1)


if __name__ == "__main__":
    main()
