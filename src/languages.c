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
bool language_detect_complete = false;

const language_operations *language_detect() {
  if (language_detect_complete) {
    return detected_language;
  }

  language_detect_complete = true;

  for (size_t ix = 0; ix < ARRAY_LENGTH(languages); ix++) {
    if (!languages[ix]->is_match()) {
      continue;
    }

    detected_language = languages[ix];
    return detected_language;
  }

  return NULL;
}
