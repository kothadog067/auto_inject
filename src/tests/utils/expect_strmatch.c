#include <regex.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

char *strmatch_format_to_regex(const char *format) {
  size_t len = strlen(format);
  size_t bufsize = len * 5 + 16;
  char *regex = malloc(bufsize);
  if (!regex)
    return NULL;

  char *p = regex;
  *p++ = '^';

  for (size_t i = 0; i < len; ++i) {
    if (format[i] == '%') {
      i++;
      switch (format[i]) {
        case 's':
          strcpy(p, ".*?");
          p += 4;
          break;
        case 'd':
          strcpy(p, "[0-9]+");
          p += 6;
          break;
        case 'f':
          strcpy(p, "[0-9]*\\.?[0-9]+");
          p += 14;
          break;
        case '%':
          *p++ = '%';
          break;
        default:
          // unsupported, treat literally
          *p++ = '%';
          *p++ = format[i];
      }
    } else {
      // Escape regex special characters
      if (strchr(".^$|()[]*+?{}\\", format[i])) {
        *p++ = '\\';
      }
      *p++ = format[i];
    }
  }

  *p++ = '$';
  *p = '\0';
  return regex;
}
