#pragma once

#include <dd/platform.h>

#define RUBY_STABLE_DIR                                                                            \
  "datadog-apm-library-ruby/"                                                                      \
  "stable/"

const char *ruby_entry_point_old_path = PREFIX_OLD_PKG_PATH RUBY_STABLE_DIR "host_inject.rb";
const char *ruby_entry_point_oci_path = PREFIX_OCI_PKG_PATH RUBY_STABLE_DIR "host_inject.rb";
