from elftools.elf.elffile import ELFFile
import argparse, re, signal

def scan(path):
    with open(path, 'rb') as f:
        for s in ELFFile(f).iter_sections(): print(f"  - {s.name}")

def search(path, section, pattern):
    regex = re.compile(pattern.encode())
    with open(path, 'rb') as f:
        elf = ELFFile(f)
        sections = [elf.get_section_by_name(section)] if section else list(elf.iter_sections())
        for s in sections:
            if s is None: continue
            try: data = s.data()
            except: continue
            for m in regex.finditer(data):
                try: v = repr(m.group().decode())
                except: v = m.group().hex()
                print(f"{s.name};0x{m.start():08x};{m.start()};{v}")

def main():
    p = argparse.ArgumentParser()
    p.add_argument("files", nargs='+')
    p.add_argument("-s", "--section")
    p.add_argument("-p", "--pattern")
    a = p.parse_args()
    for f in a.files: search(f, a.section, a.pattern) if a.pattern else scan(f)

if __name__ == "__main__":
    signal.signal(signal.SIGPIPE, signal.SIG_DFL)
    main()
