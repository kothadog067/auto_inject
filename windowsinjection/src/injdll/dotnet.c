#include "dotnet.h"
#include "peb.undocumented.h"

#include <Windows.h>
#include <winternl.h>

// for .NET Core, look for a well known global variable
const char bundleHeaderPlaceholder[] = {
    // 8 bytes represent the bundle header-offset
    // Zero for non-bundle apphosts (default).

    // we ignore this because for selfcontained this might be not zero
    // 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
    // 32 bytes represent the bundle signature: SHA-256 for ".net core bundle"
    0x8b, 0x12, 0x02, 0xb9, 0x6a, 0x61, 0x20, 0x38, 0x72, 0x7b, 0x93, 0x02, 0x14, 0xd7, 0xa0, 0x32,
    0x13, 0xf5, 0xb9, 0xe6, 0xef, 0xae, 0x33, 0x18, 0xee, 0x3b, 0x2d, 0xce, 0x24, 0xb3, 0x6a, 0xae
};

char testVarPlaceholder[] = {
    // as the header does not match on the dotnet executable itself we use the following
    // matcher
    // https://github.com/dotnet/runtime/blob/37b1764e19aceaa545d8433c490b850538b8905a/src/native/corehost/hostmisc/utils.cpp#L503
    // skipping the first byte as it's value can change
    0x33, 0x38, 0x63, 0x63, 0x38, 0x32, 0x37, 0x2d, 0x65, 0x33, 0x34, 0x66, 0x2d, 0x34, 0x34, 0x35,
    0x33, 0x2d, 0x39, 0x64, 0x66, 0x34, 0x2d, 0x31, 0x65, 0x37, 0x39, 0x36, 0x65, 0x39, 0x66, 0x31,
};

const char RDATA_SECTION_NAME[] = ".rdata";

AppType CheckIfDotnet(PVOID imageBaseAddress, UNICODE_STRING *pImageFilename);
BOOLEAN StringsEqual(const char *str1, size_t str1Cap, const char *str2, size_t str2Cap);
BOOLEAN SearchMemory(const BYTE *data, size_t dataSize, const char *sequence, size_t sequenceSize);

/// Determines the app type of the current process: what type of .NET application is it if any.
AppType ProcessAppType() {
  PEB_UNDOC *pPEB = (PEB_UNDOC *)NtCurrentTeb()->ProcessEnvironmentBlock;

  PVOID imageBaseAddress = pPEB->ImageBaseAddress;
  UNICODE_STRING *pImageFileName = &pPEB->ProcessParameters->ImagePathName;

  return CheckIfDotnet(imageBaseAddress, pImageFileName);
}

AppType CheckIfDotnet(PVOID imageBaseAddress, UNICODE_STRING *pImageFilename) {
  if (pImageFilename->Buffer == NULL) {
    return AppTypeNative;
  }
  if (pImageFilename->Length == 0) {
    return AppTypeNative;
  }
  if (pImageFilename->MaximumLength == 0) {
    return AppTypeNative;
  }
  if (pImageFilename->Length < sizeof(L"dotnet.exe")) {
    return AppTypeNative;
  }

  // look for .NET Framework case where the COM section should be defined
  IMAGE_DOS_HEADER *pDosHeader = (IMAGE_DOS_HEADER *)imageBaseAddress;
  if (pDosHeader->e_magic != IMAGE_DOS_SIGNATURE) {
    return AppTypeNative;
  }

  IMAGE_NT_HEADERS *pNtHeaders =
      (IMAGE_NT_HEADERS *)((BYTE *)imageBaseAddress + pDosHeader->e_lfanew);
  if (pNtHeaders->Signature != IMAGE_NT_SIGNATURE) {
    return AppTypeNative;
  }

  IMAGE_OPTIONAL_HEADER *pOptionalHeader = &pNtHeaders->OptionalHeader;
  if (pOptionalHeader->Magic != IMAGE_NT_OPTIONAL_HDR_MAGIC) {
    return AppTypeNative;
  }

  if (pOptionalHeader->NumberOfRvaAndSizes > IMAGE_DIRECTORY_ENTRY_COM_DESCRIPTOR) {
    IMAGE_DATA_DIRECTORY *pClrDescriptor =
        &pOptionalHeader->DataDirectory[IMAGE_DIRECTORY_ENTRY_COM_DESCRIPTOR];
    if (pClrDescriptor->VirtualAddress != 0 && pClrDescriptor->Size != 0) {
      return AppTypeFramework;
    }
  }

  // detect dotnet.exe launcher for .NET Core
  int sizeofPattern = sizeof(L"dotnet.exe");
  BYTE *pDotnetStart =
      (BYTE *)pImageFilename->Buffer + pImageFilename->MaximumLength - sizeofPattern - 2;
  if (SearchMemory(pDotnetStart, pImageFilename->Length, (char *)L"dotnet.exe", sizeofPattern)) {
    return AppTypeCore;
  }

  // access the address of the .rdata section based on pOptionalHeader
  IMAGE_SECTION_HEADER *pSectionHeader = IMAGE_FIRST_SECTION(pNtHeaders);
  for (int i = 0; i < pNtHeaders->FileHeader.NumberOfSections; i++) {
    if (StringsEqual(
            (char *)pSectionHeader->Name, sizeof(pSectionHeader->Name), RDATA_SECTION_NAME,
            sizeof(RDATA_SECTION_NAME)
        )) {
      BYTE *pRdata = (BYTE *)imageBaseAddress + pSectionHeader->VirtualAddress;
      if (SearchMemory(
              pRdata, pSectionHeader->SizeOfRawData, bundleHeaderPlaceholder,
              sizeof(bundleHeaderPlaceholder)
          ) ||
          SearchMemory(
              pRdata, pSectionHeader->SizeOfRawData, testVarPlaceholder, sizeof(testVarPlaceholder)
          )) {
        return AppTypeCore;
      }
    }
    pSectionHeader++;
  }

  return AppTypeNative;
}

/// Returns true if the two strings are equal.
///
/// str1Cap and str2Cap are the capacities of the respective strings to avoid a read access
/// violation for strings that are not null-terminated.
BOOLEAN StringsEqual(const char *str1, size_t str1Cap, const char *str2, size_t str2Cap) {
  size_t shortestStringLength = min(str1Cap, str2Cap);
  SIZE_T matchingCharacters = RtlCompareMemory(str1, str2, shortestStringLength);

  if (matchingCharacters > 0 && matchingCharacters < shortestStringLength) {
    // If the first byte mismatch is after a null-terminator it means both strings are equal.
    return str1[matchingCharacters - 1] == '\0';
  }

  // If all the characters match up to the shortest capacity, we need to make sure the other string
  // terminates at that point, otherwise they're not equal.
  return matchingCharacters == shortestStringLength &&
         ((str1Cap == str2Cap) ||
          (shortestStringLength < str1Cap && str1[shortestStringLength] == '\0') ||
          (shortestStringLength < str2Cap && str2[shortestStringLength] == '\0'));
}

/// Returns whether the given byte sequence exists in the memory pointed to by the data parameter.
BOOLEAN SearchMemory(const BYTE *data, size_t dataSize, const char *sequence, size_t sequenceSize) {
  const BYTE *last = data + dataSize - sequenceSize;

  while (data <= last) {
    SIZE_T matchingBytes = RtlCompareMemory(data, sequence, sequenceSize);
    if (matchingBytes == sequenceSize) {
      return TRUE;
    }

    data += max(1, matchingBytes);
  }

  return FALSE;
}
