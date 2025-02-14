#include "consts.h"
#include "jvm.h"

// This should be available in all OpenJDK/OracleJDK derived jvms
EXTERN_WEAK int JLI_Launch(void);

int jvm_match(void) {
  return JLI_Launch ? 1 : 0;
}

int jvm_get_version(UNUSED semver_t *jvm_version_out) {
  return jvm_match();
}

int jvm_get_version_string(UNUSED char *out, UNUSED size_t out_max_len) {
  return jvm_match();
}

int java_entry_point_path_exists(void) {
  if (is_k8s()) {
    return verify_file_exist(java_entry_point_k8s);
  } else {
    return verify_file_exist(java_entry_point_other);
  }
}

language_operations const jvm_operations = {
    .codename = "jvm",
    .entry_point_path_exists = java_entry_point_path_exists,
    .get_version_semver = jvm_get_version,
    .get_version_string = jvm_get_version_string,
    .is_match = jvm_match
};
