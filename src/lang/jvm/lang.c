#include "cmdline.h"
#include "jvm.h"

// This should be available in all OpenJDK/OracleJDK derived jvms
EXTERN_WEAK int JLI_Launch();

int jvm_match() {
  return JLI_Launch ? 1 : 0;
}

int jvm_get_version(UNUSED semver_t *jvm_version_out) {
  return jvm_match();
}

int jvm_get_version_string(UNUSED char *out, UNUSED size_t out_max_len) {
  return jvm_match();
}

language_operations const jvm_operations = {
    .codename = "jvm",
    .get_version_semver = jvm_get_version,
    .get_version_string = jvm_get_version_string,
    .is_match = jvm_match,
    .inject = envs_injector_inject_using_go,
    .update_workload_selection = jvm_populate_evaluators
};
