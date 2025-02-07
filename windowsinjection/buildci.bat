call "%VSTUDIO_ROOT%\VC\Auxiliary\Build\vcvars64.bat"
msbuild c:\mnt\windowsinjection\inj.sln /p:Configuration=Debug /p:Platform="x64"
