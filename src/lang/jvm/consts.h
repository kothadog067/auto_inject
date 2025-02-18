#pragma once

#include <dd/platform.h>

#define JAVA_STABLE_DIR                                                                            \
  "datadog-apm-library-java/"                                                                      \
  "stable/"

const char *java_entry_point_old_path = PREFIX_OLD_PKG_PATH JAVA_STABLE_DIR "dd-java-agent.jar";
const char *java_entry_point_oci_path = PREFIX_OCI_PKG_PATH JAVA_STABLE_DIR "dd-java-agent.jar";
