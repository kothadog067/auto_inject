#define _GNU_SOURCE
#include <dlfcn.h>
#include <elf.h>
#include <inttypes.h>
#include <link.h>
#include <string.h>

#include <dd/log.h>

#include "dd_dlsym.h"

static const int mode = (int)(RTLD_NOW | RTLD_GLOBAL);

Dl_info libc_info = {0};
extern __attribute__((weak)) void *dlsym(void *handle, const char *symbol);
extern __attribute__((weak)) void *__libc_dlsym(void *map, const char *name);
extern __attribute__((weak)) int
_dl_addr(const void *address, Dl_info *info, struct link_map **mapp, const ElfW(Sym) * *symbolp);
extern __attribute__((weak)) void *__libc_dlopen_mode(const char *__name, int __mode);
extern __attribute__((weak)) int
dl_iterate_phdr(int (*cb)(struct dl_phdr_info *, size_t, void *), void *data);

static const char *dd_dlsym_method_names[] = {
    "none",
    "dlsym",
    "libc_dlsym",
    "dl_iterate_phdr",
};

// Use dlsym directly if available
static bool try_dlsym(void **result, const char *name) {
  if (!dlsym) {
    DD_LOG_WARNING("dlsym is not available");
    return false;
  }

  *result = dlsym(RTLD_NEXT, name);
  return true;
}

// This fallback is based on a trick from Ryan O'neill's book Learning Linux Binary Analysis
// (p179)
// we're trying to get the name of the libc library (glibc, musl, etc.)
// dladdr will determines whether the address specified (in __libc_dlsym) is located in one of the
// shared objects loaded by the calling application.  If it is, then dladdr() returns information
// about the shared object and symbol that overlaps addr.
static bool try_libc_dlsym(void **result, const char *name) {
  if (!__libc_dlsym) {
    // if we can't find __libc_dlsym we should bail
    DD_LOG_WARNING("__libc_dlsym is not available");
    return false;
  }

  DD_LOG_DEBUG("found __libc_dlsym @ 0x%" PRIxPTR, (uintptr_t)__libc_dlsym);

  if (!_dl_addr) {
    // if we can't find _dl_addr we should bail
    DD_LOG_WARNING("_dl_addr is not available");
    return false;
  }

  DD_LOG_DEBUG("found _dl_addr @ 0x%" PRIxPTR, (uintptr_t)_dl_addr);

  if (!__libc_dlopen_mode) {
    // if we can't find __libc_dlopen_mode we should bail
    DD_LOG_WARNING("__libc_dlopen_mode is not available");
    return false;
  }
  DD_LOG_DEBUG("found __libc_dlopen_mode @ %p", (void *)(uintptr_t)__libc_dlopen_mode);

  struct link_map *map;

#pragma GCC diagnostic push
#pragma GCC diagnostic ignored "-Wpedantic"
  if (_dl_addr((void *)__libc_dlsym, &libc_info, &map, NULL) && libc_info.dli_fname) {
#pragma GCC diagnostic pop
    DD_LOG_DEBUG("found libc filename: %s", libc_info.dli_fname);
    map = (struct link_map *)__libc_dlopen_mode(libc_info.dli_fname, mode);
    *result = (void *)__libc_dlsym(map, name);
    DD_LOG_DEBUG("found '%s' @ 0x%" PRIxPTR, name, (uintptr_t)*result);
  }

  return true;
}

// Resolve a virtual address based on the ELF program headers and base address
static void *resolve_dynamic_ptr(uintptr_t base, uintptr_t vaddr, const struct dl_phdr_info *info) {
  // If the base address is zero (e.g., main executable or prelinked library),
  // assume vaddr is absolute unless specified otherwise by the program headers
  if (base == 0) {
    return (void *)vaddr;
  }

  // Check if the vaddr falls within any loadable segment to determine if it's relative
  for (int i = 0; i < info->dlpi_phnum; i++) {
    const ElfW(Phdr) *phdr = &info->dlpi_phdr[i];
    if (phdr->p_type == PT_LOAD) {
      if (vaddr >= phdr->p_vaddr && vaddr < phdr->p_vaddr + phdr->p_memsz) {
        // vaddr is relative to the base; adjust it
        return (void *)(base + vaddr);
      }
    }
  }

  // If vaddr doesn't fall within any loadable segment, assume it's absolute
  return (void *)vaddr;
}

int cb(struct dl_phdr_info *info, size_t sz, void *data) {
  (void)sz;

  void **args = (void **)data;
  const char *symbol_name = args[0];
  void **result = args[1];

  // Filter for libraries containing "libc.so" or "/ld-musl"
  if (!info->dlpi_name ||
      (!strstr(info->dlpi_name, "libc.so") && !strstr(info->dlpi_name, "/ld-musl"))) {
    return 0;
  }

  ElfW(Dyn) *dyn = NULL;
  for (int i = 0; i < info->dlpi_phnum; i++) {
    if (info->dlpi_phdr[i].p_type == PT_DYNAMIC) {
      dyn = (ElfW(Dyn) *)resolve_dynamic_ptr(info->dlpi_addr, info->dlpi_phdr[i].p_vaddr, info);
      break;
    }
  }

  if (!dyn) {
    DD_LOG_WARNING("No PT_DYNAMIC segment found in %s", info->dlpi_name);
    return 0;
  }

  ElfW(Sym) *symtab = NULL;
  char *strtab = NULL;
  size_t syment = sizeof(ElfW(Sym));

  // Parse the dynamic section
  for (ElfW(Dyn) *d = dyn; d->d_tag != DT_NULL; ++d) {
    switch (d->d_tag) {
      case DT_SYMTAB:
        symtab = (ElfW(Sym) *)resolve_dynamic_ptr(info->dlpi_addr, d->d_un.d_ptr, info);
        break;
      case DT_STRTAB:
        strtab = (char *)resolve_dynamic_ptr(info->dlpi_addr, d->d_un.d_ptr, info);
        break;
      case DT_SYMENT:
        syment = d->d_un.d_val;
        break;
    }
  }

  if (!symtab || !strtab || syment == 0) {
    DD_LOG_WARNING("Missing SYMTAB, STRTAB, or SYMENT in %s", info->dlpi_name);
    return 0;
  }

  // Estimate the number of symbols (stop at strtab or next segment)
  size_t num_syms = 0;
  for (int i = 0; i < info->dlpi_phnum; i++) {
    if (info->dlpi_phdr[i].p_type == PT_LOAD) {
      uintptr_t segment_start = info->dlpi_addr + info->dlpi_phdr[i].p_vaddr;
      if ((uintptr_t)symtab >= segment_start && (uintptr_t)strtab > (uintptr_t)symtab &&
          (uintptr_t)strtab < segment_start + info->dlpi_phdr[i].p_memsz) {
        num_syms = ((uintptr_t)strtab - (uintptr_t)symtab) / syment;
        break;
      }
    }
  }

  if (num_syms == 0) {
    DD_LOG_WARNING("Could not determine symbol table size in %s", info->dlpi_name);
    return 0;
  }

  // Search for the symbol
  for (size_t i = 0; i < num_syms; ++i) {
    ElfW(Sym) *sym = (ElfW(Sym) *)((uintptr_t)symtab + i * syment);
    const char *name = strtab + sym->st_name;

    if (strcmp(name, symbol_name) == 0 && sym->st_shndx != SHN_UNDEF) {
      void *addr = resolve_dynamic_ptr(info->dlpi_addr, sym->st_value, info);
      *result = addr;
      DD_LOG_DEBUG("Found symbol %s at %p in %s", symbol_name, addr, info->dlpi_name);
      return 1;
    }
  }

  DD_LOG_DEBUG("Symbol %s not found in %s", symbol_name, info->dlpi_name);
  return 0;
}

static bool try_dl_iterate_phdr(void **result, const char *name) {
  if (!dl_iterate_phdr) {
    DD_LOG_WARNING("dl_iterate_phdr is not available");
    return false;
  }

  void *tmp = NULL;
  void *args[2] = {(void *)name, (void *)&tmp};

  dl_iterate_phdr(cb, args);

  if (tmp) {
    *result = tmp;
  }

  return true;
}

/**
 * @brief This function tries to find a symbol even when dlsym is not available
 *
 * @param name the symbol name to search for
 * @param method used to return the method used to find the symbol
 * @return NULL if not found, pointer to the symbol otherwise
 */
void *dd_dlsym(const char *name, dd_dlsym_method_t *method) {
  void *result = NULL;
  if (method) {
    *method = DD_DLSYM_NONE;
  }

  if (try_dlsym(&result, name)) {
    if (method) {
      *method = DD_DLSYM_DLSYM;
    }
    return result;
  }

  if (try_libc_dlsym(&result, name)) {
    if (method) {
      *method = DD_DLSYM_LIBC_DLSYM;
    }
    return result;
  }

  if (try_dl_iterate_phdr(&result, name)) {
    if (method) {
      *method = DD_DLSYM_DL_ITERATE_PHDR;
    }
    return result;
  }

  return result;
}

const char *dd_dlsym_method_name(dd_dlsym_method_t method) {
  return dd_dlsym_method_names[method];
}
