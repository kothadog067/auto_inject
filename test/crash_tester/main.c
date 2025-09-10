#define _GNU_SOURCE
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <signal.h>
#include <stdbool.h>
#include <sys/types.h>

// Simple handler
void signal_handler(int signum) {
    printf("Signal %d received (simple)\n", signum);
    fflush(stdout);
    signal(signum, SIG_DFL);
    raise(signum);
}

// Extended handler with siginfo_t
void signal_handler_extended(int signum, siginfo_t *info, void *context) {
    printf("Signal %d received (extended)\n", signum);
    fflush(stdout);
    signal(signum, SIG_DFL);
    raise(signum);
}

void install_signal_handlers(bool extended) {
    struct sigaction sa;

    sigemptyset(&sa.sa_mask);

    if (extended) {
        sa.sa_sigaction = signal_handler_extended;
        sa.sa_flags = SA_SIGINFO | SA_RESTART;
    } else {
        sa.sa_handler = signal_handler;
        sa.sa_flags = SA_RESTART;
    }

    sigaction(SIGSEGV, &sa, NULL);
    sigaction(SIGABRT, &sa, NULL);
    sigaction(SIGBUS,  &sa, NULL);
}

void trigger_segv() {
    int *ptr = NULL;
    *ptr = 42;
}

void trigger_abrt() {
    abort();
}

int main(int argc, char *argv[]) {
    if (argc != 3) {
        fprintf(stderr, "Usage: %s <SIGSEGV|SIGABRT> <simple|extended|none>\n", argv[0]);
        return 1;
    }

    if (strcmp(argv[2], "simple") == 0) {
        install_signal_handlers(false);
    } else if (strcmp(argv[2], "extended") == 0) {
        install_signal_handlers(true);
    } else if (strcmp(argv[2], "none") == 0) {
        // do nothing
    } else {
        fprintf(stderr, "Unknown handler type: %s\n", argv[2]);
        return 1;
    }

    printf("crash_tester signal handlers installed\n");
    fflush(stdout);


    if (strcmp(argv[1], "SIGSEGV") == 0) {
        trigger_segv();
    } else if (strcmp(argv[1], "SIGABRT") == 0) {
        trigger_abrt();
    } else {
        fprintf(stderr, "Unknown signal: %s\n", argv[1]);
        return 1;
    }

    return 0;
}
