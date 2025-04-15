#define _GNU_SOURCE
#include "test.h"
#include "utils.h"

#include <dd/config.h>

UTEST(config, parse_correct_log_level_t) {
    SET_log_level_t(LOG_INFO);
    config_init();
    ASSERT_EQ(get_log_level(), (size_t) LOG_INFO);
}

UTEST(config, parse_correct_log_level_t_err) {
    SET_log_level_t(LOG_ERR);
    config_init();
    ASSERT_EQ(get_log_level(), (size_t) LOG_ERR);
}

UTEST(config, parse_correct_log_level_t_unknown) {
    setenv(LOG_LEVEL_ENV, "unknown", 1);
    config_init();
    ASSERT_EQ(get_log_level(), (size_t) LOG_NONE);
}

UTEST(config, parse_correct_log_sink) {
    SET_SINK(LOG_SINK_STDOUT);
    config_init();
    ASSERT_EQ(get_log_sinks(), (size_t) LOG_SINK_STDOUT);
}

UTEST(config, parse_correct_log_multiple_sinks) {
    SET_SINK(LOG_SINK_STDOUT | LOG_SINK_STDERR | LOG_SINK_SYSLOG);
    config_init();
    ASSERT_EQ(get_log_sinks(), (size_t) (LOG_SINK_STDOUT | LOG_SINK_STDERR | LOG_SINK_SYSLOG));
}
