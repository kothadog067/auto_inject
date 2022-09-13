#define _GNU_SOURCE
#include <unistd.h>
#include <dlfcn.h>
#include <stdio.h>
#include <string.h>
#include <ctype.h>
#include <stdlib.h>
#include <uuid/uuid.h>
#include <sys/wait.h>

#ifndef UUID_STR_LEN
#define UUID_STR_LEN 37
#endif

typedef ssize_t (*execve_func_t)(const char* filename, char* const argv[], char* const envp[]);
static execve_func_t old_execve = NULL;

int arr_len(char* const arr[]) {
    int arr_len = 0;
    for (int i = 0;arr[i] != NULL;i++) {
        arr_len++;
    }
    return arr_len;
}

char* uuid(char out[UUID_STR_LEN]){
  uuid_t b;
  uuid_generate(b);
  uuid_unparse_lower(b, out);
  return out;
}

static const char* no_instrument_flag = "DD_AUTO_INSTRUMENT=";

const char *suffix_after_prefix(const char *pre, const char *str) {
    if (strncmp(pre, str, strlen(pre)) != 0) {
        return NULL;
    }
    return &str[strlen(pre)];
}

int execve(const char* filename, char* const argv[], char* const envp[]) {
    fprintf(stderr, "in execve\n");
    old_execve = dlsym(RTLD_NEXT, "execve");

    int env_len = arr_len(envp);

    // check envp for no trace
    for (int i = 0;i< env_len;i++) {
        const char* no_trace_val = suffix_after_prefix(no_instrument_flag, envp[i]);
        if (no_trace_val != NULL) {
            //check if it's N, n, FALSE, false, or 0
            if (strcmp("N", no_trace_val) == 0 ||
                strcmp("n", no_trace_val) == 0 ||
                strcmp("FALSE", no_trace_val) == 0 ||
                strcmp("false", no_trace_val) == 0 ||
                strcmp("0", no_trace_val) == 0) {
                fprintf(stderr, "flag set, not instrumenting\n");
                return old_execve(filename, argv, envp);
            }
        }
    }

    // generate a 16-byte UUID
    char out[UUID_STR_LEN]={0};
    char *guid = uuid(out);

    // fork to run Go program to do the processing
    if (fork() == 0) {
            // Call in a child process
            fprintf(stderr, "calling go processor\n");
            int cmd_line_len = arr_len(argv);
            char **go_argv = calloc((cmd_line_len + 3) , sizeof(char*)); // include filename and uuid +1 for NULL

            go_argv[0] = strdup(guid);
            go_argv[1] = strdup(filename);
            for (int i =0;i<cmd_line_len;i++) {
                go_argv[i+2] = strdup(argv[i]);
            }
            old_execve("/opt/datadog/inject/process", go_argv, envp);
            fprintf(stderr, "done with go process\n");

            // free up go_argv memory
            for (int i = 0;i<cmd_line_len+3;i++) {
                free(go_argv[i]);
            }
            free(go_argv);
            return 0;
    }
    fprintf(stderr,"waiting...\n");
    wait(NULL);
    fprintf(stderr,"done waiting!\n");
    // now read the file
    /*
    format:
    filename
    num_args
    arg0
    ...
    argN
    num_env
    env0 (key=value)
    ...
    envN
    */
    char out_file[58] = {0}; //strlen("/tmp/dd_process_info_")+strlen(guid)+1 for NULL
    strcat(out_file, "/tmp/dd_process_info_");
    strcat(out_file,guid);

    FILE *fp = fopen(out_file, "r");
    if (fp == NULL) {
	    fprintf(stderr,"error reading file\n");
        exit(EXIT_FAILURE);
    }

    char *line = NULL;
    size_t len = 0;
    ssize_t read;
    // read the filename
    read = getline(&line, &len, fp);
    // convert last byte in line to 0 so it can be used as a string
    line[read-1] = 0;
    char *out_filename = strdup(line);
    // read the number of args
    read = getline(&line, &len, fp);
    // convert last byte in line to 0 so it can be used as a string
    line[read-1] = 0;
    int num_args = atoi(line);

    // read the args
    char **out_argv = calloc((num_args+1) , sizeof(char*));
    for (int i = 0;i<num_args;i++) {
        read = getline(&line, &len, fp);
        // convert last byte in line to 0 so it can be used as a string
        line[read-1] = 0;
        out_argv[i] = strdup(line);
    }

    // read the number of env_vars
    read = getline(&line, &len, fp);
    // convert last byte in line to 0 so it can be used as a string
    line[read-1] = 0;
    int num_envp = atoi(line);

    // read the env vars
    char **out_envp = calloc((num_envp+1) , sizeof(char*));
    for (int i = 0;i<num_envp;i++) {
        read = getline(&line, &len, fp);
        // convert last byte in line to 0 so it can be used as a string
        line[read-1] = 0;
        out_envp[i] = strdup(line);
    }

    fclose(fp);
    if (line) {
        free(line);
    }
    remove(out_file);

	fprintf(stderr, "%s\n", out_filename);


	int result = old_execve(out_filename, out_argv, out_envp);
	// free up the memory from the execve call (maybe not needed?)
	free(out_filename);
	for (int i =0;i<num_args;i++) {
	    free(out_argv[i]);
	}
	free(out_argv);
    for (int i =0;i<num_envp;i++) {
        free(out_envp[i]);
    }
	free(out_envp);
	return result;
}

