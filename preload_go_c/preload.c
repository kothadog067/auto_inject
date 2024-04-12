#define _GNU_SOURCE
#include <ctype.h>
#include <dlfcn.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <sys/wait.h>
#include <unistd.h>
#include <stdbool.h>
#include <signal.h>
#include <sys/types.h>

#ifndef UUID_STR_LEN
#define UUID_STR_LEN 37
#endif

// INSTALL_PATH is the installation path defined as a build flag.
// Defaults to /opt/datadog/apm
#ifndef INSTALL_PATH
#define INSTALL_PATH "/opt/datadog/apm"
#endif

typedef ssize_t (*execve_func_t)(const char *filename, char *const argv[],
                                 char *const envp[]);
int arr_len(char *const arr[]) {
  int arr_len = 0;
  for (int i = 0; arr[i] != NULL; i++) {
    arr_len++;
  }
  return arr_len;
}

#ifndef SYS_getrandom
#if __x86_64__
// Valid for x64; when we do ARM64 support, need to set to 278 for that arch
// https://chromium.googlesource.com/chromiumos/docs/+/master/constants/syscalls.md#cross_arch-numbers
#define SYS_getrandom 318
#elif __aarch64__
#define SYS_getrandom 278
#else
#error unknown architecture
#endif
/*
 * Flags for getrandom(2)
 *
 * GRND_NONBLOCK	Don't block and return EAGAIN instead
 * GRND_RANDOM		No effect
 * GRND_INSECURE	Return non-cryptographic random bytes
 */
#define GRND_NONBLOCK	0x0001
#define GRND_RANDOM	    0x0002
#define GRND_INSECURE	0x0004
#endif

char *myuuid(char out[UUID_STR_LEN]) {
  static char vals[16] = "0123456789abcdef";
  // use UUID_STR_LEN/2 for the buffer
  // out needs to be a zero-terminated char array.
  // it should be 37.
  unsigned char buf[UUID_STR_LEN/2]= {0};
  long rc = syscall(SYS_getrandom, buf, UUID_STR_LEN/2, GRND_NONBLOCK);
  if (rc == -1) {
    // on error, return back a z in the 1st position, so we know to just exec
    out[0] = 'z';
    return out;
  }
  for(int i = 0;i<UUID_STR_LEN-1;i+=2) {
    int val = buf[i/2];
    int low = val&0xf;
    int high = val>>4;
    out[i] = vals[low];
    out[i+1] = vals[high];
  }
  out[8]='-';
  out[13]='-';
  out[18]='-';
  out[23]='-';
  return out;
}

static const char *no_inject_flag = "DD_INSTRUMENT_SERVICE_WITH_APM=";
static const char *debug_flag = "DD_APM_INSTRUMENTATION_DEBUG=";

const char *suffix_after_prefix(const char *pre, const char *str) {
  if (strncmp(pre, str, strlen(pre)) != 0) {
    return NULL;
  }
  return &str[strlen(pre)];
}

bool timed_wait(bool do_debug, const char *filename, char **go_argv, char *const envp[]); 

char *read_multi_line(FILE *fp);

#ifndef SYS_execve
#if __x86_64__
// Valid for x64; when we do ARM64 support, need to set to 221 for that arch
// https://chromium.googlesource.com/chromiumos/docs/+/master/constants/syscalls.md#cross_arch-numbers
#define SYS_execve 59
#elif __aarch64__
#define SYS_execve 221
#else
#error unknown architecture
#endif
#endif

int old_execve(const char *path, char *const argv[], char *const envp[]) {
    /* do we need to use environ if envp is null? */
    return syscall(SYS_execve, path, argv, envp);
}

int execve(const char *filename, char *const argv[], char *const envp[]) {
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
  char *guid = myuuid(out);
  if (guid[0] == 'z') {
    if (do_debug) {
        fprintf(stderr, "error generating guid, not injecting\n");
    }
    return old_execve(filename, argv, envp);
  }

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

  char *out_filename = read_multi_line(fp);
  // read the number of args
  char *num_args_str = read_multi_line(fp);
  int num_args = atoi(num_args_str);
  free(num_args_str);

  // read the args
  char **out_argv = calloc((num_args + 1), sizeof(char *));
  for (int i = 0; i < num_args; i++) {
    out_argv[i] = read_multi_line(fp);
  }

  // read the number of env_vars
  char *num_envp_str = read_multi_line(fp);
  int num_envp = atoi(num_envp_str);
  free(num_envp_str);

  // read the env vars
  char **out_envp = calloc((num_envp + 1), sizeof(char *));
  for (int i = 0; i < num_envp; i++) {
    out_envp[i] = read_multi_line(fp);
  }

  fclose(fp);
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

      // build the path to the go processor using the install path
      // the install path can be overridden as a build flag
      int len = strlen(INSTALL_PATH) + strlen("/inject/process") + 1; // +1 for NULL
      char path[len];
      memset(path, 0, len);
      strcat(path, INSTALL_PATH);
      strcat(path, "/inject/process");

      old_execve(path, go_argv, envp);
      // shouldn't actually print anything. If it does, we have a problem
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

char *read_multi_line(FILE *fp) {
    char *out_line = NULL;
    ssize_t total_len = 0;
    while (true) {
        char *line = NULL;
        size_t len = 0;
        ssize_t read;
        // read the filename
        read = getline(&line, &len, fp);
        // if the length of the line is 2 characters, the first character is ASCII 7 (bel)
        // and the 2nd character is ASCII 14 (newline)
        if (read == 2 && line[0] == 7 && line[1] == '\n') {
            // then we are at the end, the current value of line should be stored
            // convert last byte in line to 0 so it can be used as a string
            free(line);
            out_line[total_len-1] = 0;
            return out_line;
        }
        char *new_out_line = (char*)calloc(total_len+read+1, sizeof(char));
        if (total_len != 0) {
                strcat(new_out_line, out_line);
                free(out_line);
        }
        strcat(new_out_line,line);
        free(line);
        total_len += read;
        out_line = new_out_line;
    }
}
