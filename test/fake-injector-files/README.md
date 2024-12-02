## Fake Injector Files

This folder contains output files for the fake injector. To create files, from any python shell

```
with open("example_file_name", "wb") as f:
   f.write(b"\0\0\0\0\0\0\0\1\0\0\0\0\0\0\0\1\0")
```

replacing the binary data with the appropriate data