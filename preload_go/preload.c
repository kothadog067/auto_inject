#include "_cgo_export.h"
#define _GNU_SOURCE
#include <unistd.h>
#include <dlfcn.h>
#include <stdio.h>
#include <string.h>
#include <ctype.h>
#include <stdlib.h>

typedef ssize_t (*execve_func_t)(const char* filename, char* const argv[], char* const envp[]);
static execve_func_t old_execve = NULL;

int arr_len(char* const arr[]) {
    int arr_len = 0;
    for (int i = 0;arr[i] != NULL;i++) {
        arr_len++;
    }
    return arr_len;
}

int execve(const char* filename, char* const argv[], char* const envp[]) {
    printf("in execve\n");
	int result = my_execve((char*)filename, (char**)argv, arr_len(argv), (char**)envp, arr_len(envp));
	return result;
}

