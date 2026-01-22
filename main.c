#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <pthread.h>

int get_stack_start_from_proc(unsigned long *stack_start) {
    FILE *fp;
    char buffer[4096];

    fp = fopen("/proc/self/stat", "r");
    if (!fp) {
        perror("Failed to open /proc/self/stat");
        return -1;
    }

    if (fgets(buffer, sizeof(buffer), fp) == NULL) {
        perror("Failed to read /proc/self/stat");
        fclose(fp);
        return -1;
    }
    fclose(fp);

    // Format: pid (comm) state ppid pgrp session tty_nr tpgid flags minflt cminflt majflt cmajflt
    //         utime stime cutime cstime priority nice num_threads itrealvalue starttime vsize rss
    //         rsslim startcode endcode startstack
    if (sscanf(buffer, "%*d (%*[^)]) %*c %*d %*d %*d %*d %*d %*u %*u %*u %*u %*u %*u %*u %*d %*d %*d %*d %*d %*d %*d %*u %*d %*u %*u %*u %lu",
               stack_start) != 1) {
        fprintf(stderr, "Failed to parse /proc/self/stat\n");
        return -1;
    }

    printf("Method 1 - Stack start address from /proc/self/stat: 0x%lx\n", *stack_start);
    return 0;
}

int get_stack_info_from_pthread(unsigned long *stack_top, void **stack_base, size_t *stack_size) {
    pthread_attr_t attr;
    void *stackaddr;
    size_t stacksize;

    if (pthread_getattr_np(pthread_self(), &attr) != 0) {
        perror("Failed to get thread attributes");
        return -1;
    }

    if (pthread_attr_getstack(&attr, &stackaddr, &stacksize) != 0) {
        perror("Failed to get stack attributes");
        pthread_attr_destroy(&attr);
        return -1;
    }

    printf("Method 2 - Stack base address from pthread: 0x%lx\n", (unsigned long)stackaddr);
    printf("Method 2 - Stack size from pthread: %zu bytes\n", stacksize);

    // Stack grows downward, so the initial stack data (argc, argv, env) is at the top
    *stack_top = (unsigned long)stackaddr + stacksize;
    *stack_base = stackaddr;
    *stack_size = stacksize;

    printf("Method 2 - Stack top address (calculated): 0x%lx\n", *stack_top);

    pthread_attr_destroy(&attr);
    return 0;
}

void print_env_from_stack(unsigned long stack_start) {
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
}

int main(int argc, char **argv) {
    unsigned long stack_start;
    unsigned long stack_top;
    void *stack_base;
    size_t stack_size;

    if (get_stack_start_from_proc(&stack_start) != 0) {
        return 1;
    }

    if (get_stack_info_from_pthread(&stack_top, &stack_base, &stack_size) != 0) {
        return 1;
    }

    // Compare the two methods
    printf("\nComparison:\n");
    printf("Method 1 (proc stat): 0x%lx\n", stack_start);
    printf("Method 2 (pthread top): 0x%lx\n", stack_top);
    printf("Difference: %ld bytes\n\n", (long)stack_top - (long)stack_start);

    print_env_from_stack(stack_start);

    return 0;
}
