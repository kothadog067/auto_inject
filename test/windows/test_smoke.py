import pefile
import pytest


def get_imported_dlls(dllpath: str) -> list[str]:
    res = []
    pe = pefile.PE(dllpath)
    if not pe.is_dll():
        raise Exception(f"invalid file type: expected a DLL at '{dllpath}'")

    pe.parse_data_directories()
    for e in pe.DIRECTORY_ENTRY_IMPORT:
        res.append(e.dll.decode().lower())

    return res


def get_ordinal_functions(dllpath: str) -> list[str]:
    res = []
    pe = pefile.PE(dllpath)
    if not pe.is_dll():
        raise Exception(f"invalid file type: expected a DLL at '{dllpath}'")

    pe.parse_data_directories()
    for e in pe.DIRECTORY_ENTRY_EXPORT.symbols:
        if e.ordinal == 1:
            res.append(e.name)

    return res


def get_delay_load_dlls(dllpath: str) -> list[str]:
    res = []
    pe = pefile.PE(dllpath)
    if not pe.is_dll():
        raise Exception(f"invalid file type: expected a DLL at '{dllpath}'")

    pe.parse_data_directories()
    if hasattr(pe, "DIRECTORY_ENTRY_DELAY_IMPORT"):
        for e in pe.DIRECTORY_ENTRY_DELAY_IMPORT:
            res.append(e.dll.decode().lower())

    return res


@pytest.mark.smoke
@pytest.mark.windows
def test_dll_dependencies(dll_path):
    imported_dlls = get_imported_dlls(dll_path)
    assert sorted(imported_dlls) == sorted(
        [
            "kernel32.dll",
        ]
    )


@pytest.mark.smoke
@pytest.mark.windows
def test_ordinal_exports(dll_path):
    """
    Ensures at least one function is exported at ordinal #1.
    Ordinal #1 is required to satisfy import resolution for the PE loader
    to successfully resolve the import.
    """
    ordinal_func = get_ordinal_functions(dll_path)
    assert len(ordinal_func) == 1


@pytest.mark.smoke
@pytest.mark.windows
def test_delay_load_dependencies(dll_path):
    delay_load_dlls = get_delay_load_dlls(dll_path)
    assert sorted(delay_load_dlls) == sorted(
        [
            "bcrypt.dll",
            "ws2_32.dll",
        ]
    )
