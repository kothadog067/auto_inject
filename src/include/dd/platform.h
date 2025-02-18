#pragma once
#include <stdlib.h>
#include <string.h>
#include <sys/stat.h>
#include <unistd.h>

// https://github.com/DataDog/datadog-agent/blob/439e58452af73aafbceb626f0d2071cde9ee6e64/pkg/clusteragent/admission/mutate/autoinstrumentation/injector.go#L135-L136
#define PLATFORM_ENV_KEY "DD_INJECT_SENDER_TYPE"
#define PLATFORM_ENV_K8S_VAL "k8s"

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
