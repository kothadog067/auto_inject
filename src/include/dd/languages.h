#pragma once

#include <errno.h>
#include <stddef.h>
#include <stdio.h>
#include <stdlib.h>
#include <sys/stat.h>
#include <unistd.h>

#include <dd/attrs.h>
#include <dd/version.h>

// Implements a shim for strncpy_s which is C11
// This function aways terminates dst with a null char.
// Copies src to dst. If the end of src is reached before n chars, stops copying
static inline void strncpy_s(char *dst, const char *src, size_t n) {
  if (n > 0) {
    size_t i = 0;
    while (i < n && src[i]) {
      dst[i] = src[i];
      i++;
    }
    if (i == n) {
      dst[n - 1] = '\0';
    } else {
      dst[i] = '\0';
    }
  }
}

#define SEMVER_NUM_BASE 10

// TODO(@natipirati): add a global logger and track errors!
#define get_next_ver(ver_pos, char_ptr)                                                            \
  do {                                                                                             \
    errno = 0;                                                                                     \
    ver_pos = strtol(char_ptr, (char **)&char_ptr, SEMVER_NUM_BASE);                               \
    if (!char_ptr++ || errno) {                                                                    \
      return 0;                                                                                    \
    }                                                                                              \
  } while (0)

static inline int parse_semver_string(const char *str, semver_t *out) {
  if (!str || !out) {
    return 0;
  }
  get_next_ver(out->major, str);

  get_next_ver(out->minor, str);

  get_next_ver(out->patch, str);

  return 1;
}

static inline int semver_to_string(char *out, size_t out_max_len, const semver_t *version) {
  if (out_max_len < 1 || !out || !version) {
    return 0;
  }
  snprintf(out, out_max_len, "%ld.%ld.%ld", version->major, version->minor, version->patch);
  return 1;
}

// we do some naive tests : file exists and readable, file size > 0
static inline int verify_file_exist(const char *filename) {
  // check if file exists
  if (access(filename, R_OK) != 0) {
    // perror("File access error"); TODO: when we implement a proper global logger can log this err
    return 0;  // file doesn't exist or isn't readable
  }

  // get file info
  struct stat file_stat;
  if (stat(filename, &file_stat) != 0) {
    // perror("File stat error"); TODO: when we implement a proper global logger can log this err
    return 0;
  }

  // Check if the file size is greater than 0 (TODO: naive but better than nothing - we should
  // implement a more reliable test - crc or something)
  if (file_stat.st_size <= 0) {
    // fprintf(stderr, "File is empty or has zero size\n"); TODO: when we implement a proper global
    // logger can log this err
    return 0;  // file is empty
  }

  return 1;
}

// will test that even one file exist
static inline int verify_any_files_exist(const char *files[], size_t count) {
  for (size_t ix = 0; ix < count; ix++) {
    if (verify_file_exist(files[ix])) {
      return 1;
    }
  }
  return 0;
}

// will test that ALL files exist
static inline int verify_all_files_exist(const char *files[], size_t count) {
  for (size_t ix = 0; ix < count; ix++) {
    if (!verify_file_exist(files[ix])) {
      return 0;
    }
  }
  return 1;
}

static inline int is_directory_exists(const char *path_to_dir) {
  struct stat info;

  if (stat(path_to_dir, &info) != 0) {
    return 0;
  }

  // verify it's actually a directory
  return (S_ISDIR(info.st_mode)) != 0;
}

typedef struct language_operations {
  int (*entry_point_path_exists)(void
  );  // check if the language specific entry point file exists on disk (if not bail injection)
  int (*is_match)(void);
  int (*get_version_semver)(semver_t *);
  // get_version_string must copy the version string into the char* of size size_t
  int (*get_version_string)(char *out, size_t out_len);
  const char *codename;  // Static string containing the language name: "jvm",
                         // "php", "nodejs", "dotnet", "python"
} language_operations;
