# Windows Development VM

Provisions a Windows Server 2022 VM on AWS for building the Windows version of auto_inject.

## Prerequisites

- [aws-vault](https://github.com/99designs/aws-vault) with `sso-dev-ssi-anna-account-admin` profile configured
- Python 3.10+
- Install dependencies: `pip install -r requirements.txt`
- [Mutagen](https://mutagen.io/) (for `sync` command)

## Quick Start

The tool uses the `sso-dev-ssi-anna-account-admin` aws-vault profile by default. Override with `--profile/-p` if needed.

```bash
cd tools/windows-dev-vm
pip install -r requirements.txt

# Create VM
python vm.py --name mydev --region us-east-1 create

# Check status and get connection info
python vm.py --name mydev --region us-east-1 status

# When done for the day (saves costs)
python vm.py --name mydev --region us-east-1 stop

# Resume next day
python vm.py --name mydev --region us-east-1 start

# If your IP changed
python vm.py --name mydev --region us-east-1 update-ip

# Destroy when no longer needed
python vm.py --name mydev --region us-east-1 destroy

# Use a different AWS profile
python vm.py --profile my-other-profile --name mydev --region us-east-1 status
```

## Commands

| Command | Description |
|---------|-------------|
| `list` | List all VMs (doesn't require `--name`). Use `--mine` to filter to your VMs only |
| `create` | Create the VM stack |
| `status` | Show VM status, IP, credentials, SSH config, and RDP file |
| `stop` | Stop instance (EBS persists, no compute charges) |
| `start` | Start a stopped instance |
| `update-ip` | Update security group to allow your current IP |
| `rdp` | Open RDP connection (macOS) |
| `sync` | Setup mutagen sync (requires `$DATADOG_ROOT` or `--worktree`) |
| `destroy` | Delete the VM and all resources |

## Create Options

| Option | Default | Description |
|--------|---------|-------------|
| `--instance-type` | `t3.xlarge` | EC2 instance type |
| `--volume-size` | `100` | EBS volume size in GB |
| `--ssh-pubkey` | `~/.ssh/id_ed25519.pub` or `~/.ssh/id_rsa.pub` | Path to SSH public key |

## Installed Software

Versions match `.gitlab/Dockerfile.windows` for consistency with CI.

| Category | Software |
|----------|----------|
| Build Tools | VS Build Tools 2022 (MSBuildTools + VCTools) - pinned version |
| Build Tools | CMake 4.0.0, Ninja 1.13.1 |
| Languages | Python 3.14.0, OpenJDK, .NET SDK |
| Dev Tools | Git, WinDbg, Sysinternals (Procmon, Process Explorer) |
| Package Manager | Scoop (pinned version) |
| SSH | OpenSSH Server (pre-configured, default shell: cmd.exe) |

## Connecting

### RDP (Windows/Mac)

```bash
# Windows
mstsc /v:<PUBLIC_IP>

# Mac - use Microsoft Remote Desktop app
```

### Cursor Remote Extension

1. Install "Remote - SSH" extension in Cursor
2. Connect to `Administrator@<PUBLIC_IP>` (SSH is pre-configured)

### Mutagen Sync

First, add the SSH config from `status` output to `~/.ssh/config`, then:

```bash
# Create sync session (syncs from $DATADOG_ROOT/auto_inject)
python vm.py --name mydev --region us-east-1 sync

# Monitor
mutagen sync monitor auto-inject-mydev

# Terminate
mutagen sync terminate auto-inject-mydev
```

#### Syncing a Git Worktree

To sync a git worktree instead of the main repo, use `--worktree` from inside the worktree directory:

```bash
cd /path/to/auto_inject.feature-branch
python /path/to/tools/windows-dev-vm/vm.py --name mydev --region us-east-1 sync --worktree

# The sync name includes the directory name
mutagen sync monitor auto-inject-mydev-auto-inject-feature-branch
```

This syncs the current directory to `C:\Users\Administrator\<dirname>` on the VM.

**Note:** The worktree directory name must be unique across all your syncs. If you have multiple worktrees, ensure each has a distinct directory name.

Note: The default SSH shell is cmd.exe for mutagen compatibility.

## Building auto_inject

After connecting via RDP or SSH:

```powershell
& $env:VS_DEV_SHELL -Arch amd64
cd C:\Users\Administrator\auto_inject\src\windows
cmake -B build --preset msvc-dev
cmake --build build -j
```

## Troubleshooting

### Check installation progress

The userdata script creates several log files:
- `C:\install-log.txt` — step-by-step progress log
- `C:\install-transcript.txt` — full PowerShell transcript with all command output
- `C:\SETUP_COMPLETE` — marker file created on success

Via RDP (or SSH if setup got that far):
```powershell
Get-Content C:\install-log.txt
Get-Content C:\install-transcript.txt
Test-Path C:\SETUP_COMPLETE
```

If setup fails, the instance is kept running for debugging (not deleted).

### Password not available

Windows password generation takes 4-10 minutes after instance launch. Run `status` again after a few minutes.

### Environment variables via SSH

When setting environment variables through SSH, use PowerShell syntax:
```powershell
powershell -Command "$env:DD_INJECT_LOG_LEVEL='DEBUG'; .\your_command.exe"
```

The cmd.exe `set` command does not persist when chained through SSH.

### Cannot connect after IP change

Your public IP may have changed. Run:
```bash
python vm.py --name mydev --region us-east-1 update-ip
```

## Resource Tagging

All resources are tagged with:
- `created-by`: `auto-inject-dev-vm` — common to all resources from this tool
- `stack-name`: `<name>` — unique per VM instance
- `creator`: your AWS SSO email — used by `list --mine` to filter VMs
- `Name`: descriptive name for each resource

**Find resources in AWS Console:**
- All VMs from this tool: filter by tag `created-by` = `auto-inject-dev-vm`
- Your VMs: filter by tag `creator` = `<your-email>`
- Specific VM: filter by tag `stack-name` = `<name>`

## Costs

Approximate costs (us-east-1):
- t3.xlarge: ~$0.17/hour (~$122/month if running 24/7)
- 100GB gp3 EBS: ~$8/month
- Elastic IP (while instance running): free
- Elastic IP (while instance stopped): ~$3.65/month

**Tip**: Use `stop` command when not using the VM to avoid compute charges.
