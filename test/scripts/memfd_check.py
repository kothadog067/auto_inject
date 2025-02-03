from pathlib import Path
import glob
import os

if os.environ["DD_INJECTION_ENABLED"] != "tracer":
    print("missing-env")
    exit()

pid = os.getpid()
for file in glob.glob(f"/proc/{pid}/fd/*"):
    if not os.path.islink(file):
        continue
    if os.environ["MEMFD_LANGUAGE_DETECT_FILENAME"] not in os.readlink(file):
        continue
    print(Path(file).read_text())
    exit()

print("memfd-file-not-found")
