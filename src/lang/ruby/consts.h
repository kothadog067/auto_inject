#pragma once

#include <dd/platform.h>

#define RUBY_STABLE_DIR                                                                            \
  "datadog-apm-library-ruby/"                                                                      \
  "stable/"

const char *ruby_entry_point_k8s = PREFIX_K8S RUBY_STABLE_DIR "host_inject.rb";
const char *ruby_entry_point_other = PREFIX_OTHER RUBY_STABLE_DIR "host_inject.rb";
