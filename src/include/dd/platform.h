#pragma once
#include <stdlib.h>
#include <string.h>

// https://github.com/DataDog/datadog-agent/blob/439e58452af73aafbceb626f0d2071cde9ee6e64/pkg/clusteragent/admission/mutate/autoinstrumentation/injector.go#L135-L136
#define PLATFORM_ENV_KEY "DD_INJECT_SENDER_TYPE"
#define PLATFORM_ENV_K8S_VAL "k8s"

#define PREFIX_K8S "/opt/datadog/"
#define PREFIX_OTHER "/opt/datadog-packages/"
#define MUSL_LIBC "musl"

int is_k8s(void);

const char *get_libc_version(void);

int is_musl(void);
