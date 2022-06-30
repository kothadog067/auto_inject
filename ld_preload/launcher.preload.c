#define _GNU_SOURCE
#include <unistd.h>
#include <dlfcn.h>
#include <stdio.h>
#include <string.h>
#include <ctype.h>
#include <stdlib.h>

typedef ssize_t (*execve_func_t)(const char* filename, char* const argv[], char* const envp[]);
static execve_func_t old_execve = NULL;
static const char* java_lib = "-javaagent:/tmp/ddog/dd-java-agent.jar";
static const char* no_trace_flag = "DD_NO_AUTO_TRACE=Y";

int arr_len(char* const arr[]) {
    int arr_len = 0;
    for (int i = 0;arr[i] != NULL;i++) {
        arr_len++;
    }
    return arr_len;
}

int execve(const char* filename, char* const argv[], char* const envp[]) {
    fprintf(stderr, "Running hook\n");
//    fprintf(stderr, "%s\n", filename);
    old_execve = dlsym(RTLD_NEXT, "execve");

    int arg_len = arr_len(argv);
    int env_len = arr_len(envp);

    // check envp for no trace
    for (int i = 0;i< env_len;i++) {
        if (strcmp(envp[i], no_trace_flag) == 0) {
            fprintf(stderr, "flag set, not instrumenting\n");
            return old_execve(filename, argv, envp);
        }
    }

    char **extra_vals = NULL;
    int num_extra_vals = 0;
    char **extra_envp = NULL;
    int num_extra_envp = 0;

    // check if this is a process we care about
    const char s[2] = "/";
    // make a copy of filename so strtok doesn't modify it
    char *proc_name = strdup(filename);
    char *token = strtok(proc_name, s);
    char *last_token = NULL;
    while (token != NULL) {
        last_token = token;
        token = strtok(NULL, s);
    }
    fprintf(stderr, "command: %s\n", last_token);
    if (strcmp(last_token, "java") == 0) {
        fprintf(stderr, "java, instrumenting\n");
        // put in all the Datadog params for Java (service and env can be read from a config file, maybe?)
        extra_vals = malloc(7 * sizeof(char*));
        extra_vals[0] = strdup(java_lib);
        extra_vals[1] = strdup("-Ddd.profiling.enabled=true");
        extra_vals[2] = strdup("-XX:FlightRecorderOptions=stackdepth=256");
        extra_vals[3] = strdup("-Ddd.logs.injection=true");
        extra_vals[4] = strdup("-Ddd.trace.sample.rate=1");
        // TODO make up a service name from the incoming command line
        extra_vals[5] = strdup("-Ddd.service=my-java-app");
        extra_vals[6] = strdup("-Ddd.env=dev");
        num_extra_vals = 7;

        extra_envp = malloc(1 * sizeof(char*));
        extra_envp[0] = "DD_TRACE_AGENT_URL=unix:///tmp/ddog/apm.socket";
        num_extra_envp = 1;
    }
    if (strcmp(last_token, "node") == 0 || strcmp(last_token, "nodemon") == 0) {
        fprintf(stderr, "node, instrumenting\n");
        // put in all the Datadog params for node (service and env can be read from a config file, maybe?)
        extra_vals = malloc(2 * sizeof(char*));
        extra_vals[0] = strdup("--require");
        extra_vals[1] = strdup("/tmp/ddog/node_modules/dd-trace/init");
        num_extra_vals = 2;

        extra_envp = malloc(6 * sizeof(char*));
        extra_envp[0] = "DD_TRACE_AGENT_URL=unix:/tmp/ddog/apm.socket";
        extra_envp[1] = "DD_ENV=dev";
        // TODO make up a service name from the incoming command line
        extra_envp[2] = "DD_SERVICE=my-node-app";
        extra_envp[3] = "DD_LOGS_INJECTION=true";
        extra_envp[4] = "DD_TRACE_SAMPLE_RATE=1";
        extra_envp[5] = "DD_PROFILING_ENABLED=true";
        num_extra_envp = 6;
    }
    if (strcmp(last_token, "ls") == 0) {
        fprintf(stderr, "ls, instrumenting\n");
        extra_vals = malloc(1 * sizeof(char*));
         extra_vals[0] = strdup("-l");
         num_extra_vals = 1;
    }

    free(proc_name);
    if (extra_vals == NULL) {
        fprintf(stderr, "not instrumenting\n");
        return old_execve(filename, argv, envp);
    }

    // allocate the out_argv and out_envp
    char* out_argv[arg_len+num_extra_vals+2];
    char* out_envp[env_len+num_extra_envp+3];

    // put the java agent second in out_argv (after name of process)
    for(int i = 0;i<num_extra_vals;i++) {
        out_argv[i+1] = strdup(extra_vals[i]);
    }
    // copy values over to out_argv
    out_argv[0] = strdup(argv[0]);
    for (int i = 1;i<arg_len;i++) {
        out_argv[i+num_extra_vals] = strdup(argv[i]);
    }
    out_argv[arg_len +num_extra_vals] = NULL;
    // copy values over to out_envp
    for (int i = 0;i<env_len;i++) {
        out_envp[i] = strdup(envp[i]);
    }
    if (extra_envp != NULL) {
        for (int i = 0; i< num_extra_envp;i++) {
            out_envp[env_len + i] = extra_envp[i];
        }
    }
    // put the no trace flag at the end of out_envp
    out_envp[env_len+num_extra_envp] = strdup(no_trace_flag);
    out_envp[env_len+num_extra_envp + 1 ] = NULL;

    // print out_argv and out_envp
    for (int i = 0;i< arg_len +num_extra_vals+1;i++) {
        fprintf(stderr, "%d %s\n", i, out_argv[i]);
    }

//    for (int i = 0;i< env_len +2;i++) {
//        fprintf(stderr, "%s\n", out_envp[i]);
//    }

//    fprintf(stderr, "%s\n", filename);
    return old_execve(filename, out_argv, out_envp);
}

// gcc -std=c99 -o launcher.preload.so -shared launcher.preload.c -Wall -Wfatal-errors -fPIC -g -ldl
// LD_PRELOAD=./launcher.preload.so
// needs to be run before the shell is started or it won't be invoked
// can also put an entry into /etc/ld.so.preload so it take effect before the login shell loads
