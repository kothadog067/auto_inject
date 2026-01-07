#include <stdio.h>
#include <stdlib.h>
#include <string.h>

#define PCRE2_CODE_UNIT_WIDTH 8
#include <pcre2.h>

// Convert a string with placeholders to a regex.
// See https://docs.phpunit.de/en/10.5/assertions.html#assertstringmatchesformat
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
          strcpy(p, "[^\n]*");
          p += sizeof("[^\n]*") - 1;
          break;
        case 'A':
          strcpy(p, "(.|\n)*");
          p += sizeof("(.|\n)*") - 1;
          break;
        case 'd':
          strcpy(p, "[0-9]+");
          p += sizeof("[0-9]+") - 1;
          break;
        case 'f':
          strcpy(p, "[0-9]*\\.?[0-9]+");
          p += sizeof("[0-9]*\\.?[0-9]+") - 1;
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

// Match text against regex pattern using PCRE2
// Returns: 1 if match, 0 if no match, -1 on error
int strmatch_regex_match(const char *regex, const char *text) {
  int errornumber;
  PCRE2_SIZE erroroffset;

  pcre2_code *re = pcre2_compile(
      (PCRE2_SPTR)regex,
      PCRE2_ZERO_TERMINATED,
      0,
      &errornumber,
      &erroroffset,
      NULL
  );

  if (re == NULL) {
    return -1; // Regex compilation failed
  }

  pcre2_match_data *match_data = pcre2_match_data_create_from_pattern(re, NULL);

  int rc = pcre2_match(
      re,
      (PCRE2_SPTR)text,
      strlen(text),
      0,
      0,
      match_data,
      NULL
  );

  pcre2_match_data_free(match_data);
  pcre2_code_free(re);

  return (rc >= 0) ? 1 : 0; // 1 if match, 0 if no match
}
