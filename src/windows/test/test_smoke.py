import pefile
import pytest

def with_dll(cmd):
    inject_cmd = "C:\\datadog\\bin\\runWithDll.exe C:\\datadog\\bin\\dd-inject.dll".split()
    return inject_cmd + cmd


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
def test_dotnet(ctx):
    cmd = "dotnet C:\\apps\\dotnet\\bin\Debug\\net9.0\\dotnet.dll".split()
    out, err = ctx.run(cmd)
    assert not err
    assert "Datadog.Trace is not available" in out

    out, err = ctx.run(with_dll(cmd))
    assert not err
    assert "Datadog.Trace is available" in out


