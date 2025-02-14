#pragma once

#include <dd/platform.h>

#define PYTHON_STABLE_DIR                                                                          \
  "datadog-apm-library-python/"                                                                    \
  "stable/"                                                                                        \
  "version"

const char *python_entry_point_k8s = PREFIX_K8S PYTHON_STABLE_DIR;
const char *python_entry_point_other = PREFIX_OTHER PYTHON_STABLE_DIR;
