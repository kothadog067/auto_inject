#define _GNU_SOURCE
#include "test.h"
#include "utils.h"

#include <dd/configuration.h>

UTEST(config, parse_correct_log_level) {
  setenv(LOG_LEVEL_ENV, log_level_to_string(LOG_INFO), 1);

  config_init();
  ASSERT_EQ(config_log_level(), (size_t)LOG_INFO);
}

UTEST(config, parse_correct_log_level_err) {
  setenv(LOG_LEVEL_ENV, log_level_to_string(LOG_ERR), 1);
  config_init();
  ASSERT_EQ(config_log_level(), (size_t)LOG_ERR);
}

UTEST(config, parse_correct_log_level_unknown) {
  setenv(LOG_LEVEL_ENV, "unknown", 1);
  config_init();
  ASSERT_EQ(config_log_level(), (size_t)LOG_NONE);
}

UTEST(config, parse_correct_log_sink) {
  SET_SINK(LOG_SINK_STDOUT);
  config_init();
  ASSERT_EQ(config_log_sinks(), (size_t)LOG_SINK_STDOUT);
}

UTEST(config, parse_correct_log_multiple_sinks) {
  SET_SINK(LOG_SINK_STDOUT | LOG_SINK_STDERR | LOG_SINK_SYSLOG);
  config_init();
  ASSERT_EQ(config_log_sinks(), (size_t)(LOG_SINK_STDOUT | LOG_SINK_STDERR | LOG_SINK_SYSLOG));
}

UTEST(platform, injection_platform) {
  setenv(DD_PLATFORM_HOST_ENV, "host", 1);
  config_init();
  ASSERT_EQ((unsigned int)PLATFORM_HOST, config_injection_platform());

  setenv(DD_PLATFORM_HOST_ENV, "docker", 1);
  config_init();
  ASSERT_EQ((unsigned int)PLATFORM_DOCKER, config_injection_platform());

  setenv(DD_PLATFORM_HOST_ENV, "k8s", 1);
  config_init();
  ASSERT_EQ((unsigned int)PLATFORM_K8S, config_injection_platform());
}

UTEST(platform, injection_platform_unset) {
  unsetenv(DD_PLATFORM_HOST_ENV);
  config_init();
  ASSERT_EQ((unsigned int)PLATFORM_HOST, config_injection_platform());
}
