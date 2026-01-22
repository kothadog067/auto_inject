#include <stdio.h>
#include <stdlib.h>
#include <string.h>

int main(int argc, char **argv) {
    FILE *fp;
    char buffer[4096];
    unsigned long stack_start;

    // Open /proc/self/stat
    fp = fopen("/proc/self/stat", "r");
    if (!fp) {
        perror("Failed to open /proc/self/stat");
        return 1;
    }

    // Read the entire line
    if (fgets(buffer, sizeof(buffer), fp) == NULL) {
        perror("Failed to read /proc/self/stat");
        fclose(fp);
        return 1;
    }
    fclose(fp);

    // Parse to get field 28 (startstack)
    // The comm field (field 2) can contain spaces and is in parentheses
    // So we find the last ')' and start counting from there
    char *p = strrchr(buffer, ')');
    if (!p) {
        fprintf(stderr, "Failed to parse /proc/self/stat\n");
        return 1;
    }
    p += 2; // Skip ") "

    // Count fields from field 3 to field 28 (need to skip 25 fields)
    for (int i = 3; i < 28; i++) {
        p = strchr(p, ' ');
        if (!p) {
            fprintf(stderr, "Failed to find field %d\n", i);
            return 1;
        }
        p++; // Move past the space
    }

    // Read field 28 (startstack)
    sscanf(p, "%lu", &stack_start);

    printf("Stack start address: 0x%lx\n\n", stack_start);

    // The stack layout at program start is:
    // [stack_start]     -> argc
    // [stack_start+8]   -> argv[0] pointer
    // ...
    // [stack_start+8*n] -> argv[argc-1] pointer
    // [stack_start+8*n] -> NULL (end of argv)
    // [next]            -> envp[0] pointer
    // ...
    // [next]            -> NULL (end of envp)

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
