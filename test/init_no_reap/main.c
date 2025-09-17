#include <unistd.h>
#include <stdlib.h>
#include <stdio.h>
#include <sys/types.h>
#include <sys/wait.h>

// PID 1 stub: just fork/exec the given command and never reap.
// All exited children will stay as zombies until the stub itself exits.
int main(int argc, char **argv) {
    if (argc < 2) {
        fprintf(stderr, "Usage: %s <command> [args...]\n", argv[0]);
        _exit(1);
    }

    pid_t pid = fork();
    if (pid < 0) {
        perror("fork");
        _exit(1);
    }
    if (pid == 0) {
        // Child: replace with requested command
        execvp(argv[1], &argv[1]);
        perror("execvp");
        _exit(127);
    }

    waitpid(pid, NULL, 0);
}
