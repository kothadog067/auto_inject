#define _GNU_SOURCE
#include <ctype.h>
#include <limits.h>
#include <stddef.h>
#include <stdlib.h>
#include <string.h>

#include <dd/arena.h>
#include <dd/arena_str.h>
#include <dd/crashtracker.h>
#include <dd/inject.h>
#include <dd/languages.h>
#include <dd/log.h>
#include <dd/strings.h>
#include <dd/version.h>
#include <dd/workload_selection.h>

#include "languages.h"

#define SDK_VERSION_MAX_LEN 127

const language_operations *detected_language = NULL;
const version_tuple_t *version;
char sdk_version[SDK_VERSION_MAX_LEN + 1] = {0};
const size_t sdk_version_len = sizeof(sdk_version);

void null_terminate_sdk_version(void) {
  sdk_version[sizeof(sdk_version) - 1] = '\0';
}

void set_language(const language_operations *language) {
  if (!language) {
    detected_language = NULL;
    version = NULL;
    sdk_version[0] = '\0';
    return;
  }

  detected_language = language;
  version = language->get_version();
  if (language->update_workload_selection) {
    language->update_workload_selection();
  }
  wls_set_process_runtime(language->codename);
  wls_set_process_runtime_version(version->string);

  if (language->get_requirements_path && language->get_requirements_path()) {
    wls_set_requirement_policy(language->get_requirements_path());
  } else {
    DD_LOG_DEBUG("No requirements.bin found for language: %s", language->codename);
  }
}

static void detect_language(void) {
  for (size_t ix = 0; ix < languages_count; ix++) {
    if (!languages[ix]->is_match()) {
      continue;
    }

    set_language(languages[ix]);
    break;
  }
}

void language_init(void) {
  DD_STAGE(LANGUAGE_INIT);

  detect_language();

  DD_LOG_DEBUG("detected language: '%s'", language_name());
  DD_LOG_DEBUG("detected language version: '%s'", language_version());
}

const language_operations *language_detected(void) {
  return detected_language;
}

const char *language_name(void) {
  if (!detected_language) {
    return "";
  }

  return detected_language->codename;
}

const char *language_version(void) {
  return version ? version->string : "";
}

const semver_t *language_version_semver(void) {
  return version ? &(version->semver) : NULL;
}

const char *language_sdk_version(void) {
  return sdk_version;
}

static int is_safe_version_char(char c) {
  return isalnum((unsigned char)c) || c == '.' || c == '+' || c == '-' || c == '_' || c == '/' ||
         c == '~';
}

void sanitize_sdk_version(char *raw_version, size_t max_len) {
  size_t i, j = 0;
  for (i = 0; raw_version[i] != '\0' && j < max_len; i++) {
    raw_version[i] = is_safe_version_char(raw_version[i]) ? raw_version[i] : ' ';
  }
}

void set_sdk_version(char *raw_version) {
  strncpy_safer(sdk_version, raw_version, sdk_version_len - 1);
  sanitize_sdk_version(sdk_version, sdk_version_len - 1);
  sdk_version[sdk_version_len - 1] = '\0';
}
