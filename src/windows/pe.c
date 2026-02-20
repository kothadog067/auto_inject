#include "pe.h"

#include <dd/log.h>

// Structure:
// 1. DOS_HEADER
// 2. NT_HEADER
// Resources:
// <https://learn.microsoft.com/en-us/archive/msdn-magazine/2002/february/inside-windows-win32-portable-executable-file-format-in-detail>
bool pe_current_process(PE *pe) {
  if (pe == NULL) {
    return false;
  }

  HMODULE module = GetModuleHandle(NULL);
  if (module == NULL) {
    return false;
  }

  PIMAGE_DOS_HEADER dos_header = (PIMAGE_DOS_HEADER)module;
  if (dos_header == NULL || dos_header->e_magic != IMAGE_DOS_SIGNATURE) {
    return false;
  }

  PIMAGE_NT_HEADERS nt_header = (PIMAGE_NT_HEADERS)((BYTE *)module + dos_header->e_lfanew);
  if (nt_header->Signature != IMAGE_NT_SIGNATURE) {
    return false;
  }

  pe->module = module;
  pe->dos_header = dos_header;
  pe->nt_headers = nt_header;
  return true;
}

PIMAGE_SECTION_HEADER pe_find_section(PE pe, const char *section_name) {
  BYTE *sections_offset = (BYTE *)IMAGE_FIRST_SECTION(pe.nt_headers);

  PIMAGE_SECTION_HEADER section;
  for (size_t i = 0; i < pe.nt_headers->FileHeader.NumberOfSections; ++i) {
    section = (PIMAGE_SECTION_HEADER)sections_offset;
    if (section == NULL) {
      return NULL;
    }

    if (_stricmp(section_name, (char *)section->Name) == 0) {
      return section;
    }

    sections_offset += sizeof(IMAGE_SECTION_HEADER);
  }

  return NULL;
}
