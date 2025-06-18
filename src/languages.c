#include <stdbool.h>
#include <stddef.h>

#include <dd/inject.h>
#include <dd/languages.h>
#include <dd/log.h>

#include "lang/dotnet/dotnet.h"
#include "lang/jvm/jvm.h"
#include "lang/nodejs/nodejs.h"
#include "lang/php/php.h"
#include "lang/python/python.h"
#include "lang/ruby/ruby.h"

#define VERSION_STRING_PATTERN "MMM.bbb.ppp"

// clang-format off
const language_operations *languages[] = {
    &python_operations,
    &nodejs_operations,
    &jvm_operations,
    &php_operations,
    &ruby_operations,
    &dotnet_operations // as dotnet is the slowest, let's keep it last :)
};
// clang-format on

const language_operations *detected_language = NULL;
char version[sizeof(VERSION_STRING_PATTERN)] = {0};

static void set_language_detected() {
  for (size_t ix = 0; ix < ARRAY_LENGTH(languages); ix++) {
    if (!languages[ix]->is_match()) {
      continue;
    }

    detected_language = languages[ix];
    detected_language->get_version_string(version, sizeof(version));
    break;
  }
}

void init_language() {
  set_language_detected();
}

const language_operations *language_detected() {
  return detected_language;
}

const char *language_name() {
  if (!detected_language) {
    return "";
  }

  return detected_language->codename;
}

const char *language_version() {
  if (!detected_language || version[0] == '\0') {
    return "";
  }

  return version;
}
