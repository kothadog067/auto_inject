This is a copy of [injdrv][injdrv] with some simplifications to keep only the code needed to inject into x64 processes.

### Build

Building the project requires the [WDK][wdk] and Visual Studio 2022 to be installed on the system. 

### Usage

Enable [Test-Signing][test-signing] boot configuration option (note that you'll need administrative privileges to use
`bcdedit`) and reboot the machine:

```
bcdedit /set testsigning on
shutdown /r /t 0
```

Now open administrator command line and run following command:

`injldr -i`

The `-i` option installs the driver. After the driver is installed, it waits for newly created processes.
When a new process is created, it is hooked.

To uninstall the driver, run `injldr -u`.

### Debug logs

The driver must be compiled in Debug configuration to see debug logs.

To view the debug logs use [DebugView][debugview].

Before you can see the logs, you need to set the following registry key:

```
reg add "HKLM\SYSTEM\CurrentControlSet\Control\Session Manager\Debug Print Filter" /v DEFAULT /t REG_DWORD /d 0xFFFFFFFF
```


[wdk]: <https://docs.microsoft.com/en-us/windows-hardware/drivers/download-the-wdk>
[injdrv]: <https://github.com/wbenny/injdrv>
[debugview]: <https://docs.microsoft.com/en-us/sysinternals/downloads/debugview>
