#include <dd/inject.h>
#include <dd/log.h>
#include <dd/runtime.h>
#include <string.h>
#include <uuid/uuid.h>

#include "lang/dotnet/dotnet.h"
#include "lang/jvm/jvm.h"
#include "lang/nodejs/nodejs.h"
#include "lang/php/php.h"
#include "lang/python/python.h"
#include "lang/ruby/ruby.h"

#define UUID_SIZE 37
#define MAX_LANGUAGE_NAME_SIZE 25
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

typedef struct {
  char runtime_id[UUID_SIZE];
  char language_name[MAX_LANGUAGE_NAME_SIZE];
  char language_version[sizeof(VERSION_STRING_PATTERN)];
} runtime;

runtime rt = {0};

static void set_language_name(const char *name) {
  if (name && strlen(name) < MAX_LANGUAGE_NAME_SIZE) {
    strncpy(rt.language_name, name, MAX_LANGUAGE_NAME_SIZE - 1);
    rt.language_name[MAX_LANGUAGE_NAME_SIZE - 1] = '\0';
  } else {
    rt.language_name[0] = '\0';
  }
}

void runtime_init() {
  // Generate a random UUID for the runtime ID
  uuid_t bin_uuid;
  uuid_generate_random(bin_uuid);
  uuid_unparse_lower(bin_uuid, rt.runtime_id);

  // Initialize the language name and version
  for (size_t ix = 0; ix < ARRAY_LENGTH(languages); ix++) {
    if (!languages[ix]->is_match()) {
      continue;
    }

    DD_LOG_DEBUG("Detected languge: %s", languages[ix]->codename);
    set_language_name(languages[ix]->codename);
    if (languages[ix]->get_version_string(
            (char *)&rt.language_version, sizeof(rt.language_version)
        )) {
      DD_LOG_DEBUG("%s version: %s", rt.language_name, rt.language_version);
      break;
    }
  }
}

const char *runtime_id() {
  return rt.runtime_id;
}

const char *runtime_language_name() {
  return rt.language_name;
}

const char *runtime_language_version() {
  return rt.language_version;
}