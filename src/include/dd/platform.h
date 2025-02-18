#pragma once
#include <stdlib.h>
#include <string.h>
#include <sys/stat.h>
#include <unistd.h>

#define PREFIX_OLD_PKG_PATH "/opt/datadog/"
#define PREFIX_OCI_PKG_PATH "/opt/datadog-packages/"
#define MUSL_LIBC "musl"

int file_exist(const char *filename);
int any_files_exist(const char *files[], size_t count);
int all_files_exist(const char *files[], size_t count);
int directory_exists(const char *path_to_dir);

int using_old_pkg_path(void);

const char *get_libc_version(void);

int is_musl(void);
