#define _GNU_SOURCE

#include <dirent.h>
#include <errno.h>
#include <fcntl.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <sys/stat.h>
#include <sys/types.h>
#include <unistd.h>

void print_usage(void) {
  printf("Usage: dd_cp SOURCE DEST\n");
  printf("Copy SOURCE to DEST, or SOURCE to DIRECTORY, recursively\n");
}

char *concat_path(char *dir, char *name) {
  size_t needed = snprintf(NULL, 0, "%s/%s", dir, name);
  char *new = malloc(needed + 1);
  snprintf(new, needed + 1, "%s/%s", dir, name);
  return new;
}

int copy_file(int src, int dst) {
  ssize_t bytes_read = 0;
  do {
    char buf[4096] = {0};
    bytes_read = read(src, buf, sizeof(buf));
    ssize_t total_written = 0;
    while (bytes_read != total_written) {
      ssize_t written = write(dst, &buf[total_written], bytes_read);
      total_written += written;
    }
  } while (bytes_read > 0);
  return 0;
}

int copy_path(char *src, char *dst) {
  int ret = 0;
  int retval = -1, src_fd = -1, dst_fd = -1, dest_exists = 0;
  DIR *dp = 0;
  struct dirent *d;

  struct stat src_stat = {0};
  ret = stat(src, &src_stat);
  if (ret < 0) {
    return ret;
  }

  struct stat dst_stat = {0};
  ret = stat(dst, &dst_stat);
  if (ret < 0 && errno != ENOENT) {
    return -1;
  } else if (ret < 0 && errno == ENOENT) {
    dest_exists = 0;
  } else {
    dest_exists = 1;
  }

  if (S_ISREG(src_stat.st_mode)) {
    src_fd = open(src, O_RDONLY | O_DIRECT);
    if (src_fd < 0) {
      return -1;
    }
    int new_mode = src_stat.st_mode;
    dst_fd = open(dst, O_WRONLY | O_CREAT | O_EXCL | O_DIRECT, new_mode);
    if (dst_fd == -1) {
      ret = unlink(dst);
      if (ret < 0) {
        retval = -1;
        goto exit;
      }
      dst_fd = open(dst, O_WRONLY | O_CREAT | O_EXCL | O_DIRECT, new_mode);
      if (dst_fd < 0) {
        retval = -1;
        goto exit;
      }
    }
    ret = copy_file(src_fd, dst_fd);
    if (ret < 0) {
      retval = -1;
      goto exit;
    }
  } else if (S_ISDIR(src_stat.st_mode)) {
    if (!dest_exists) {
      mode_t mode = src_stat.st_mode;
      /* Allow owner to access new dir (at least for now) */
      mode |= S_IRWXU;
      if (mkdir(dst, mode) < 0) {
        return -1;
      }
      dp = opendir(src);
      if (dp == NULL) {
        retval = -1;
        goto exit;
      }

      while ((d = readdir(dp)) != NULL) {
        char *new_src, *new_dst;

        new_src = concat_path(src, d->d_name);
        if (new_src == NULL) {
          continue;
        }
        new_dst = concat_path(dst, d->d_name);
        ret = copy_path(new_src, new_dst);
        free(new_dst);
        free(new_src);
        if (ret < 0) {
          retval = -1;
          goto exit;
        }

        if (!dest_exists) {
          if (chmod(dst, src_stat.st_mode) < 0) {
            // todo log something
          }
        }
        errno = 0;
      }
      // Error while iterating over dir
      if (errno != 0) {
        retval = -1;
        goto exit;
      }
    }
  }

  retval = 0;
exit:
  if (dst_fd >= 0) {
    if (close(dst_fd) < 0) {
      retval = -1;
    }
  }
  if (src_fd >= 0) {
    if (close(src_fd) < 0) {
      retval = -1;
    }
  }
  if (dp != NULL) {
    if (closedir(dp) < 0) {
      retval = -1;
    }
  }
  return retval;
}

int main(int argc, char **argv) {
  if (argc != 3) {
    print_usage();
    return 1;
  }
  char *source = argv[1];
  char *dest = argv[2];

  return copy_path(source, dest);
}
