
#include <dd/policies.h>
#include <dd/policies/policies.h>
#include <dd/process.h>
#include <dd/workload_selection.h>

#include <limits.h>

#define PYTHON_CMDLINE_CODE "-c"
#define PYTHON_CMDLINE_MODULE "-m"
#define PYTHON_CMDLINE_OPT_X "-X"
#define PYTHON_CMDLINE_OPT_W "-W"

struct {
  const char *entrypoint_file;
} python_params = {.entrypoint_file = NULL};

const char *python_get_entrypoint_file() {
  return python_params.entrypoint_file;
}

void reset_python_cmdline_params() {
  python_params.entrypoint_file = NULL;
}

void python_parse_cmdline(args_t *args) {
  reset_python_cmdline_params();

  // go over all arguments and try to parse the entrypoint file to the python interperter
  if (!args) {
    return;
  }

  /**
   * python --help
   * usage: python [option] ... [-c cmd | -m mod | file | -] [arg] ...
   *                                               ^^^^
   *                                      This is what we're after
   */

  // Skip the first argument (program name)
  bool skip_next = false;
  for (size_t i = 1; i < (size_t)args->argc; i++) {
    // If we need to skip this argument, continue
    if (skip_next) {
      skip_next = false;
      continue;
    }

    // -c, -m cannot be present before an entrypoint file (the file will be ignored)
    if (strncmp(args->argv[i], PYTHON_CMDLINE_CODE, sizeof(PYTHON_CMDLINE_CODE)) == 0 ||
        strncmp(args->argv[i], PYTHON_CMDLINE_MODULE, sizeof(PYTHON_CMDLINE_MODULE)) == 0) {
      break;
    }

    // Check for options that consume the next argument
    if (strncmp(args->argv[i], PYTHON_CMDLINE_OPT_X, sizeof(PYTHON_CMDLINE_OPT_X)) == 0 ||
        strncmp(args->argv[i], PYTHON_CMDLINE_OPT_W, sizeof(PYTHON_CMDLINE_OPT_W)) == 0) {
      skip_next = true;
      continue;
    }

    // Check if this is an option (starts with -)
    if (args->argv[i][0] == '-') {
      // Skip this option, but don't skip the next argument
      continue;
    }

    // Found the file argument, argv is statically allocated within it's translation unit.
    python_params.entrypoint_file = args->argv[i];
  }
}

int python_populate_evaluators() {
  args_t *args = process_get_args();
  python_parse_cmdline(args);
  wls_set_language_entrypoint_file(python_params.entrypoint_file);
  return 0;
}
