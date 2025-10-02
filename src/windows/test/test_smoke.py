import pefile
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
def test_dll_dependencies(dll_path):
    imported_dlls = get_imported_dlls(dll_path)
    assert imported_dlls == ["kernel32.dll"]


@pytest.mark.windows
def test_java(run_with_dll):
    stdout, _ = run_with_dll("java HelloWorld")
    assert stdout
    assert b"datadog.trace" in stdout


@pytest.mark.windows
def test_dotnet(run_with_dll):
    stdout, _ = run_with_dll(f"dotnet HelloWorld.dll")
    assert stdout
    assert b"Datadog.Trace.dll" in stdout
