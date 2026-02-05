#include <dd/log.h>
#include <dd/policies.h>
#include <dd/policies/evaluation_result.h>
#include <dd/policies/evaluator_types.h>
#include <dd/process.h>
#include <dd/workload_selection.h>
#include <string.h>

#include "../workload_selection_debug_eval.h"
#include "cmdline_options.h"

#include <stdint.h>  // SIZE_MAX

#define ARRAY_COUNT(arr) sizeof(arr) / sizeof(arr[0])
#define JVM_MAX_ARGSTORE 1024

#define JVM_SHORT_CIRCUIT_DEFAULT NULL

struct {
  const char *entrypoint_jar;
  const char *entrypoint_class;
  const char *entrypoint_source;
  const char *entrypoint_module;
  const char *doptions[JVM_MAX_ARGSTORE];
  size_t doptions_ix;
  const char *xmn;
  const char *short_circuit;
} jvm_params = {.short_circuit = JVM_SHORT_CIRCUIT_DEFAULT, .doptions_ix = 0};

#define JVM_CMDLINE_JAR "-jar"
#define JVM_CMDLINE_MODULE_L "--module"
#define JVM_CMDLINE_MODULE "-m"
#define JVM_CMDLINE_SOURCE_L "--source"

const char *jvm_get_entrypoint_jar(void) {
  return jvm_params.entrypoint_jar;
}

const char *jvm_get_entrypoint_class(void) {
  return jvm_params.entrypoint_class;
}

const char *jvm_get_entrypoint_source(void) {
  return jvm_params.entrypoint_source;
}

const char *jvm_get_entrypoint_module(void) {
  return jvm_params.entrypoint_module;
}

size_t get_array_ix(const OptionWithLength arr[], size_t count, const char *arg) {
  for (size_t ix = 0; ix < count; ix++) {
    if (strncmp(arr[ix].option, arg, arr[ix].length) == 0) {
      return ix;
    }
  }

  return SIZE_MAX;
}

bool array_contains(const OptionWithLength arr[], size_t count, const char *arg) {
  return get_array_ix(arr, count, arg) != SIZE_MAX;
}

bool short_circuit(const char *arg) {
  return array_contains(
      JVM_SHORT_CIRCUIT_BREAKER_OPTIONS, ARRAY_COUNT(JVM_SHORT_CIRCUIT_BREAKER_OPTIONS), arg
  );
}

bool skip_arg(const char *arg) {
  // exact match options with no value
  return (
      array_contains(JVM_BOOLEAN_OPTIONS_LEN, ARRAY_COUNT(JVM_BOOLEAN_OPTIONS_LEN), arg) ||
      array_contains(JVM_PREFIX_OPTIONS_LEN, ARRAY_COUNT(JVM_PREFIX_OPTIONS_LEN), arg)
  );
}

bool skip_two_args(const char *arg) {
  // exact match options with values
  return (
      array_contains(JVM_OPTIONS_WITH_VALUES_LEN, ARRAY_COUNT(JVM_OPTIONS_WITH_VALUES_LEN), arg) ||
      array_contains(
          JVM_SPECIAL_FORMAT_OPTIONS_LEN, ARRAY_COUNT(JVM_SPECIAL_FORMAT_OPTIONS_LEN), arg
      )
  );
}

void store_doptions(const char *arg) {
  if (jvm_params.doptions_ix >= JVM_MAX_ARGSTORE) {
    DD_LOG_WARNING("reached maximum amount of -D options to store, will drop this one: '%s'", arg);
    return;
  }

  jvm_params.doptions[jvm_params.doptions_ix++] = arg;
}

bool store_arg(const char *arg) {
  size_t ix = get_array_ix(JVM_OPTIONS_TO_STORE, ARRAY_COUNT(JVM_OPTIONS_TO_STORE), arg);

  // not found
  if (ix == SIZE_MAX) {
    return false;
  }

  switch (JVM_OPTIONS_TO_STORE[ix].id) {
    case JVM_CMDLINE_DOPTION:
      store_doptions(arg);
      return true;

    case JVM_CMDLINE_XMN:
      jvm_params.xmn = arg;
      return true;

    case JVM_CMDLINE_NOT_STORED:
      // nothing to do :)
      break;
  }

  return false;
}

void reset_jvm_cmdline_params(void) {
  jvm_params.entrypoint_jar = NULL;
  jvm_params.entrypoint_class = NULL;
  jvm_params.entrypoint_module = NULL;
  jvm_params.entrypoint_source = NULL;
}

void jvm_parse_cmdline(const args_t *args) {
  reset_jvm_cmdline_params();
  if (!args) {
    DD_LOG_DEBUG("failed to parse java command line");
    return;
  }

  for (size_t i = 1; i < (size_t)args->argc; i++) {
    // Parse options

    // java [options] mainclass/-jar <jarfile>/-m <module/--module <module>/<sourcefile> [args...]
    //      ^^^^^^^^^ -> Some of these we want to store.
    if (store_arg(args->argv[i])) {
      continue;
    }

    if (short_circuit(args->argv[i])) {
      // for now we don't act on it, we can log, maybe in the future we will bail?
      DD_LOG_DEBUG("JVM cmdline arg tripped circuit breaker; '%s'", args->argv[i]);
      continue;
    }

    // java [options] mainclass/-jar <jarfile>/-m <module/--module <module>/<sourcefile> [args...]
    //      ^^^^^^^^^ -> Others we want to skip!
    if (skip_arg(args->argv[i])) {
      continue;
    }

    if (skip_two_args(args->argv[i])) {
      if (i + 1 < (size_t)args->argc) {
        i += 1;
      }
      continue;
    }

    // Parse entrypoints
    // java [options] mainclass/-jar <jarfile>/-m <module/--module <module>/<sourcefile> [args...]
    //                ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^ -> These we
    //                want to store!
    if (strncmp(args->argv[i], JVM_CMDLINE_JAR, sizeof(JVM_CMDLINE_JAR)) == 0 &&
        i + 1 < (size_t)args->argc) {
      jvm_params.entrypoint_jar = args->argv[i + 1];
      break;
    }

    if (strncmp(args->argv[i], JVM_CMDLINE_SOURCE_L, sizeof(JVM_CMDLINE_SOURCE_L)) == 0 &&
        i + 1 < (size_t)args->argc) {
      jvm_params.entrypoint_source = args->argv[i + 1];
      break;
    }

    // module is <module>[/<mainclass>]
    if ((strncmp(args->argv[i], JVM_CMDLINE_MODULE, sizeof(JVM_CMDLINE_MODULE)) == 0 ||
         strncmp(args->argv[i], JVM_CMDLINE_MODULE_L, sizeof(JVM_CMDLINE_MODULE_L)) == 0) &&
        i + 1 < (size_t)args->argc) {
      jvm_params.entrypoint_module = args->argv[i + 1];
      break;
    }

    if (args->argv[i][0] == '-') {
      DD_LOG_DEBUG("Unknown JVM option '%s'", args->argv[i]);
      continue;
    }

    jvm_params.entrypoint_class = args->argv[i];
    break;
  }
}

plcs_evaluation_result jvm_doptions_evaluator(
    const char *policy,
    const plcs_string_comparator cmp,
    const char *ctx,
    const char *description,
    plcs_string_evaluators eval_id
) {
  UNUSED(ctx);
  UNUSED(description);
  UNUSED(eval_id);

  for (size_t i = 0; i < jvm_params.doptions_ix; i++) {
    plcs_evaluation_result res =
        debug_string_evaluator(policy, cmp, jvm_params.doptions[i], description, eval_id);
    if (res == PLCS_EVAL_RESULT_TRUE) {
      return res;
    }
  }

  return PLCS_EVAL_RESULT_FALSE;  // if we reach here, no match was found
}

int jvm_populate_evaluators(void) {
  const args_t *args = process_get_args();
  jvm_parse_cmdline(args);
  wls_set_runtime_doptions("");

  wls_set_language_entrypoint_jar(jvm_params.entrypoint_jar);
  wls_set_language_entrypoint_module(jvm_params.entrypoint_module);
  wls_set_language_entrypoint_source(jvm_params.entrypoint_source);
  wls_set_language_entrypoint_class(jvm_params.entrypoint_class);
  return 0;
}
