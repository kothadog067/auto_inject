#pragma once

// Prevent usage of functions that can cause a deadlock or a crash if used in `DllMain`.
// <https://learn.microsoft.com/en-us/windows/win32/dlls/dynamic-link-library-best-practices>
#define DD_ERR_MSG(X) "Do not use " X ". It can cause a deadlock or a crash."

#define LoadLibrary _Static_assert(0, DD_ERR_MSG("LoadLibrary"))
#define LoadLibraryA _Static_assert(0, DD_ERR_MSG("LoadLibraryA"))
#define LoadLibraryW _Static_assert(0, DD_ERR_MSG("LoadLibraryW"))

#define LoadLibraryEx _Static_assert(0, DD_ERR_MSG("LoadLibraryEx"))
#define LoadLibraryExA _Static_assert(0, DD_ERR_MSG("LoadLibraryExA"))
#define LoadLibraryExW _Static_assert(0, DD_ERR_MSG("LoadLibraryExW"))

#define GetStringTypeA _Static_assert(0, DD_ERR_MSG("GetStringTypeA"))
#define GetStringTypeW _Static_assert(0, DD_ERR_MSG("GetStringTypeW"))
#define GetStringTypeEx _Static_assert(0, DD_ERR_MSG("GetStringTypeEx"))

#define CoInitializeEx _Static_assert(0, DD_ERR_MSG("CoInitializeEx"))

#define CreateProcess _Static_assert(0, DD_ERR_MSG("CreateProcess"))

#define CreateThread _Static_assert(0, DD_ERR_MSG("CreateThread"))
#define ExitThread _Static_assert(0, DD_ERR_MSG("ExitThread"))

#define GetSystemRegistryQuota _Static_assert(0, DD_ERR_MSG("GetSystemRegistryQuota"))
#define RegCloseKey _Static_assert(0, DD_ERR_MSG("RegCloseKey"))
#define RegConnectRegistry _Static_assert(0, DD_ERR_MSG("RegConnectRegistry"))
#define RegCopyTree _Static_assert(0, DD_ERR_MSG("RegCopyTree"))
#define RegCreateKeyEx _Static_assert(0, DD_ERR_MSG("RegCreateKeyEx"))
#define RegCreateKeyTransacted _Static_assert(0, DD_ERR_MSG("RegCreateKeyTransacted"))
#define RegDeleteKey _Static_assert(0, DD_ERR_MSG("RegDeleteKey"))
#define RegDeleteKeyEx _Static_assert(0, DD_ERR_MSG("RegDeleteKeyEx"))
#define RegDeleteKeyTransacted _Static_assert(0, DD_ERR_MSG("RegDeleteKeyTransacted"))
#define RegDeleteKeyValue _Static_assert(0, DD_ERR_MSG("RegDeleteKeyValue"))
#define RegDeleteTree _Static_assert(0, DD_ERR_MSG("RegDeleteTree"))
#define RegDeleteValue _Static_assert(0, DD_ERR_MSG("RegDeleteValue"))
#define RegDisablePredefinedCache _Static_assert(0, DD_ERR_MSG("RegDisablePredefinedCache"))
#define RegDisablePredefinedCacheEx _Static_assert(0, DD_ERR_MSG("RegDisablePredefinedCacheEx"))
#define RegDisableReflectionKey _Static_assert(0, DD_ERR_MSG("RegDisableReflectionKey"))
#define RegEnableReflectionKey _Static_assert(0, DD_ERR_MSG("RegEnableReflectionKey"))
#define RegEnumKeyEx _Static_assert(0, DD_ERR_MSG("RegEnumKeyEx"))
#define RegEnumValue _Static_assert(0, DD_ERR_MSG("RegEnumValue"))
#define RegFlushKey _Static_assert(0, DD_ERR_MSG("RegFlushKey"))
#define RegGetKeySecurity _Static_assert(0, DD_ERR_MSG("RegGetKeySecurity"))
#define RegGetValue _Static_assert(0, DD_ERR_MSG("RegGetValue"))
#define RegLoadKey _Static_assert(0, DD_ERR_MSG("RegLoadKey"))
#define RegLoadMUIString _Static_assert(0, DD_ERR_MSG("RegLoadMUIString"))
#define RegNotifyChangeKeyValue _Static_assert(0, DD_ERR_MSG("RegNotifyChangeKeyValue"))
#define RegOpenCurrentUser _Static_assert(0, DD_ERR_MSG("RegOpenCurrentUser"))
#define RegOpenKeyEx _Static_assert(0, DD_ERR_MSG("RegOpenKeyEx"))
#define RegOpenKeyTransacted _Static_assert(0, DD_ERR_MSG("RegOpenKeyTransacted"))
#define RegOpenUserClassesRoot _Static_assert(0, DD_ERR_MSG("RegOpenUserClassesRoot"))
#define RegOverridePredefKey _Static_assert(0, DD_ERR_MSG("RegOverridePredefKey"))
#define RegQueryInfoKey _Static_assert(0, DD_ERR_MSG("RegQueryInfoKey"))
#define RegQueryMultipleValues _Static_assert(0, DD_ERR_MSG("RegQueryMultipleValues"))
#define RegQueryReflectionKey _Static_assert(0, DD_ERR_MSG("RegQueryReflectionKey"))
#define RegQueryValueEx _Static_assert(0, DD_ERR_MSG("RegQueryValueEx"))
#define RegRenameKey _Static_assert(0, DD_ERR_MSG("RegRenameKey"))
#define RegReplaceKey _Static_assert(0, DD_ERR_MSG("RegReplaceKey"))
#define RegRestoreKey _Static_assert(0, DD_ERR_MSG("RegRestoreKey"))
#define RegSaveKey _Static_assert(0, DD_ERR_MSG("RegSaveKey"))
#define RegSaveKeyEx _Static_assert(0, DD_ERR_MSG("RegSaveKeyEx"))
#define RegSetKeyValue _Static_assert(0, DD_ERR_MSG("RegSetKeyValue"))
#define RegSetKeySecurity _Static_assert(0, DD_ERR_MSG("RegSetKeySecurity"))
#define RegSetValueEx _Static_assert(0, DD_ERR_MSG("RegSetValueEx"))
#define RegUnLoadKey _Static_assert(0, DD_ERR_MSG("RegUnLoadKey"))
#define ShGetFolderPathW _Static_assert(0, DD_ERR_MSG("ShGetFolderPathW"))

#define CreateNamedPipe _Static_assert(0, DD_ERR_MSG("CreateNamedPipe"))

#undef DD_ERR_MSG
