#pragma once

#include <dd/platform.h>

#define JAVA_STABLE_DIR                                                                            \
  "datadog-apm-library-java/"                                                                      \
  "stable/"

const char *java_entry_point_k8s = PREFIX_K8S JAVA_STABLE_DIR "dd-java-agent.jar";
const char *java_entry_point_other = PREFIX_OTHER JAVA_STABLE_DIR "dd-java-agent.jar";
