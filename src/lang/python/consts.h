#pragma once

#include <dd/platform.h>

#define PYTHON_STABLE_DIR                                                                          \
  "datadog-apm-library-python/"                                                                    \
  "stable/"                                                                                        \
  "version"

const char *python_entry_point_old_path = PREFIX_OLD_PKG_PATH PYTHON_STABLE_DIR;
const char *python_entry_point_oci_path = PREFIX_OCI_PKG_PATH PYTHON_STABLE_DIR;
