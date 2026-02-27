#pragma once

#include <dd/platform_types.h>
#include <dd/policies/value_sets.h>
#include <string.h>

// --- OS: platform_os_type <-> plcs_operating_system ---

static inline plcs_operating_system platform_os_to_plcs(platform_os_type os) {
  switch (os) {
    case PLATFORM_LINUX: return PLCS_OS_LINUX;
    default: return PLCS_OS_UNKNOWN;
  }
}

static inline platform_os_type plcs_os_to_platform(plcs_operating_system os) {
  switch (os) {
    case PLCS_OS_LINUX: return PLATFORM_LINUX;
    default: return PLATFORM_UNKNOWN;
  }
}

// --- Architecture: platform_architecture_type -> canonical policy string ---
// (No C enum in dd-policy-engine for architecture; uses string matching)

static inline const char *platform_arch_to_plcs_str(platform_architecture_type arch) {
  switch (arch) {
    case ARCH_X86_64: return "x86_64";
    case ARCH_AARCH64: return "aarch64";
    default: return "unknown";
  }
}

// --- RuntimeLanguage: codename string -> plcs_runtime_language ---

static inline plcs_runtime_language codename_to_plcs_runtime_language(const char *codename) {
  if (!codename) return PLCS_RUNTIME_LANG_UNKNOWN;
  if (strcmp(codename, "jvm") == 0) return PLCS_RUNTIME_LANG_JVM;
  if (strcmp(codename, "python") == 0) return PLCS_RUNTIME_LANG_PYTHON;
  if (strcmp(codename, "ruby") == 0) return PLCS_RUNTIME_LANG_RUBY;
  if (strcmp(codename, "dotnet") == 0) return PLCS_RUNTIME_LANG_DOTNET;
  if (strcmp(codename, "nodejs") == 0) return PLCS_RUNTIME_LANG_NODEJS;
  if (strcmp(codename, "php") == 0) return PLCS_RUNTIME_LANG_PHP;
  return PLCS_RUNTIME_LANG_UNKNOWN;
}
