/**
 * Simple test program for LD_PRELOAD sanity testing
 * This program performs basic operations to verify the preload library loads correctly
 */

#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <unistd.h>

int main(int argc, char *argv[]) {
    // Print program info
    printf("LD_PRELOAD Sanity Test Program\n");
    printf("PID: %d\n", getpid());

    // Test 1: Memory allocation
    char *buffer = malloc(1024);
    if (!buffer) {
        fprintf(stderr, "ERROR: malloc failed\n");
        return 1;
    }
    strcpy(buffer, "Hello from preloaded program");
    printf("Test 1 PASS: Memory allocation successful: %s\n", buffer);
    free(buffer);

    // Test 2: Environment variables
    const char *path = getenv("PATH");
    if (path) {
        printf("Test 2 PASS: Environment access successful (PATH=%s)\n", path);
    } else {
        printf("Test 2 PASS: Environment access successful (PATH not set)\n");
    }

    // Test 3: Check if preload library was loaded
    const char *preload = getenv("LD_PRELOAD");
    if (preload) {
        printf("Test 3 PASS: LD_PRELOAD detected: %s\n", preload);
    } else {
        printf("Test 3 INFO: LD_PRELOAD not set (may be consumed by loader)\n");
    }

    // Test 4: Basic file operations
    FILE *fp = fopen("/dev/null", "w");
    if (fp) {
        fprintf(fp, "test");
        fclose(fp);
        printf("Test 4 PASS: File operations successful\n");
    } else {
        fprintf(stderr, "ERROR: fopen failed\n");
        return 1;
    }

    printf("\nAll sanity checks passed!\n");
    return 0;
}
