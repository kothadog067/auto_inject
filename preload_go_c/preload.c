#define _GNU_SOURCE
#include <ctype.h>
#include <dlfcn.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <sys/wait.h>
#include <unistd.h>
#include <uuid/uuid.h>
#include <stdbool.h>

#ifndef UUID_STR_LEN
#define UUID_STR_LEN 37
#endif

typedef ssize_t (*execve_func_t)(const char *filename, char *const argv[],
                                 char *const envp[]);
static execve_func_t old_execve = NULL;

int arr_len(char *const arr[]) {
  int arr_len = 0;
  for (int i = 0; arr[i] != NULL; i++) {
    arr_len++;
  }
  return arr_len;
}

char *uuid(char out[UUID_STR_LEN]) {
  uuid_t b;
  uuid_generate(b);
  uuid_unparse_lower(b, out);
  return out;
}

static const char *no_inject_flag = "DD_LIBRARY_INJECT=";
static const char *debug_flag = "DD_INJECT_DEBUG=";

const char *suffix_after_prefix(const char *pre, const char *str) {
  if (strncmp(pre, str, strlen(pre)) != 0) {
    return NULL;
  }
  return &str[strlen(pre)];
}

bool timed_wait(bool do_debug, const char *filename, char **go_argv, char *const envp[]); 

int execve(const char *filename, char *const argv[], char *const envp[]) {
  old_execve = dlsym(RTLD_NEXT, "execve");

  int env_len = arr_len(envp);
  bool do_debug = false;

  // check envp for no trace
  for (int i = 0; i < env_len; i++) {
    const char *no_trace_val = suffix_after_prefix(no_inject_flag, envp[i]);
    if (no_trace_val != NULL) {
      // check if it's N, n, FALSE, false, or 0
      if (strcmp("N", no_trace_val) == 0 || strcmp("n", no_trace_val) == 0 ||
          strcmp("FALSE", no_trace_val) == 0 ||
          strcmp("false", no_trace_val) == 0 ||
          strcmp("0", no_trace_val) == 0) {
        if (do_debug) {
          fprintf(stderr, "flag set, not injecting\n");
        }
        return old_execve(filename, argv, envp);
      }
    }
    // check if debug flag is set
    const char *debug_val = suffix_after_prefix(debug_flag, envp[i]);
    if (debug_val != NULL) {
      // check if it's N, n, FALSE, false, or 0
      if (strcmp("Y", debug_val) == 0 || strcmp("y", debug_val) == 0 ||
          strcmp("TRUE", debug_val) == 0 ||
          strcmp("true", debug_val) == 0 ||
          strcmp("1", debug_val) == 0) {
        do_debug = true;
        fprintf(stderr, "debug enabled\n");
      }
    }
  }

  // generate a 16-byte UUID
  char out[UUID_STR_LEN] = {0};
  char *guid = uuid(out);

  // allocate for go exec
  int cmd_line_len = arr_len(argv);
  char **go_argv =
      calloc((cmd_line_len + 3),
             sizeof(char *)); // include filename and uuid +1 for NULL

  go_argv[0] = strdup(guid);
  go_argv[1] = strdup(filename);
  for (int i = 0; i < cmd_line_len; i++) {
    go_argv[i + 2] = strdup(argv[i]);
  }

  bool complete = timed_wait(do_debug, filename, go_argv, envp);

  // free up go_argv memory
  for (int i = 0; i < cmd_line_len + 3; i++) {
    free(go_argv[i]);
  }
  free(go_argv);

  if (!complete) {
    if (do_debug) {
      fprintf(stderr, "error in process, not injecting\n");
    }
    return old_execve(filename, argv, envp); 
  }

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

  // 58 == strlen("/tmp/dd_process_info_")+strlen(guid)+1 for NULL
  char out_file[58] = {0};
  strcat(out_file, "/tmp/dd_process_info_");
  strcat(out_file, guid);

  FILE *fp = fopen(out_file, "r");
  if (fp == NULL) {
    fprintf(stderr, "error reading file %s\n", out_file);
    // launch process without changes
    return old_execve(filename, argv, envp);
  }

  char *line = NULL;
  size_t len = 0;
  ssize_t read;
  // read the filename
  read = getline(&line, &len, fp);
  // convert last byte in line to 0 so it can be used as a string
  line[read - 1] = 0;
  char *out_filename = strdup(line);
  // read the number of args
  read = getline(&line, &len, fp);
  // convert last byte in line to 0 so it can be used as a string
  line[read - 1] = 0;
  int num_args = atoi(line);

  // read the args
  char **out_argv = calloc((num_args + 1), sizeof(char *));
  for (int i = 0; i < num_args; i++) {
    read = getline(&line, &len, fp);
    // convert last byte in line to 0 so it can be used as a string
    line[read - 1] = 0;
    out_argv[i] = strdup(line);
  }

  // read the number of env_vars
  read = getline(&line, &len, fp);
  // convert last byte in line to 0 so it can be used as a string
  line[read - 1] = 0;
  int num_envp = atoi(line);

  // read the env vars
  char **out_envp = calloc((num_envp + 1), sizeof(char *));
  for (int i = 0; i < num_envp; i++) {
    read = getline(&line, &len, fp);
    // convert last byte in line to 0 so it can be used as a string
    line[read - 1] = 0;
    out_envp[i] = strdup(line);
  }

  fclose(fp);
  if (line) {
    free(line);
  }
  remove(out_file);

  int result = old_execve(out_filename, out_argv, out_envp);
  // free up the memory from the execve call (maybe not needed?)
  free(out_filename);
  for (int i = 0; i < num_args; i++) {
    free(out_argv[i]);
  }
  free(out_argv);
  for (int i = 0; i < num_envp; i++) {
    free(out_envp[i]);
  }
  free(out_envp);
  return result;
}

bool timed_wait(bool do_debug, const char *filename, char **go_argv, char *const envp[]){
  // fork to run Go program to do the processing
  // wait is time limited to 1 second
  // from https://stackoverflow.com/a/8020324
  const unsigned int timeout_time = 1;
  pid_t intermediate_pid = fork();
  if (intermediate_pid == 0) {
    pid_t worker_pid = fork();
    if (worker_pid == 0) {
      // Call in a child process
      if (do_debug) {
        fprintf(stderr, "calling go processor\n");
      }
      old_execve("/opt/datadog/apm/inject/process", go_argv, envp);
      if (do_debug) {
        fprintf(stderr, "done with go process\n");
      }
      _exit(0);
    }

    if (worker_pid == -1) {
      fprintf(stderr, "error forking worker\n");
      _exit(1);
    }

    pid_t timeout_pid = fork();
    if (timeout_pid == 0) {
      sleep(timeout_time);
      _exit(0);
    }
    if (timeout_pid == -1) {
      fprintf(stderr, "error forking timer\n");
    }

    int status = 0;
    pid_t exited_pid = wait(NULL);
    if (exited_pid == worker_pid) {
      if (timeout_pid != -1) {
        kill(timeout_pid, SIGKILL);
      }
    } else {
      if (do_debug) {
        fprintf(stderr, "timed out\n");
      }
      kill(worker_pid, SIGKILL); 
      status = 1;
    }
    wait(NULL); // Collect the other process
    _exit(status);   
  }
  if (intermediate_pid == -1) {
    fprintf(stderr, "error forking\n");
    // launch process without changes
    return false;
  }

  if (do_debug) {
    fprintf(stderr, "waiting...\n");
  }
  int *status = calloc(sizeof(int), 1);
  waitpid(intermediate_pid, status, 0);
  int out_status = WEXITSTATUS(*status);
  if (do_debug) {
    fprintf(stderr, "done waiting!\n");
  }
  return out_status == 0;
}
