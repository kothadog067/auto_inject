#!/usr/bin/env python3
"""
Windows Development VM provisioning tool.

Usage:
    python vm.py create --name <name> --region <region>
    python vm.py status --name <name> --region <region>
    python vm.py destroy --name <name> --region <region>
    python vm.py update-ip --name <name> --region <region>

Uses the sso-dev-ssi-anna-account-admin aws-vault profile by default. Override with --profile/-p.
"""

import argparse
import base64
import os
import shutil
import sys
import time
from pathlib import Path

import boto3
import requests
from botocore.exceptions import ClientError

DEFAULT_AWS_PROFILE = "sso-dev-ssi-anna-account-admin"

TEMPLATE_PATH = Path(__file__).parent / "template.yaml"
KEY_PAIR_DIR = Path.home() / ".ssh"
STACK_PREFIX = "auto-inject-dev-vm"
TAG_CREATED_BY = "created-by"
TAG_CREATED_BY_VALUE = "auto-inject-dev-vm"
TAG_STACK_NAME = "stack-name"
TAG_CREATOR = "creator"
DEFAULT_SSH_PUBKEY_PATHS = [
    Path.home() / ".ssh" / "id_ed25519.pub",
    Path.home() / ".ssh" / "id_rsa.pub",
]


def get_my_ip() -> str:
    """Get current public IP address."""
    resp = requests.get("https://checkip.amazonaws.com", timeout=5)
    return resp.text.strip()


def get_current_user() -> str:
    """Get current AWS user identity (email for SSO users)."""
    sts = boto3.client("sts")
    identity = sts.get_caller_identity()
    # UserId format: <RoleId>:<SessionName>
    # For SSO users, SessionName is the email (stable across roles)
    return identity["UserId"].split(":")[-1]


def find_ssh_pubkey(explicit_path: str | None = None) -> str | None:
    """Find and read SSH public key."""
    if explicit_path:
        path = Path(explicit_path).expanduser()
        if path.exists():
            return path.read_text().strip()
        print(f"WARNING: SSH public key not found at {path}")
        return None

    for path in DEFAULT_SSH_PUBKEY_PATHS:
        if path.exists():
            print(f"Using SSH public key: {path}")
            return path.read_text().strip()

    print("WARNING: No SSH public key found. SSH will require password authentication.")
    return None


def get_stack_name(name: str) -> str:
    """Generate CloudFormation stack name."""
    return f"{STACK_PREFIX}-{name}"


def get_key_pair_name(name: str) -> str:
    """Generate key pair name."""
    return f"{STACK_PREFIX}-{name}-key"


def get_key_pair_path(name: str) -> Path:
    """Get path to private key file."""
    return KEY_PAIR_DIR / f"{get_key_pair_name(name)}.pem"


def ensure_key_pair(ec2, name: str) -> str:
    """Create key pair if it doesn't exist, return key pair name."""
    key_name = get_key_pair_name(name)
    key_path = get_key_pair_path(name)

    try:
        ec2.describe_key_pairs(KeyNames=[key_name])
        print(f"Using existing key pair: {key_name}")
        if not key_path.exists():
            print(
                f"WARNING: Key pair exists in AWS but private key not found at {key_path}"
            )
            print("You won't be able to decrypt the Windows password.")
        return key_name
    except ClientError as e:
        if "InvalidKeyPair.NotFound" not in str(e):
            raise

    print(f"Creating key pair: {key_name}")
    response = ec2.create_key_pair(
        KeyName=key_name,
        TagSpecifications=[
            {
                "ResourceType": "key-pair",
                "Tags": [
                    {"Key": "Name", "Value": key_name},
                    {"Key": TAG_CREATED_BY, "Value": TAG_CREATED_BY_VALUE},
                    {"Key": TAG_STACK_NAME, "Value": name},
                ],
            }
        ],
    )

    KEY_PAIR_DIR.mkdir(parents=True, exist_ok=True)
    key_path.write_text(response["KeyMaterial"])
    key_path.chmod(0o600)
    print(f"Private key saved to: {key_path}")

    return key_name


def delete_key_pair(ec2, name: str):
    """Delete key pair from AWS and local file."""
    key_name = get_key_pair_name(name)
    key_path = get_key_pair_path(name)

    try:
        ec2.delete_key_pair(KeyName=key_name)
        print(f"Deleted key pair: {key_name}")
    except ClientError as e:
        if "InvalidKeyPair.NotFound" not in str(e):
            raise
        print(f"Key pair not found: {key_name}")

    if key_path.exists():
        key_path.unlink()
        print(f"Deleted private key: {key_path}")


def get_windows_password(ec2, instance_id: str, key_path: Path) -> str | None:
    """Decrypt Windows Administrator password."""
    if not key_path.exists():
        return None

    try:
        response = ec2.get_password_data(InstanceId=instance_id)
        if not response.get("PasswordData"):
            return None

        from cryptography.hazmat.primitives import serialization
        from cryptography.hazmat.primitives.asymmetric import padding

        encrypted = base64.b64decode(response["PasswordData"])
        private_key = serialization.load_pem_private_key(
            key_path.read_bytes(),
            password=None,
        )
        decrypted = private_key.decrypt(encrypted, padding.PKCS1v15())
        return decrypted.decode("utf-8")
    except ImportError:
        print(
            "Install 'cryptography' package to decrypt password: pip install cryptography"
        )
        return None
    except Exception as e:
        print(f"Could not decrypt password: {e}")
        return None


def wait_for_stack(cfn, stack_name: str, target_status: str, timeout: int = 2700):
    """Wait for stack to reach target status."""
    print(f"Waiting for stack to reach {target_status}...")
    start = time.time()
    last_status = None

    while time.time() - start < timeout:
        try:
            response = cfn.describe_stacks(StackName=stack_name)
            status = response["Stacks"][0]["StackStatus"]

            if status != last_status:
                print(f"  Status: {status}")
                last_status = status

            if status == target_status:
                return True
            if "FAILED" in status or "ROLLBACK" in status:
                print(f"Stack operation failed: {status}")
                reason = response["Stacks"][0].get("StackStatusReason", "Unknown")
                print(f"Reason: {reason}")
                return False
            if status == "DELETE_COMPLETE":
                return target_status == "DELETE_COMPLETE"

        except ClientError as e:
            if "does not exist" in str(e):
                return target_status == "DELETE_COMPLETE"
            raise

        time.sleep(15)

    print(f"Timeout waiting for {target_status}")
    return False


def cmd_list(args):
    """List all Windows dev VMs."""
    region = args.region
    mine_only = getattr(args, "mine", False)

    cfn = boto3.client("cloudformation", region_name=region)
    ec2 = boto3.client("ec2", region_name=region)

    current_user = get_current_user() if mine_only else None

    # Find all stacks with our tag
    stacks = []
    paginator = cfn.get_paginator("describe_stacks")
    for page in paginator.paginate():
        for stack in page["Stacks"]:
            tags = {t["Key"]: t["Value"] for t in stack.get("Tags", [])}
            if tags.get(TAG_CREATED_BY) == TAG_CREATED_BY_VALUE:
                if mine_only and tags.get(TAG_CREATOR) != current_user:
                    continue
                stacks.append(stack)

    if not stacks:
        print("No VMs found.")
        return

    print(f"{'NAME':<20} {'CREATOR':<35} {'STATUS':<18} {'IP':<15} {'STATE'}")
    print("-" * 105)

    for stack in stacks:
        tags = {t["Key"]: t["Value"] for t in stack.get("Tags", [])}
        name = tags.get(TAG_STACK_NAME, "unknown")
        creator = tags.get(TAG_CREATOR, "-")
        status = stack["StackStatus"]

        # Get outputs
        outputs = {o["OutputKey"]: o["OutputValue"] for o in stack.get("Outputs", [])}
        public_ip = outputs.get("PublicIP", "-")
        instance_id = outputs.get("InstanceId")

        # Get instance state
        instance_state = "-"
        if instance_id:
            try:
                instances = ec2.describe_instances(InstanceIds=[instance_id])
                instance_state = instances["Reservations"][0]["Instances"][0]["State"][
                    "Name"
                ]
            except Exception:
                instance_state = "unknown"

        print(f"{name:<20} {creator:<35} {status:<18} {public_ip:<15} {instance_state}")


def cmd_create(args):
    """Create the Windows dev VM."""
    region = args.region
    name = args.name
    stack_name = get_stack_name(name)

    print(f"Creating Windows dev VM: {name}")
    print(f"Region: {region}")
    print(f"Instance type: {args.instance_type}")

    ec2 = boto3.client("ec2", region_name=region)
    cfn = boto3.client("cloudformation", region_name=region)

    # Check if stack already exists
    try:
        cfn.describe_stacks(StackName=stack_name)
        print(
            f"ERROR: Stack {stack_name} already exists. Use 'status' or 'destroy' first."
        )
        sys.exit(1)
    except ClientError as e:
        if "does not exist" not in str(e):
            raise

    # Get current IP
    my_ip = get_my_ip()
    allowed_ip = f"{my_ip}/32"
    print(f"Restricting access to your IP: {allowed_ip}")

    # Ensure key pair exists
    key_name = ensure_key_pair(ec2, name)

    # Find SSH public key
    ssh_pubkey = find_ssh_pubkey(args.ssh_pubkey)

    # Read template
    template_body = TEMPLATE_PATH.read_text()

    # Get current user for tagging
    creator = get_current_user()
    print(f"Creator: {creator}")

    # Create stack
    print("Creating CloudFormation stack...")
    cfn.create_stack(
        StackName=stack_name,
        TemplateBody=template_body,
        Parameters=[
            {"ParameterKey": "StackName", "ParameterValue": name},
            {"ParameterKey": "KeyPairName", "ParameterValue": key_name},
            {"ParameterKey": "InstanceType", "ParameterValue": args.instance_type},
            {"ParameterKey": "AllowedIP", "ParameterValue": allowed_ip},
            {"ParameterKey": "VolumeSize", "ParameterValue": str(args.volume_size)},
            {"ParameterKey": "SSHPublicKey", "ParameterValue": ssh_pubkey or ""},
        ],
        Tags=[
            {"Key": "Name", "Value": stack_name},
            {"Key": TAG_CREATED_BY, "Value": TAG_CREATED_BY_VALUE},
            {"Key": TAG_STACK_NAME, "Value": name},
            {"Key": TAG_CREATOR, "Value": creator},
        ],
        OnFailure="DO_NOTHING",  # Keep instance for debugging if setup fails
    )

    # Wait for completion
    if not wait_for_stack(cfn, stack_name, "CREATE_COMPLETE"):
        print("Stack creation failed.")
        sys.exit(1)

    print("\nStack created successfully!")
    cmd_status(args)


def _print_connection_info(
    name: str,
    region: str,
    public_ip: str,
    instance_id: str,
    password: str | None,
    key_path: Path,
):
    """Print connection information for a running instance."""
    print(f"\n{'=' * 60}")
    print("CONNECTION INFO")
    print(f"{'=' * 60}")
    print(f"Host: {public_ip}")
    print("Username: Administrator")
    if password:
        print(f"Password: {password}")
    else:
        print("Password: (not yet available or cannot decrypt)")
        print(f"  Key file: {key_path}")
        print(
            f"  Manual decrypt: aws ec2 get-password-data --instance-id {instance_id} --priv-launch-key {key_path}"
        )

    print(f"\n{'=' * 60}")
    print("SSH CONFIG (~/.ssh/config)")
    print(f"{'=' * 60}")
    print(f"""Host {name}
    HostName {public_ip}
    User Administrator""")

    print(f"\n{'=' * 60}")
    print("RDP FILE (save as {}.rdp)".format(name))
    print(f"{'=' * 60}")
    print(f"""full address:s:{public_ip}
username:s:Administrator""")

    print(f"\n{'=' * 60}")
    print("QUICK COMMANDS")
    print(f"{'=' * 60}")
    print(f"SSH:    ssh Administrator@{public_ip}")
    print(f"RDP:    python vm.py -n {name} -r {region} rdp")
    print("\nSetup log: C:\\install-log.txt")
    print("Transcript: C:\\install-transcript.txt")
    print("Setup complete marker: C:\\SETUP_COMPLETE")


def cmd_status(args):
    """Show status of the Windows dev VM."""
    region = args.region
    name = args.name
    stack_name = get_stack_name(name)

    cfn = boto3.client("cloudformation", region_name=region)
    ec2 = boto3.client("ec2", region_name=region)

    try:
        response = cfn.describe_stacks(StackName=stack_name)
    except ClientError as e:
        if "does not exist" in str(e):
            print(f"Stack {stack_name} does not exist.")
            sys.exit(1)
        raise

    stack = response["Stacks"][0]
    outputs = {o["OutputKey"]: o["OutputValue"] for o in stack.get("Outputs", [])}

    print(f"\n{'=' * 60}")
    print(f"Stack: {stack_name}")
    print(f"Status: {stack['StackStatus']}")
    print(f"{'=' * 60}")

    if not outputs:
        return

    instance_id = outputs.get("InstanceId")
    public_ip = outputs.get("PublicIP")

    print(f"\nInstance ID: {instance_id}")
    print(f"Public IP: {public_ip}")

    if not instance_id:
        return

    instances = ec2.describe_instances(InstanceIds=[instance_id])
    state = instances["Reservations"][0]["Instances"][0]["State"]["Name"]
    print(f"Instance State: {state}")

    if state != "running":
        return

    key_path = get_key_pair_path(name)
    password = get_windows_password(ec2, instance_id, key_path)
    _print_connection_info(name, region, public_ip, instance_id, password, key_path)


def cmd_destroy(args):
    """Destroy the Windows dev VM."""
    region = args.region
    name = args.name
    stack_name = get_stack_name(name)

    cfn = boto3.client("cloudformation", region_name=region)
    ec2 = boto3.client("ec2", region_name=region)

    print(f"Destroying stack: {stack_name}")

    try:
        cfn.delete_stack(StackName=stack_name)
    except ClientError as e:
        if "does not exist" in str(e):
            print(f"Stack {stack_name} does not exist.")
        else:
            raise
    else:
        wait_for_stack(cfn, stack_name, "DELETE_COMPLETE")
        print("Stack deleted.")

    # Ask about key pair
    key_path = get_key_pair_path(name)
    if key_path.exists():
        response = input(f"Delete key pair {get_key_pair_name(name)}? [y/N] ")
        if response.lower() == "y":
            delete_key_pair(ec2, name)


def cmd_update_ip(args):
    """Update security group to allow current IP."""
    region = args.region
    name = args.name
    stack_name = get_stack_name(name)

    cfn = boto3.client("cloudformation", region_name=region)
    ec2 = boto3.client("ec2", region_name=region)

    # Get stack outputs
    try:
        response = cfn.describe_stacks(StackName=stack_name)
    except ClientError as e:
        if "does not exist" in str(e):
            print(f"Stack {stack_name} does not exist.")
            sys.exit(1)
        raise

    outputs = {
        o["OutputKey"]: o["OutputValue"]
        for o in response["Stacks"][0].get("Outputs", [])
    }
    sg_id = outputs.get("SecurityGroupId")

    if not sg_id:
        print("Could not find security group ID in stack outputs.")
        sys.exit(1)

    my_ip = get_my_ip()
    new_cidr = f"{my_ip}/32"

    print(f"Security Group: {sg_id}")
    print(f"Adding rules for IP: {new_cidr}")

    # Add new rules for current IP (existing rules are preserved)
    try:
        ec2.authorize_security_group_ingress(
            GroupId=sg_id,
            IpPermissions=[
                {
                    "IpProtocol": "tcp",
                    "FromPort": 3389,
                    "ToPort": 3389,
                    "IpRanges": [{"CidrIp": new_cidr, "Description": "RDP"}],
                },
                {
                    "IpProtocol": "tcp",
                    "FromPort": 22,
                    "ToPort": 22,
                    "IpRanges": [{"CidrIp": new_cidr, "Description": "SSH"}],
                },
            ],
        )
        print(f"Added rules for {new_cidr}")
    except ClientError as e:
        if "InvalidPermission.Duplicate" in str(e):
            print(f"Rules for {new_cidr} already exist")
        else:
            raise


def cmd_stop(args):
    """Stop the EC2 instance (to save costs)."""
    region = args.region
    name = args.name
    stack_name = get_stack_name(name)

    cfn = boto3.client("cloudformation", region_name=region)
    ec2 = boto3.client("ec2", region_name=region)

    response = cfn.describe_stacks(StackName=stack_name)
    outputs = {
        o["OutputKey"]: o["OutputValue"]
        for o in response["Stacks"][0].get("Outputs", [])
    }
    instance_id = outputs.get("InstanceId")

    if instance_id:
        print(f"Stopping instance {instance_id}...")
        ec2.stop_instances(InstanceIds=[instance_id])
        print("Instance stopping. Use 'start' to resume.")


def cmd_start(args):
    """Start a stopped EC2 instance."""
    region = args.region
    name = args.name
    stack_name = get_stack_name(name)

    cfn = boto3.client("cloudformation", region_name=region)
    ec2 = boto3.client("ec2", region_name=region)

    response = cfn.describe_stacks(StackName=stack_name)
    outputs = {
        o["OutputKey"]: o["OutputValue"]
        for o in response["Stacks"][0].get("Outputs", [])
    }
    instance_id = outputs.get("InstanceId")

    if instance_id:
        print(f"Starting instance {instance_id}...")
        ec2.start_instances(InstanceIds=[instance_id])
        print("Instance starting. Use 'status' to check when ready.")


def is_git_repo(path: Path) -> bool:
    """Check if path is a git repository or worktree."""
    git_path = path / ".git"
    return git_path.exists()


def cmd_sync(args):
    """Setup mutagen sync to replicate auto_inject on the remote."""
    import subprocess

    name = args.name
    worktree = getattr(args, "worktree", False)

    if worktree:
        # Use current directory as the local path
        local_path = Path.cwd()
        if not is_git_repo(local_path):
            print(f"ERROR: {local_path} is not a git repository or worktree")
            sys.exit(1)

        # Use the directory name as the remote folder name
        remote_dir = local_path.name
        remote_path = f"{name}:{remote_dir}"
        # Sanitize sync name (mutagen doesn't allow underscores or dots)
        safe_dir = remote_dir.replace("_", "-").replace(".", "-")
        sync_name = f"auto-inject-{name}-{safe_dir}"
    else:
        # Original behavior: use DATADOG_ROOT/auto_inject
        datadog_root = os.environ.get("DATADOG_ROOT")
        if not datadog_root:
            print("ERROR: DATADOG_ROOT environment variable is not set")
            print("Hint: Use --worktree to sync the current directory instead")
            sys.exit(1)

        local_path = Path(datadog_root) / "auto_inject"
        if not (local_path / ".git").exists():
            print(f"ERROR: {local_path} doesn't look like the auto_inject repo")
            sys.exit(1)

        remote_path = f"{name}:auto_inject"
        sync_name = f"auto-inject-{name}"

    print(f"Local:  {local_path}")
    print(f"Remote: {remote_path}")
    print(f"Name:   {sync_name}")
    print()

    cmd = [
        "mutagen",
        "sync",
        "create",
        str(local_path),
        remote_path,
        "--name",
        sync_name,
        "--ignore",
        "src/windows/out/",
        "--ignore",
        "src/windows/build/",
        "--ignore",
        ".git/",
        "--ignore",
        "**/__pycache__/",
    ]

    print(f"Running: {' '.join(cmd)}")
    subprocess.run(cmd)


def cmd_rdp(args):
    """Open RDP connection to the VM."""
    import subprocess
    import tempfile

    region = args.region
    name = args.name
    stack_name = get_stack_name(name)

    cfn = boto3.client("cloudformation", region_name=region)
    ec2 = boto3.client("ec2", region_name=region)

    try:
        response = cfn.describe_stacks(StackName=stack_name)
    except ClientError as e:
        if "does not exist" in str(e):
            print(f"Stack {stack_name} does not exist.")
            sys.exit(1)
        raise

    outputs = {
        o["OutputKey"]: o["OutputValue"]
        for o in response["Stacks"][0].get("Outputs", [])
    }
    public_ip = outputs.get("PublicIP")
    instance_id = outputs.get("InstanceId")

    if not public_ip:
        print("Could not find public IP.")
        sys.exit(1)

    # Get password
    key_path = get_key_pair_path(name)
    password = get_windows_password(ec2, instance_id, key_path) if instance_id else None

    print(f"Host:     {public_ip}")
    print("Username: Administrator")
    print(f"Password: {password or '(not available)'}")
    print()

    rdp_content = f"""full address:s:{public_ip}
username:s:Administrator"""

    # Save to temp file and open
    rdp_file = Path(tempfile.gettempdir()) / f"{name}.rdp"
    rdp_file.write_text(rdp_content)
    print("Opening RDP...")
    subprocess.run(["open", str(rdp_file)])


def main():
    parser = argparse.ArgumentParser(
        description="Windows Development VM provisioning tool"
    )
    parser.add_argument("--region", "-r", required=True, help="AWS region")
    parser.add_argument("--name", "-n", help="VM name (unique identifier)")
    parser.add_argument(
        "--profile",
        "-p",
        default=DEFAULT_AWS_PROFILE,
        help=f"aws-vault profile (default: {DEFAULT_AWS_PROFILE})",
    )

    subparsers = parser.add_subparsers(dest="command", required=True)

    # list (doesn't require --name)
    list_parser = subparsers.add_parser("list", help="List all VMs")
    list_parser.add_argument(
        "--mine", action="store_true", help="Only show VMs created by you"
    )
    list_parser.set_defaults(func=cmd_list, requires_name=False)

    # create
    create_parser = subparsers.add_parser("create", help="Create the VM")
    create_parser.add_argument(
        "--instance-type", default="t3.xlarge", help="EC2 instance type"
    )
    create_parser.add_argument(
        "--volume-size", type=int, default=100, help="EBS volume size in GB"
    )
    create_parser.add_argument(
        "--ssh-pubkey",
        help="Path to SSH public key (default: ~/.ssh/id_ed25519.pub or ~/.ssh/id_rsa.pub)",
    )
    create_parser.set_defaults(func=cmd_create, requires_name=True)

    # status
    status_parser = subparsers.add_parser("status", help="Show VM status")
    status_parser.set_defaults(func=cmd_status, requires_name=True)

    # destroy
    destroy_parser = subparsers.add_parser("destroy", help="Destroy the VM")
    destroy_parser.set_defaults(func=cmd_destroy, requires_name=True)

    # update-ip
    update_ip_parser = subparsers.add_parser(
        "update-ip", help="Update security group with current IP"
    )
    update_ip_parser.set_defaults(func=cmd_update_ip, requires_name=True)

    # stop
    stop_parser = subparsers.add_parser("stop", help="Stop the instance (saves costs)")
    stop_parser.set_defaults(func=cmd_stop, requires_name=True)

    # start
    start_parser = subparsers.add_parser("start", help="Start a stopped instance")
    start_parser.set_defaults(func=cmd_start, requires_name=True)

    # rdp
    rdp_parser = subparsers.add_parser("rdp", help="Open RDP connection (macOS)")
    rdp_parser.set_defaults(func=cmd_rdp, requires_name=True)

    # sync
    sync_parser = subparsers.add_parser("sync", help="Setup mutagen sync")
    sync_parser.add_argument(
        "--worktree",
        action="store_true",
        help="Sync current directory as a worktree (uses directory name as remote path)",
    )
    sync_parser.set_defaults(func=cmd_sync, requires_name=True)

    args = parser.parse_args()

    if getattr(args, "requires_name", True) and not args.name:
        parser.error("--name/-n is required for this command")

    # Re-exec under aws-vault if not already running inside it
    if not os.environ.get("AWS_VAULT"):
        if not shutil.which("aws-vault"):
            print("ERROR: aws-vault not found in PATH")
            sys.exit(1)
        cmd = ["aws-vault", "exec", args.profile, "--", sys.executable] + sys.argv
        os.execvp("aws-vault", cmd)

    args.func(args)


if __name__ == "__main__":
    main()
