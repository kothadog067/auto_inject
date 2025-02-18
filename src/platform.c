#define _GNU_SOURCE
#include <stdlib.h>
#include <string.h>
#include <unistd.h>

#include <dd/platform.h>

// we do some naive tests : file exists and readable, file size > 0
int file_exist(const char *filename) {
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
int any_files_exist(const char *files[], size_t count) {
  for (size_t ix = 0; ix < count; ix++) {
    if (file_exist(files[ix])) {
      return 1;
    }
  }
  return 0;
}

// will test that ALL files exist
int all_files_exist(const char *files[], size_t count) {
  for (size_t ix = 0; ix < count; ix++) {
    if (!file_exist(files[ix])) {
      return 0;
    }
  }
  return 1;
}

int directory_exists(const char *path_to_dir) {
  struct stat info;

  if (stat(path_to_dir, &info) != 0) {
    return 0;
  }

  // verify it's actually a directory
  return (S_ISDIR(info.st_mode)) != 0;
}

#define MUSL_LIBC "musl"
#define BUF_LIBC_VERSION 32

const char *get_libc_version(void) {
  static char buffer[BUF_LIBC_VERSION];
  if (confstr(_CS_GNU_LIBC_VERSION, buffer, sizeof(buffer)) > 0) {
    return buffer;
  }
  return MUSL_LIBC;
}

int is_musl(void) {
  return strncmp(get_libc_version(), MUSL_LIBC, sizeof(MUSL_LIBC)) == 0;
}