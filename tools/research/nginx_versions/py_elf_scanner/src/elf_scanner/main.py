from elftools.elf.elffile import ELFFile
import argparse
import os
import re
import sys
import signal

def scan_elf_file(filepath):
    """
    Scans an ELF file and lists all its sections.
    """
    if not os.path.exists(filepath):
        print(f"Error: File not found at {filepath}")
        return
    if not os.path.isfile(filepath):
        print(f"Error: {filepath} is not a file.")
        return

    try:
        with open(filepath, 'rb') as f:
            elffile = ELFFile(f)

            print(f"Scanning ELF file: {filepath}")
            print("-----------------------------------")
            print("Sections:")
            for section in elffile.iter_sections():
                print(f"  - {section.name}")
            print("-----------------------------------")

    except Exception as e:
        print(f"Error processing ELF file {filepath}: {e}")

def search_section_pattern(filepath, section_name, pattern):
    """
    Searches for a regexp pattern in ELF section(s).
    If section_name is None, searches all sections.
    Returns offsets from the start of each section where matches are found.
    """
    if not os.path.exists(filepath):
        print(f"Error: File not found at {filepath}")
        return
    if not os.path.isfile(filepath):
        print(f"Error: {filepath} is not a file.")
        return

    try:
        regex = re.compile(pattern.encode('utf-8'))
    except re.error as e:
        print(f"Error: Invalid regular expression: {e}")
        return

    try:
        with open(filepath, 'rb') as f:
            elffile = ELFFile(f)

            # Determine which sections to search
            if section_name is None:
                sections_to_search = list(elffile.iter_sections())
            else:
                section = elffile.get_section_by_name(section_name)
                if section is None:
                    print(f"Error: Section '{section_name}' not found in {filepath}")
                    print("Available sections:")
                    for s in elffile.iter_sections():
                        print(f"  - {s.name}")
                    return
                sections_to_search = [section]

            total_matches = 0
            for section in sections_to_search:
                # Skip empty sections or sections without data
                try:
                    section_data = section.data()
                except Exception:
                    continue

                if not section_data:
                    continue

                # Search for pattern matches
                matches = list(regex.finditer(section_data))

                if matches:
                    for match in matches:
                        offset = match.start()
                        matched_bytes = match.group()
                        # Try to decode as UTF-8 for display, fallback to hex
                        try:
                            matched_str = matched_bytes.decode('utf-8')
                            print(f"{section.name};0x{offset:08x};{offset};{repr(matched_str)}")
                        except UnicodeDecodeError:
                            print(f"{section.name};0x{offset:08x};{offset};{matched_bytes.hex()}")
                    total_matches += len(matches)

            if total_matches == 0:
                if section_name:
                    print(f"No matches found for pattern '{pattern}' in section '{section_name}' of {filepath}")
                else:
                    print(f"No matches found for pattern '{pattern}' in any section of {filepath}")

    except Exception as e:
        print(f"Error processing ELF file {filepath}: {e}")


def main():
    parser = argparse.ArgumentParser(
        description="Scan ELF file(s) and list sections, or search for patterns."
    )
    parser.add_argument(
        "elf_files",
        nargs='+',
        help="Path(s) to the ELF file(s) to scan."
    )
    parser.add_argument(
        "-s", "--section",
        help="Name of the section to search in (e.g., .rodata, .text). If omitted with -p, searches all sections."
    )
    parser.add_argument(
        "-p", "--pattern",
        help="Regular expression pattern to search for"
    )
    args = parser.parse_args()

    # If pattern is provided, search for it
    if args.pattern:
        for filepath in args.elf_files:
            search_section_pattern(filepath, args.section, args.pattern)
    elif args.section:
        # Section without pattern doesn't make sense
        print("Error: --pattern is required when using --section")
    else:
        # Default behavior: list sections for each file
        for filepath in args.elf_files:
            scan_elf_file(filepath)

if __name__ == "__main__":
    # Handle broken pipe gracefully (e.g., when piping to head)
    signal.signal(signal.SIGPIPE, signal.SIG_DFL)
    try:
        main()
    except BrokenPipeError:
        # Quietly exit on broken pipe
        sys.stdout = None
        sys.exit(0)
