import pefile
import sys
import os
import pytest


def get_imported_dlls(dllpath: str) -> list[str]:
    res = []
    try:
        pe = pefile.PE(dllpath)
        if not pe.is_dll():
            return res

        pe.parse_data_directories()
        for e in pe.DIRECTORY_ENTRY_IMPORT:
            res.append(e.dll.decode().lower())

        return res
    except:
        return res


@pytest.mark.windows
def test_windows_dll_dependencies():
    dllpath = (
        "/Users/damien.mehala/workspace/auto_inject/src/windows/build-win/dd-inject.dll"
    )
    imported_dlls = get_imported_dlls(dllpath)
    assert imported_dlls == ["kernel32.dll"]
