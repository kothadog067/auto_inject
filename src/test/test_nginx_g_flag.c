#define _GNU_SOURCE
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <stdbool.h>

#include <dd/process.h>
#include "../lang/nginx/nginx_args.h"

/// @pawel TODO:  - this test is IMO very boilerplate-y and need cleanup and UN-AIification

#if 0
/**
 * Unit test for nginx -g flag handling logic
 *
 * This tests the nginx_build_args_with_module function from nginx_args.c:
 * - If -g doesn't exist, add it
 * - If -g exists, prepend our directive to the existing value
 */

// Wrapper to call the real implementation
char **build_new_args(args_t *args, const char *nginx_module, int *out_argc) {
  return nginx_build_args_with_module(args, nginx_module, out_argc);
}

void free_new_args(char **new_args, int argc, args_t *original_args) {
  if (!new_args) return;

  // Free the allocated merged_g_value
  // We only need to free pointers that were malloc'd
  // String literals like "-g" should NOT be freed
  for (int i = 0; i < argc; ++i) {
    if (new_args[i]) {
      // Check if this pointer is NOT from the original args
      // AND is not a string literal (like "-g")
      bool is_original = false;
      for (int j = 0; j < original_args->argc; ++j) {
        if (new_args[i] == original_args->argv[j]) {
          is_original = true;
          break;
        }
      }

      // Also skip string literals (they have addresses in the .rodata section)
      // We can identify them by checking if they're in the heap
      // For simplicity, only free if it matches the pattern of our allocated strings
      if (!is_original && strcmp(new_args[i], "-g") != 0) {
        // Check if this looks like our merged_g_value (contains "load_module")
        if (strstr(new_args[i], "load_module") != NULL) {
          free(new_args[i]);
        }
      }
    }
  }
  free(new_args);
}

int main(void) {
  printf("=== Nginx -g Flag Handling Test ===\n\n");
  int test_failed = 0;

  // Test 1: No -g flag exists, should add it
  {
    printf("Test 1: No -g flag exists...\n");
    const char *argv1[] = {"nginx", "-c", "/etc/nginx/nginx.conf"};
    args_t args1 = {.argc = 3, .argv = (char **)argv1};
    const char *module = "load_module /path/to/module.so;";
    int new_argc = 0;

    char **new_args = build_new_args(&args1, module, &new_argc);

    if (!new_args) {
      printf("  ✗ FAIL: build_new_args returned NULL\n\n");
      test_failed = 1;
    } else {
      // Should have: nginx -c /etc/nginx/nginx.conf -g "load_module ..."
      if (new_argc == 5 &&
          new_args[0] && strcmp(new_args[0], "nginx") == 0 &&
          new_args[1] && strcmp(new_args[1], "-c") == 0 &&
          new_args[2] && strcmp(new_args[2], "/etc/nginx/nginx.conf") == 0 &&
          new_args[3] && strcmp(new_args[3], "-g") == 0 &&
          new_args[4] && strcmp(new_args[4], module) == 0 &&
          new_args[5] == NULL) {
        printf("  ✓ PASS\n");
        printf("    Result: %s %s %s %s '%s'\n",
               new_args[0], new_args[1], new_args[2], new_args[3], new_args[4]);
      } else {
        printf("  ✗ FAIL: Unexpected args layout\n");
        printf("    new_argc=%d (expected 5)\n", new_argc);
        for (int i = 0; i <= new_argc; i++) {
          printf("    [%d] = %s\n", i, new_args[i] ? new_args[i] : "(null)");
        }
        test_failed = 1;
      }
      free_new_args(new_args, new_argc, &args1);
    }
    printf("\n");
  }

  // Test 2: -g flag already exists, should prepend
  {
    printf("Test 2: -g flag already exists...\n");
    const char *argv2[] = {"nginx", "-g", "daemon off;"};
    args_t args2 = {.argc = 3, .argv = (char **)argv2};
    const char *module = "load_module /path/to/module.so;";
    int new_argc = 0;

    char **new_args = build_new_args(&args2, module, &new_argc);

    if (!new_args) {
      printf("  ✗ FAIL: build_new_args returned NULL\n\n");
      test_failed = 1;
    } else {
      // Should have: nginx -g "load_module /path/to/module.so; daemon off;"
      if (new_argc == 3 &&
          strcmp(new_args[0], "nginx") == 0 &&
          strcmp(new_args[1], "-g") == 0 &&
          strstr(new_args[2], "load_module") != NULL &&
          strstr(new_args[2], "daemon off;") != NULL &&
          new_args[3] == NULL) {
        printf("  ✓ PASS\n");
        printf("    Result: %s %s '%s'\n", new_args[0], new_args[1], new_args[2]);
      } else {
        printf("  ✗ FAIL: Unexpected args layout\n");
        printf("    new_argc=%d (expected 3)\n", new_argc);
        for (int i = 0; i <= new_argc; i++) {
          printf("    [%d] = %s\n", i, new_args[i] ? new_args[i] : "(null)");
        }
        test_failed = 1;
      }
      free_new_args(new_args, new_argc, &args2);
    }
    printf("\n");
  }

  // Test 3: -g with multiple existing directives
  {
    printf("Test 3: -g with multiple existing directives...\n");
    const char *argv3[] = {"nginx", "-c", "/etc/nginx/nginx.conf", "-g", "daemon off; worker_processes 4;"};
    args_t args3 = {.argc = 5, .argv = (char **)argv3};
    const char *module = "load_module /path/to/module.so;";
    int new_argc = 0;

    char **new_args = build_new_args(&args3, module, &new_argc);

    if (!new_args) {
      printf("  ✗ FAIL: build_new_args returned NULL\n\n");
      test_failed = 1;
    } else {
      // Should prepend to existing -g value
      if (new_argc == 5 &&
          strcmp(new_args[0], "nginx") == 0 &&
          strcmp(new_args[1], "-c") == 0 &&
          strcmp(new_args[3], "-g") == 0 &&
          strstr(new_args[4], "load_module") != NULL &&
          strstr(new_args[4], "daemon off;") != NULL &&
          strstr(new_args[4], "worker_processes") != NULL &&
          new_args[5] == NULL) {
        printf("  ✓ PASS\n");
        printf("    Result: %s %s %s %s '%s'\n",
               new_args[0], new_args[1], new_args[2], new_args[3], new_args[4]);
      } else {
        printf("  ✗ FAIL: Unexpected args layout\n");
        printf("    new_argc=%d (expected 5)\n", new_argc);
        for (int i = 0; i <= new_argc; i++) {
          printf("    [%d] = %s\n", i, new_args[i] ? new_args[i] : "(null)");
        }
        test_failed = 1;
      }
      free_new_args(new_args, new_argc, &args3);
    }
    printf("\n");
  }

  if (test_failed) {
    printf("=== Some tests failed ===\n");
    return 1;
  }

  printf("=== All tests passed! ===\n");
  return 0;
}
#endif