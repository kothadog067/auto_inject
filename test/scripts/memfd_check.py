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
    if not os.readlink(file).startswith(os.environ["MEMFD_LANGUAGE_DETECT_FILENAME"]):
        continue
    print(Path(file).read_text())
    exit()

print("memfd-file-not-found")
