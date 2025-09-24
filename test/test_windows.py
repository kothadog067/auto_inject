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


@pytest.mark.smoke
@pytest.mark.windows
def test_dll_dependencies(injector_dll_path):
    imported_dlls = get_imported_dlls(injector_dll_path)
    assert imported_dlls == ["kernel32.dll"]


