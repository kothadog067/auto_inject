#include <stdio.h>
#include <stdlib.h>
#include <string.h>

int main(int argc, char **argv) {
    FILE *fp;
    char buffer[4096];
    unsigned long stack_start;

    fp = fopen("/proc/self/stat", "r");
    if (!fp) {
        perror("Failed to open /proc/self/stat");
        return 1;
    }

    if (fgets(buffer, sizeof(buffer), fp) == NULL) {
        perror("Failed to read /proc/self/stat");
        fclose(fp);
        return 1;
    }
    fclose(fp);

    // Format: pid (comm) state ppid pgrp session tty_nr tpgid flags minflt cminflt majflt cmajflt
    //         utime stime cutime cstime priority nice num_threads itrealvalue starttime vsize rss
    //         rsslim startcode endcode startstack
    if (sscanf(buffer, "%*d (%*[^)]) %*c %*d %*d %*d %*d %*d %*u %*u %*u %*u %*u %*u %*u %*d %*d %*d %*d %*d %*d %*d %*u %*d %*u %*u %*u %lu",
               &stack_start) != 1) {
        fprintf(stderr, "Failed to parse /proc/self/stat\n");
        return 1;
    }

    printf("Stack start address: 0x%lx\n\n", stack_start);

    unsigned long *stack_ptr = (unsigned long *)stack_start;

    // First entry is argc
    unsigned long arg_count = *stack_ptr;
    printf("argc from stack: %lu\n", arg_count);
    stack_ptr++;

    // Skip past argv entries (argc pointers + 1 NULL terminator)
    for (unsigned long i = 0; i <= arg_count; i++) {
        stack_ptr++;
    }

    // Now we're at the environment variables
    printf("\nEnvironment variables from stack:\n");
    printf("=====================================\n");
    while (*stack_ptr != 0) {
        char *env_str = (char *)(*stack_ptr);
        printf("%s\n", env_str);
        stack_ptr++;
    }

    return 0;
}
