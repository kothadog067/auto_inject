#!/usr/bin/env python3
"""
Script to resolve Datadog stacktraces with offsets to source code locations.

This script parses stacktraces in the format:
    function_name [/path/to/binary +0xOFFSET]

It automatically:
1. Extracts the version number from the binary path
2. Downloads the corresponding package using 'datadog-package decompose'
3. Finds the binary file in the downloaded package
4. Resolves addresses to source code locations using addr2line

Requirements:
    - datadog-package command (for downloading packages)
    - objdump or llvm-objdump (for disassembly, usually pre-installed)
    - Ghidra (optional, for decompilation to C pseudocode)

Usage:
    # From a file
    python resolve_stacktrace.py stacktrace.txt
    
    # From stdin
    cat stacktrace.txt | python resolve_stacktrace.py
    
    # Generate HTML report with full function disassembly
    python resolve_stacktrace.py stacktrace.txt --html report.html
    
    # Generate HTML with Ghidra decompilation (shows C code alongside assembly)
    python resolve_stacktrace.py stacktrace.txt --html report.html --ghidra
    
    # Specify custom Ghidra installation path
    python resolve_stacktrace.py stacktrace.txt --html report.html --ghidra \
        --ghidra-path ~/Downloads/ghidra_11.4.1_PUBLIC
    
    # Specify architecture (default: amd64)
    python resolve_stacktrace.py stacktrace.txt --arch arm64
    
    # Keep work directory for debugging
    python resolve_stacktrace.py stacktrace.txt --keep-work-dir

Example stacktrace format:
    read_args [/opt/datadog-packages/datadog-apm-inject/0.52.0/inject/launcher.preload.so +0x205af]
    extract_argv_argc [/opt/datadog-packages/datadog-apm-inject/0.52.0/inject/launcher.preload.so +0x204b3]
"""

import argparse
import os
import re
import subprocess
import sys
import tempfile


def parse_stacktrace_line(line):
    """
    Parse a stacktrace line in the format:
    function_name [/path/to/binary +0xOFFSET]

    Returns:
        tuple: (function_name, binary_path, offset) or None if line doesn't match
    """
    # Match pattern: function_name [binary_path +0xOFFSET]
    pattern = r"^(.+?)\s+\[(.+?)\s+\+0x([0-9a-fA-F]+)\]"
    match = re.match(pattern, line.strip())

    if match:
        function_name = match.group(1).strip()
        binary_path = match.group(2).strip()
        offset = match.group(3).strip()
        return (function_name, binary_path, offset)

    return None


def extract_version_from_path(binary_path):
    """
    Extract the version number from a Datadog package path.

    Example:
        /opt/datadog-packages/datadog-apm-inject/0.52.0/inject/launcher.preload.so
        -> 0.52.0
    """
    # Pattern to match version numbers in the path
    pattern = r"/datadog-apm-inject/([0-9]+\.[0-9]+\.[0-9]+(?:-[a-zA-Z0-9.]+)?)"
    match = re.search(pattern, binary_path)

    if match:
        return match.group(1)

    return None


def extract_relative_path(binary_path):
    """
    Extract the relative path within the package.

    Example:
        /opt/datadog-packages/datadog-apm-inject/0.52.0/inject/launcher.preload.so
        -> inject/launcher.preload.so
    """
    # Pattern to extract path after version number
    pattern = r"/datadog-apm-inject/[0-9]+\.[0-9]+\.[0-9]+(?:-[a-zA-Z0-9.]+)?/(.+)"
    match = re.search(pattern, binary_path)

    if match:
        return match.group(1)

    # Return the basename if pattern doesn't match
    return os.path.basename(binary_path)


def download_package(version, download_dir, os_type="linux", arch="amd64"):
    """
    Download the datadog-apm-inject package using datadog-package decompose.

    Args:
        version: Package version to download
        download_dir: Directory to download to
        os_type: Operating system (linux, windows, etc.)
        arch: Architecture (amd64, arm64, etc.)

    Returns:
        str: Path to the downloaded package directory
    """
    print(f"Downloading datadog-apm-inject version {version}...")

    package_dir = os.path.join(download_dir, f"datadog-apm-inject-{version}")
    os.makedirs(package_dir, exist_ok=True)

    # Try multiple OCI reference formats
    oci_refs = [
        f"install.datadoghq.com/apm-inject-package:{version}",
        f"install.datadoghq.com/apm-inject-package:{version}-1",
    ]

    last_error = None
    for oci_ref in oci_refs:
        try:
            print(f"  Trying: {oci_ref}")
            cmd = [
                "datadog-package",
                "decompose",
                "--os",
                os_type,
                "--arch",
                arch,
                oci_ref,
                package_dir,
            ]

            result = subprocess.run(cmd, capture_output=True, text=True, check=True)

            print("✓ Package downloaded and extracted successfully")
            return package_dir

        except subprocess.CalledProcessError as e:
            # Store the error and try next OCI reference format
            last_error = e.stderr if e.stderr else e.stdout
            continue
        except FileNotFoundError:
            print("✗ Error: 'datadog-package' command not found", file=sys.stderr)
            print(
                "  Please ensure datadog-package is installed and in your PATH",
                file=sys.stderr,
            )
            return None

    print("✗ Failed to download package", file=sys.stderr)
    print("  Tried OCI references:", file=sys.stderr)
    for ref in oci_refs:
        print(f"    - {ref}", file=sys.stderr)
    if last_error:
        print(f"\n  Last error: {last_error}", file=sys.stderr)
    print(
        "\n  Please verify the version exists or manually download the package.",
        file=sys.stderr,
    )
    return None


def disassemble_at_offset(
    binary_path, offset_hex, context_lines=10, full_function=False
):
    """
    Disassemble the binary and find the instruction at the given offset.

    Args:
        binary_path: Path to the binary file
        offset_hex: Hex offset as a string (e.g., "205af")
        context_lines: Number of lines of context to show before/after (ignored if full_function=True)
        full_function: If True, return the entire function instead of just context

    Returns:
        dict with 'function', 'instructions', 'target_index' or None
    """
    if not os.path.exists(binary_path):
        return None

    offset_int = int(offset_hex, 16)

    # Try objdump first
    objdump_cmds = ["objdump", "llvm-objdump"]

    for objdump_cmd in objdump_cmds:
        try:
            # Disassemble the entire binary
            cmd = [objdump_cmd, "-d", binary_path]
            result = subprocess.run(cmd, capture_output=True, text=True, check=True)

            lines = result.stdout.split("\n")

            # Parse disassembly to find the offset
            current_function = None
            instructions = []
            target_index = None

            for line in lines:
                # Check for function header (e.g., "0000000000005ea1 <init_datadog>:")
                func_match = re.match(r"^([0-9a-f]+)\s+<(.+?)>:", line)
                if func_match:
                    # If we found our target in the previous function, return it
                    if target_index is not None and instructions:
                        if full_function:
                            # Return the entire function
                            return {
                                "function": current_function,
                                "instructions": instructions,
                                "target_index": target_index,
                            }
                        else:
                            # Return only context around target
                            start_idx = max(0, target_index - context_lines)
                            end_idx = min(
                                len(instructions), target_index + context_lines + 1
                            )
                            return {
                                "function": current_function,
                                "instructions": instructions[start_idx:end_idx],
                                "target_index": target_index - start_idx,
                            }

                    current_function = func_match.group(2)
                    instructions = []
                    target_index = None
                    continue

                # Check for instruction line (e.g., "    5ea1:	55                   	push   %rbp")
                inst_match = re.match(r"^\s+([0-9a-f]+):\s+([0-9a-f\s]+)\s+(.+)$", line)
                if inst_match and current_function:
                    inst_offset = int(inst_match.group(1), 16)
                    instruction = {
                        "offset": inst_offset,
                        "bytes": inst_match.group(2).strip(),
                        "disasm": inst_match.group(3).strip(),
                    }
                    instructions.append(instruction)

                    # Check if this is our target offset
                    if inst_offset == offset_int:
                        target_index = len(instructions) - 1

            # Check if we found it in the last function
            if target_index is not None and instructions:
                if full_function:
                    return {
                        "function": current_function,
                        "instructions": instructions,
                        "target_index": target_index,
                    }
                else:
                    start_idx = max(0, target_index - context_lines)
                    end_idx = min(len(instructions), target_index + context_lines + 1)
                    return {
                        "function": current_function,
                        "instructions": instructions[start_idx:end_idx],
                        "target_index": target_index - start_idx,
                    }

        except (subprocess.CalledProcessError, FileNotFoundError):
            continue

    return None


def get_elf_base_address(binary_path):
    """
    Get the base address where the ELF binary will be loaded in memory.

    Args:
        binary_path: Path to the ELF binary

    Returns:
        Base address as int, or 0 if it's position-independent
    """
    try:
        # Use readelf to get the program headers
        cmd = ["readelf", "-l", binary_path]
        result = subprocess.run(cmd, capture_output=True, text=True, check=True)

        # Look for the LOAD segment with the lowest virtual address
        min_vaddr = None
        for line in result.stdout.split("\n"):
            if "LOAD" in line:
                # Parse line like: "LOAD  0x0000000000000000 0x0000000000000000 0x0000000000000000"
                parts = line.split()
                if len(parts) >= 3:
                    try:
                        # Third column is typically VirtAddr
                        vaddr_str = parts[2]
                        if vaddr_str.startswith("0x"):
                            vaddr = int(vaddr_str, 16)
                            if min_vaddr is None or vaddr < min_vaddr:
                                min_vaddr = vaddr
                    except (ValueError, IndexError):
                        continue

        return min_vaddr if min_vaddr is not None else 0

    except (subprocess.CalledProcessError, FileNotFoundError):
        # Try with llvm-readelf
        try:
            cmd = ["llvm-readelf", "-l", binary_path]
            result = subprocess.run(cmd, capture_output=True, text=True, check=True)

            min_vaddr = None
            for line in result.stdout.split("\n"):
                if "LOAD" in line:
                    parts = line.split()
                    if len(parts) >= 3:
                        try:
                            vaddr_str = parts[2]
                            if vaddr_str.startswith("0x"):
                                vaddr = int(vaddr_str, 16)
                                if min_vaddr is None or vaddr < min_vaddr:
                                    min_vaddr = vaddr
                        except (ValueError, IndexError):
                            continue

            return min_vaddr if min_vaddr is not None else 0

        except (subprocess.CalledProcessError, FileNotFoundError):
            return 0


def find_ghidra(ghidra_path=None):
    """
    Find Ghidra installation on the system.

    Args:
        ghidra_path: Optional path to Ghidra installation directory

    Returns:
        Path to analyzeHeadless script or None
    """
    # If a path is provided, check it first
    if ghidra_path:
        # Handle various path formats
        # Could be pointing to: ghidra directory, ghidraRun, or analyzeHeadless directly
        if os.path.isfile(ghidra_path):
            # If it's a file, check if it's analyzeHeadless
            if "analyzeHeadless" in ghidra_path:
                return ghidra_path
            # If it's ghidraRun or in the root, look for support/analyzeHeadless
            ghidra_dir = os.path.dirname(ghidra_path)
        else:
            # It's a directory
            ghidra_dir = ghidra_path

        # Try to find analyzeHeadless in the support subdirectory
        analyze_headless = os.path.join(ghidra_dir, "support", "analyzeHeadless")
        if os.path.isfile(analyze_headless):
            return analyze_headless

        # Maybe they gave us the support directory
        analyze_headless = os.path.join(ghidra_dir, "analyzeHeadless")
        if os.path.isfile(analyze_headless):
            return analyze_headless

        print(f"⚠️  Could not find analyzeHeadless at {ghidra_path}", file=sys.stderr)
        print(
            f"    Expected: {os.path.join(ghidra_dir, 'support', 'analyzeHeadless')}",
            file=sys.stderr,
        )

    # Check PATH
    try:
        result = subprocess.run(
            ["which", "analyzeHeadless"], capture_output=True, text=True, check=False
        )
        if result.returncode == 0:
            return result.stdout.strip()
    except:
        pass

    # Common Ghidra installation paths
    possible_paths = [
        "/Applications/ghidra*/support/analyzeHeadless",
        "/opt/ghidra*/support/analyzeHeadless",
        "/usr/local/ghidra*/support/analyzeHeadless",
        os.path.expanduser("~/ghidra*/support/analyzeHeadless"),
        os.path.expanduser("~/Downloads/ghidra*/support/analyzeHeadless"),
    ]

    # Check common paths with glob
    import glob

    for path_pattern in possible_paths:
        matches = glob.glob(path_pattern)
        if matches:
            return matches[0]

    return None


def decompile_function_with_ghidra(
    binary_path,
    function_address,
    target_address=None,
    function_name=None,
    verbose=False,
):
    """
    Use Ghidra headless analyzer to decompile a function.

    Args:
        binary_path: Path to the binary file
        function_address: Address of the function start (as int)
        target_address: Specific address to highlight in decompilation (optional)
        function_name: Name of the function (optional, preferred over address)
        verbose: If True, print debug information

    Returns:
        Decompiled C code as string, or None if failed
    """
    ghidra_path = find_ghidra()
    if not ghidra_path:
        return None

    # Create temporary project directory
    project_dir = tempfile.mkdtemp(prefix="ghidra_project_")
    project_name = "stacktrace_analysis"

    # Create a subdirectory for scripts
    script_dir = os.path.join(project_dir, "scripts")
    os.makedirs(script_dir, exist_ok=True)

    # Create Ghidra Python script to decompile the function (Python is better supported than Java for headless)
    target_addr_str = f"0x{target_address:x}" if target_address else "None"
    script_content = (
        '''# DecompileFunction.py
# @category Decompiler

from ghidra.app.decompiler import DecompInterface
from ghidra.util.task import ConsoleTaskMonitor

# Configuration
FUNCTION_NAME = "'''
        + (function_name if function_name else "None")
        + """"
FUNCTION_ADDRESS = "0x"""
        + f"{function_address:x}"
        + '''"
TARGET_ADDRESS = "'''
        + target_addr_str
        + """"

func = None

# Try to find function by name first
if FUNCTION_NAME != "None":
    fm = currentProgram.getFunctionManager()
    functions = fm.getFunctions(True)
    for f in functions:
        if f.getName() == FUNCTION_NAME:
            func = f
            break

# If not found by name, try by address
if func is None:
    addr = currentProgram.getAddressFactory().getAddress(FUNCTION_ADDRESS)
    func = getFunctionContaining(addr)

if func is None:
    print("ERROR: No function found")
else:
    # Setup decompiler
    decompiler = DecompInterface()
    decompiler.openProgram(currentProgram)
    
    # Decompile
    results = decompiler.decompileFunction(func, 30, ConsoleTaskMonitor())
    
    if results.decompileCompleted():
        decomp_func = results.getDecompiledFunction()
        c_code = decomp_func.getC()
        
        # Try to map target address to source line
        target_line = -1
        if TARGET_ADDRESS != "None":
            try:
                target_addr = currentProgram.getAddressFactory().getAddress(TARGET_ADDRESS)
                func_start = func.getEntryPoint()
                listing = currentProgram.getListing()
                
                # Count instructions from function start to target
                inst_count = 0
                current_addr = func_start
                while current_addr.compareTo(target_addr) < 0:
                    inst = listing.getInstructionAt(current_addr)
                    if inst is None:
                        break
                    inst_count += 1
                    current_addr = inst.getMaxAddress().add(1)
                
                # Estimate line (roughly 3 instructions per C statement)
                # Skip variable declarations at the top
                lines = c_code.split(chr(10))  # Split by newline
                code_start = 0
                for i in range(len(lines)):
                    line = lines[i].strip()
                    if line and not line.startswith("undefined") and not line.startswith("int") and not line.startswith("long") and not line.startswith("ulong") and not line.startswith("char") and not line.startswith("void") and line not in ["{", "}"]:
                        if "local_" not in line[:25]:
                            code_start = i
                            break
                
                target_line = code_start + (inst_count / 3)
                
            except:
                pass
        
        print("===DECOMPILED_START===")
        if target_line >= 0:
            print("===TARGET_LINE:" + str(int(target_line)) + "===")
        print(c_code)
        print("===DECOMPILED_END===")
    else:
        print("ERROR: Decompilation failed")
    
    decompiler.dispose()
"""
    )

    script_file = os.path.join(script_dir, "DecompileFunction.py")
    with open(script_file, "w") as f:
        f.write(script_content)

    try:
        # Run Ghidra headless
        cmd = [
            ghidra_path,
            project_dir,
            project_name,
            "-import",
            binary_path,
            "-scriptPath",
            script_dir,
            "-postScript",
            "DecompileFunction.py",
            "-deleteProject",  # Clean up after
        ]

        if verbose:
            print(f"      Running: {' '.join(cmd)}", file=sys.stderr)
            print(f"      Binary: {binary_path}", file=sys.stderr)
            print(f"      Function address: 0x{function_address:x}", file=sys.stderr)
            if target_address:
                print(f"      Target address: 0x{target_address:x}", file=sys.stderr)

        result = subprocess.run(
            cmd,
            capture_output=True,
            text=True,
            timeout=60,  # 60 second timeout
            check=False,
        )

        # Parse output to extract decompiled code
        output = result.stdout
        error_output = result.stderr

        # Show Ghidra messages if verbose
        if verbose:
            print(f"      Ghidra exit code: {result.returncode}", file=sys.stderr)
            # Show key messages from Ghidra
            for line in output.split("\n"):
                if any(
                    keyword in line
                    for keyword in [
                        "Found function",
                        "Mapping target",
                        "Found target at line",
                        "Decompiling function",
                        "ERROR:",
                    ]
                ):
                    print(f"      Ghidra: {line.strip()}", file=sys.stderr)

        # Check for errors
        if result.returncode != 0:
            print(f"  ⚠️  Ghidra exited with code {result.returncode}", file=sys.stderr)
            if "ERROR" in output or "ERROR" in error_output:
                # Extract error messages
                for line in (output + "\n" + error_output).split("\n"):
                    if "ERROR" in line or "Exception" in line:
                        print(f"      {line.strip()}", file=sys.stderr)

        start_marker = "===DECOMPILED_START==="
        end_marker = "===DECOMPILED_END==="
        target_line_marker = "===TARGET_LINE:"

        if start_marker in output and end_marker in output:
            start_idx = output.find(start_marker) + len(start_marker)
            end_idx = output.find(end_marker)
            decompiled_section = output[start_idx:end_idx].strip()

            # Check for target line marker
            target_line = None
            if target_line_marker in decompiled_section:
                target_line_start = decompiled_section.find(target_line_marker)
                target_line_end = decompiled_section.find(
                    "===", target_line_start + len(target_line_marker)
                )
                target_line_str = decompiled_section[
                    target_line_start + len(target_line_marker) : target_line_end
                ]
                try:
                    target_line = int(target_line_str)
                except:
                    pass
                # Remove the marker from the decompiled code
                marker_end = decompiled_section.find("\n", target_line_start)
                if marker_end == -1:
                    marker_end = target_line_end + 3
                decompiled_section = (
                    decompiled_section[:target_line_start]
                    + decompiled_section[marker_end + 1 :]
                )

            decompiled = decompiled_section.strip()

            # Return both the code and the target line
            return {"code": decompiled, "target_line": target_line}
        else:
            # Debug: save output for inspection
            debug_file = os.path.join(project_dir, "ghidra_output.txt")
            with open(debug_file, "w") as f:
                f.write("=== STDOUT ===\n")
                f.write(output)
                f.write("\n\n=== STDERR ===\n")
                f.write(error_output)
            print("  ⚠️  Decompilation markers not found in output", file=sys.stderr)
            print(f"      Debug output saved to: {debug_file}", file=sys.stderr)

    except subprocess.TimeoutExpired:
        print("  ⚠️  Ghidra decompilation timed out", file=sys.stderr)
    except Exception as e:
        print(f"  ⚠️  Ghidra decompilation failed: {e}", file=sys.stderr)
    finally:
        # Cleanup - but keep on error for debugging
        if "debug_file" not in locals():
            import shutil

            try:
                shutil.rmtree(project_dir, ignore_errors=True)
            except:
                pass
        else:
            print(
                f"      Keeping project dir for debugging: {project_dir}",
                file=sys.stderr,
            )

    return None


def format_disassembly(disasm_info, context_lines=10):
    """
    Format disassembly output with the target instruction highlighted.

    Returns:
        list of formatted strings
    """
    if not disasm_info:
        return None

    instructions = disasm_info["instructions"]
    target_index = disasm_info["target_index"]

    lines = []
    for i in range(len(instructions)):
        inst = instructions[i]
        offset_str = f"{inst['offset']:08x}"

        # Highlight the target instruction
        if i == target_index:
            marker = ">>>"
            line = f"  {marker} {offset_str}:  {inst['disasm']}"
        else:
            marker = "   "
            line = f"  {marker} {offset_str}:  {inst['disasm']}"

        lines.append(line)

    return lines


def generate_html_output(results, output_file):
    """
    Generate an HTML file with complete disassembly for each stack frame.
    """
    html_content = """<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Stacktrace Analysis</title>
    <style>
        body {
            font-family: 'Segoe UI', Tahoma, Geneva, Verdana, sans-serif;
            margin: 0;
            padding: 20px;
            background-color: #f5f5f5;
        }
        .container {
            max-width: 1400px;
            margin: 0 auto;
            background-color: white;
            padding: 30px;
            border-radius: 8px;
            box-shadow: 0 2px 10px rgba(0,0,0,0.1);
        }
        h1 {
            color: #333;
            border-bottom: 3px solid #632ca6;
            padding-bottom: 10px;
        }
        .frame {
            margin: 20px 0;
            border: 1px solid #ddd;
            border-radius: 5px;
            overflow: hidden;
        }
        .frame-header {
            background: linear-gradient(135deg, #632ca6 0%, #8b5ad5 100%);
            color: white;
            padding: 15px 20px;
            cursor: pointer;
            display: flex;
            justify-content: space-between;
            align-items: center;
        }
        .frame-header:hover {
            background: linear-gradient(135deg, #7a3dc4 0%, #9d6be3 100%);
        }
        .frame-number {
            font-weight: bold;
            font-size: 1.2em;
            margin-right: 15px;
        }
        .frame-info {
            flex-grow: 1;
        }
        .function-name {
            font-size: 1.1em;
            font-weight: bold;
            margin-bottom: 5px;
        }
        .binary-info {
            font-size: 0.9em;
            opacity: 0.9;
        }
        .toggle-icon {
            font-size: 1.5em;
            transition: transform 0.3s;
        }
        .frame-content {
            max-height: 0;
            overflow: hidden;
            transition: max-height 0.3s ease-out;
            background-color: #1e1e1e;
        }
        .frame-content.active {
            max-height: 10000px;
        }
        .frame.expanded .toggle-icon {
            transform: rotate(180deg);
        }
        .code-container {
            display: flex;
            gap: 0;
            background-color: #1e1e1e;
        }
        .code-pane {
            flex: 1;
            min-width: 0;
        }
        .code-pane.disassembly-pane {
            border-right: 2px solid #3e3e3e;
        }
        .code-header {
            background-color: #2d2d30;
            color: #cccccc;
            padding: 8px 15px;
            font-weight: bold;
            border-bottom: 1px solid #3e3e3e;
            font-size: 12px;
            text-transform: uppercase;
            letter-spacing: 0.5px;
        }
        .disassembly {
            padding: 20px;
            font-family: 'Consolas', 'Monaco', 'Courier New', monospace;
            font-size: 13px;
            line-height: 1.6;
            color: #d4d4d4;
            overflow-x: auto;
        }
        .decompiled {
            padding: 20px;
            font-family: 'Consolas', 'Monaco', 'Courier New', monospace;
            font-size: 13px;
            line-height: 1.6;
            color: #d4d4d4;
            overflow-x: auto;
            white-space: pre;
        }
        .decompiled-line {
            display: block;
            padding: 2px 0;
        }
        .decompiled-line.target {
            background-color: #4a2c6d;
            border-left: 4px solid #ffd700;
            padding-left: 10px;
            margin-left: -10px;
            font-weight: bold;
        }
        .decompiled-line .line-marker {
            color: #ffd700;
            margin-right: 8px;
        }
        .decompiled .keyword {
            color: #569cd6;
        }
        .decompiled .type {
            color: #4ec9b0;
        }
        .decompiled .function {
            color: #dcdcaa;
        }
        .decompiled .comment {
            color: #6a9955;
            font-style: italic;
        }
        .instruction {
            white-space: pre;
            padding: 2px 0;
        }
        .instruction.target {
            background-color: #4a2c6d;
            border-left: 4px solid #ffd700;
            padding-left: 10px;
            margin-left: -10px;
            font-weight: bold;
        }
        .offset {
            color: #569cd6;
            margin-right: 10px;
        }
        .marker {
            color: #ffd700;
            margin-right: 5px;
        }
        .asm-instruction {
            color: #c586c0;
        }
        .asm-operand {
            color: #4ec9b0;
        }
        .error {
            color: #f48771;
            padding: 20px;
            font-style: italic;
        }
        .stats {
            background-color: #f0f0f0;
            padding: 15px;
            border-radius: 5px;
            margin-bottom: 20px;
        }
        .stats-item {
            display: inline-block;
            margin-right: 30px;
        }
        .stats-label {
            font-weight: bold;
            color: #666;
        }
        .button {
            background-color: #632ca6;
            color: white;
            border: none;
            padding: 10px 20px;
            border-radius: 5px;
            cursor: pointer;
            margin: 5px;
        }
        .button:hover {
            background-color: #7a3dc4;
        }
        .toolbar {
            margin-bottom: 20px;
        }
    </style>
</head>
<body>
    <div class="container">
        <h1>🔍 Stacktrace Analysis Report</h1>
        
        <div class="toolbar">
            <button class="button" onclick="expandAll()">Expand All</button>
            <button class="button" onclick="collapseAll()">Collapse All</button>
        </div>
        
        <div class="stats">
            <div class="stats-item">
                <span class="stats-label">Total Frames:</span> <span id="total-frames">0</span>
            </div>
            <div class="stats-item">
                <span class="stats-label">Resolved:</span> <span id="resolved-frames">0</span>
            </div>
            <div class="stats-item">
                <span class="stats-label">Generated:</span> <span id="generation-time"></span>
            </div>
        </div>
        
        <div id="frames">
"""

    frame_number = 0
    resolved_count = 0

    for result in results:
        if not result.get("parsed"):
            continue

        frame_number += 1

        # Generate frame HTML
        function_name = result["function"]
        binary_path = result["binary_path"]
        offset = result["offset"]
        version = result.get("version", "unknown")

        html_content += f"""
        <div class="frame" id="frame-{frame_number}">
            <div class="frame-header" onclick="toggleFrame({frame_number})">
                <span class="frame-number">#{frame_number}</span>
                <div class="frame-info">
                    <div class="function-name">{function_name}</div>
                    <div class="binary-info">
                        {binary_path} +0x{offset} (v{version})
                    </div>
                </div>
                <span class="toggle-icon">▼</span>
            </div>
            <div class="frame-content" id="frame-content-{frame_number}">
"""

        if result.get("error"):
            html_content += f"""
                <div class="error">⚠️ {result["error"]}</div>
"""
        elif result.get("disassembly"):
            resolved_count += 1
            disasm = result["disassembly"]
            decompiled = result.get("decompiled")

            html_content += """
                <div class="code-container">
"""

            # Disassembly pane
            html_content += """
                    <div class="code-pane disassembly-pane">
                        <div class="code-header">📋 Assembly</div>
                        <div class="disassembly">
"""

            instructions = disasm["instructions"]
            target_index = disasm["target_index"]

            for i, inst in enumerate(instructions):
                is_target = i == target_index
                target_class = " target" if is_target else ""
                marker = ">>>" if is_target else "   "

                # Parse instruction for syntax highlighting
                disasm_text = inst["disasm"]

                html_content += f"""<div class="instruction{target_class}">"""
                html_content += f"""<span class="marker">{marker}</span>"""
                html_content += (
                    f"""<span class="offset">{inst["offset"]:08x}:</span> """
                )
                html_content += (
                    f"""<span class="asm-instruction">{disasm_text}</span>"""
                )
                html_content += """</div>\n"""

            html_content += """
                        </div>
                    </div>
"""

            # Decompiled pane (if available)
            if decompiled:
                import html as html_module

                # Extract code and target line
                if isinstance(decompiled, dict):
                    code_text = decompiled.get("code", decompiled)
                    target_line = decompiled.get("target_line")
                else:
                    code_text = decompiled
                    target_line = None

                html_content += """
                    <div class="code-pane decompiled-pane">
                        <div class="code-header">🔍 Decompiled (Ghidra)"""

                if target_line is not None:
                    html_content += f""" - Line {target_line + 1} highlighted"""

                html_content += """</div>
                        <div class="decompiled">"""

                # Split into lines and highlight the target line
                lines = code_text.split("\n")
                for i, line in enumerate(lines):
                    escaped_line = html_module.escape(line)

                    # Highlight the target line
                    if target_line is not None and i == target_line:
                        html_content += f"""<span class="decompiled-line target"><span class="line-marker">► </span>{escaped_line}</span>\n"""
                    elif (
                        line.strip()
                    ):  # Only render non-empty lines (unless it's the target)
                        html_content += (
                            f"""<span class="decompiled-line">{escaped_line}</span>\n"""
                        )

                html_content += """
                        </div>
                    </div>
"""

            html_content += """
                </div>
"""
        else:
            html_content += """
                <div class="error">⚠️ Could not disassemble at this offset</div>
"""

        html_content += """
            </div>
        </div>
"""

    # Add JavaScript and closing HTML
    html_content += f"""
        </div>
    </div>
    
    <script>
        // Set statistics
        document.getElementById('total-frames').textContent = {frame_number};
        document.getElementById('resolved-frames').textContent = {resolved_count};
        document.getElementById('generation-time').textContent = new Date().toLocaleString();
        
        function toggleFrame(frameNum) {{
            const frame = document.getElementById('frame-' + frameNum);
            const content = document.getElementById('frame-content-' + frameNum);
            
            frame.classList.toggle('expanded');
            content.classList.toggle('active');
        }}
        
        function expandAll() {{
            const frames = document.querySelectorAll('.frame');
            const contents = document.querySelectorAll('.frame-content');
            
            frames.forEach(frame => frame.classList.add('expanded'));
            contents.forEach(content => content.classList.add('active'));
        }}
        
        function collapseAll() {{
            const frames = document.querySelectorAll('.frame');
            const contents = document.querySelectorAll('.frame-content');
            
            frames.forEach(frame => frame.classList.remove('expanded'));
            contents.forEach(content => content.classList.remove('active'));
        }}
        
        // Auto-expand first frame
        if (document.getElementById('frame-1')) {{
            toggleFrame(1);
        }}
    </script>
</body>
</html>
"""

    # Write to file
    with open(output_file, "w") as f:
        f.write(html_content)

    print(f"\n✓ HTML report generated: {output_file}")
    print("  Open it in a browser to view the complete disassembly")

    return output_file


def find_binary_in_package(package_dir, relative_path):
    """
    Find the binary file in the downloaded package.
    datadog-package decompose creates a 'contents/' subdirectory.
    """
    # Try in contents/ subdirectory (datadog-package decompose structure)
    contents_path = os.path.join(package_dir, "contents", relative_path)
    if os.path.exists(contents_path):
        return contents_path

    # Try direct path
    full_path = os.path.join(package_dir, relative_path)
    if os.path.exists(full_path):
        return full_path

    # Try to find it recursively
    filename = os.path.basename(relative_path)
    for root, dirs, files in os.walk(package_dir):
        if filename in files:
            candidate = os.path.join(root, filename)
            # Check if it matches the relative path structure
            if candidate.endswith(relative_path):
                return candidate

    # Just try to find any file with the same name
    for root, dirs, files in os.walk(package_dir):
        if filename in files:
            return os.path.join(root, filename)

    return None


def process_stacktrace(
    stacktrace_text,
    work_dir=None,
    os_type="linux",
    arch="amd64",
    full_disasm=False,
    use_ghidra=False,
    ghidra_path=None,
    verbose=False,
):
    """
    Process a complete stacktrace and resolve all addresses.

    Args:
        stacktrace_text: The stacktrace text to process
        work_dir: Working directory for downloads
        os_type: Operating system (linux, windows, etc.)
        arch: Architecture (amd64, arm64, etc.)
        full_disasm: If True, disassemble entire functions (for HTML output)
        use_ghidra: If True, attempt to use Ghidra for decompilation
        ghidra_path: Optional path to Ghidra installation
        verbose: If True, print debug information
    """
    lines = stacktrace_text.strip().split("\n")
    results = []
    versions_downloaded = {}
    ghidra_available = None

    if work_dir is None:
        work_dir = tempfile.mkdtemp(prefix="stacktrace_resolve_")
        print(f"Working directory: {work_dir}\n")

    # Check for Ghidra once if requested
    if use_ghidra:
        ghidra_available = find_ghidra(ghidra_path)
        if ghidra_available:
            print(f"✓ Found Ghidra: {ghidra_available}")
            print("  Decompilation will be included in output\n")
        else:
            print("⚠️  Ghidra not found, skipping decompilation\n")
            if ghidra_path:
                print(f"    Searched at: {ghidra_path}\n", file=sys.stderr)

    for line in lines:
        parsed = parse_stacktrace_line(line)
        if not parsed:
            # Skip lines that don't match the pattern
            results.append({"original": line, "parsed": False})
            continue

        function_name, binary_path, offset = parsed
        version = extract_version_from_path(binary_path)
        relative_path = extract_relative_path(binary_path)

        result = {
            "original": line,
            "parsed": True,
            "function": function_name,
            "binary_path": binary_path,
            "offset": offset,
            "version": version,
            "relative_path": relative_path,
            "resolved": None,
        }

        if version:
            # Download package if not already downloaded
            if version not in versions_downloaded:
                package_dir = download_package(version, work_dir, os_type, arch)
                versions_downloaded[version] = package_dir
            else:
                package_dir = versions_downloaded[version]

            if package_dir:
                # Find the binary in the package
                binary_file = find_binary_in_package(package_dir, relative_path)

                if binary_file:
                    result["binary_file"] = binary_file
                    # Disassemble at the offset
                    disasm = disassemble_at_offset(
                        binary_file, offset, full_function=full_disasm
                    )
                    result["disassembly"] = disasm

                    # Decompile with Ghidra if available and requested
                    if use_ghidra and ghidra_available and disasm:
                        # Get the function start address from disassembly
                        if disasm.get("instructions"):
                            func_start_addr = disasm["instructions"][0]["offset"]
                            # Get the target address (the actual instruction from stacktrace)
                            target_addr = int(offset, 16)
                            print(
                                f"  Decompiling {function_name} at 0x{func_start_addr:x} (target: 0x{target_addr:x})..."
                            )
                            decompiled = decompile_function_with_ghidra(
                                binary_file,
                                func_start_addr,
                                target_address=target_addr,
                                function_name=function_name,
                                verbose=verbose,
                            )
                            if decompiled:
                                result["decompiled"] = decompiled
                                print("  ✓ Decompiled successfully")
                                if (
                                    isinstance(decompiled, dict)
                                    and decompiled.get("target_line") is not None
                                ):
                                    print(
                                        f"    ► Target line: {decompiled['target_line'] + 1}"
                                    )
                                elif verbose:
                                    print("    No specific target line mapping found")
                            else:
                                print("  ⚠️  Decompilation failed")
                else:
                    result["error"] = f"Binary not found: {relative_path}"
            else:
                result["error"] = "Failed to download package"
        else:
            result["error"] = "Could not extract version from path"

        results.append(result)

    return results


def print_results(results):
    """
    Print the resolved stacktrace results in a readable format.
    """
    print("\n" + "=" * 80)
    print("RESOLVED STACKTRACE")
    print("=" * 80 + "\n")

    unresolved_count = 0

    for i, result in enumerate(results):
        if not result.get("parsed"):
            print(f"{i + 1}. {result['original']}")
            print()
            continue

        print(f"{i + 1}. {result['function']}")
        print(f"   Binary: {result['binary_path']}")
        print(f"   Offset: +0x{result['offset']}")

        if result.get("version"):
            print(f"   Version: {result['version']}")

        if result.get("binary_file"):
            print(f"   ✓ Found binary: {result['binary_file']}")

        # Show decompiled info if available
        if result.get("decompiled"):
            decompiled = result["decompiled"]
            if (
                isinstance(decompiled, dict)
                and decompiled.get("target_line") is not None
            ):
                print(
                    f"   📍 Decompiled with Ghidra (line {decompiled['target_line'] + 1} highlighted in HTML)"
                )

        if result.get("error"):
            print(f"   ⚠️  Error: {result['error']}")
        elif result.get("disassembly"):
            disasm = result["disassembly"]
            print(f"\n   📍 Function: {disasm['function']}")
            print(
                f"   Disassembly (>>> marks the instruction at offset 0x{result['offset']}):"
            )
            print()

            # Format and print disassembly
            formatted_lines = format_disassembly(disasm, context_lines=8)
            if formatted_lines:
                for line in formatted_lines:
                    print(f"   {line}")
            else:
                print("   ⚠️  Could not format disassembly")
        else:
            print("   ⚠️  Could not disassemble at this offset")
            unresolved_count += 1

        print()


def main():
    parser = argparse.ArgumentParser(
        description="Resolve Datadog stacktraces with offsets to source code locations",
        formatter_class=argparse.RawDescriptionHelpFormatter,
        epilog="""
Examples:
    python resolve_stacktrace.py stacktrace.txt
    cat stacktrace.txt | python resolve_stacktrace.py
    python resolve_stacktrace.py --input stacktrace.txt --work-dir /tmp/debug
        """,
    )

    parser.add_argument(
        "input_file",
        nargs="?",
        help="File containing the stacktrace (reads from stdin if not provided)",
    )

    parser.add_argument(
        "--work-dir",
        help="Directory to download packages to (creates temp dir if not specified)",
    )

    parser.add_argument(
        "--keep-work-dir",
        action="store_true",
        help="Keep the work directory after processing (useful for debugging)",
    )

    parser.add_argument(
        "--arch",
        default="amd64",
        help="Architecture for package download (default: amd64, options: amd64, arm64)",
    )

    parser.add_argument(
        "--html",
        metavar="OUTPUT_FILE",
        help="Generate an HTML report with complete function disassembly",
    )

    parser.add_argument(
        "--ghidra",
        action="store_true",
        help="Use Ghidra decompiler (if available) to show decompiled C code alongside assembly",
    )

    parser.add_argument(
        "--ghidra-path",
        metavar="PATH",
        help="Path to Ghidra installation directory (e.g., /opt/ghidra_11.0 or ~/Downloads/ghidra_11.4.1_PUBLIC)",
    )

    parser.add_argument(
        "--verbose",
        "-v",
        action="store_true",
        help="Enable verbose output for debugging",
    )

    args = parser.parse_args()

    # Read stacktrace
    if args.input_file:
        try:
            with open(args.input_file, "r") as f:
                stacktrace_text = f.read()
        except FileNotFoundError:
            print(f"Error: File not found: {args.input_file}", file=sys.stderr)
            return 1
    else:
        if sys.stdin.isatty():
            print(
                "Error: No input provided. Provide a file or pipe input via stdin.",
                file=sys.stderr,
            )
            parser.print_help()
            return 1
        stacktrace_text = sys.stdin.read()

    # Process stacktrace (always use linux as OS)
    work_dir = args.work_dir
    full_disasm = args.html is not None  # Get full function disassembly for HTML output
    use_ghidra = (
        args.ghidra and args.html is not None
    )  # Only use Ghidra for HTML output
    results = process_stacktrace(
        stacktrace_text,
        work_dir,
        "linux",
        args.arch,
        full_disasm=full_disasm,
        use_ghidra=use_ghidra,
        ghidra_path=args.ghidra_path,
        verbose=args.verbose,
    )

    # Generate HTML output if requested
    if args.html:
        generate_html_output(results, args.html)

    # Print results to console
    print_results(results)

    # Cleanup
    if not args.keep_work_dir and work_dir and not args.work_dir:
        import shutil

        try:
            shutil.rmtree(work_dir)
            print(f"Cleaned up work directory: {work_dir}")
        except Exception as e:
            print(f"Warning: Could not clean up work directory: {e}", file=sys.stderr)

    return 0


if __name__ == "__main__":
    sys.exit(main())
