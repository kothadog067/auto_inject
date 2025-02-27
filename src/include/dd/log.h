#pragma once

#define LOG_OUTPUT_STDOUT_FLAG (1 << 0)
#define LOG_OUTPUT_FILE_FLAG (1 << 1)
#define LOG_OUTPUT_SYSLOG_FLAG (1 << 2)

typedef enum {
    LOG_LEVEL_DEBUG,
    LOG_LEVEL_INFO,
    LOG_LEVEL_WARN,
    LOG_LEVEL_ERROR,
    LOG_LEVEL_FATAL,
    LOG_LEVEL_MAX
} log_level_t;

typedef struct log_config {
    unsigned int output_flags;
    char *file_path;
    log_level_t level;
} log_config_t;
