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
    #define UUID_STR_LEN 36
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

int execve(const char* filename, char* const argv[], char* const envp[]) {
    fprintf(stderr, "in execve\n");
    old_execve = dlsym(RTLD_NEXT, "execve");

    // generate a 16-byte UUID
    char out[UUID_STR_LEN]={0};
    char *guid = uuid(out);
    fprintf(stderr, "%s\n", guid);

    // vars to store values in
    char *out_filename;
    char **out_argv;
    char **out_envp;

    // fork to run Go program to do the processing
    if (fork() == 0) {
            // Call in a child process
            fprintf(stderr, "calling go processor\n");
            int cmd_line_len = arr_len(argv);
            char **go_argv = malloc((cmd_line_len + 3) * sizeof(char*)); // include filename and uuid +1 for NULL

            go_argv[0] = strdup(guid);
            go_argv[1] = strdup(filename);
            for (int i =0;i<cmd_line_len;i++) {
                go_argv[i+2] = strdup(argv[i]);
            }
            go_argv[cmd_line_len+2] = 0;
            old_execve("/opt/datadog/inject/process", go_argv, envp);
            return 0;
    }
    // Wait for the process to complete
    wait(NULL);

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
    char *out_file = strcat("/tmp/dd_process_info_",guid);
    FILE *fp = fopen(out_file, "r");
    if (fp == NULL) {
        exit(EXIT_FAILURE);
    }
    char *line = NULL;
    size_t len = 0;
    ssize_t read;
    // read the filename
    read = getline(&line, &len, fp);
    // convert last byte in line to 0 so it can be used as a string
    line[read-1] = 0;
    out_filename = strdup(line);
    // read the number of args
    read = getline(&line, &len, fp);
    // convert last byte in line to 0 so it can be used as a string
    line[read-1] = 0;
    int num_args = atoi(line);
    out_argv = malloc(num_args * sizeof(char*));
    for (int i = 0l;i<num_args;i++) {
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
    out_envp = malloc(num_args * sizeof(char*));
    for (int i = 0l;i<num_envp;i++) {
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

	int result = old_execve(out_filename, out_argv, out_envp);
	return result;
}

