#define _GNU_SOURCE

#include <dlfcn.h>
#include <elf.h>
#include <link.h>
#include <stdlib.h>
#include <stdio.h>
#include "mock_dl_iterate_phdr.h"

typedef int (*dl_iterate_phdr_t)(
    typeof(int (struct dl_phdr_info *info, size_t size, void *data)) *callback, void *data
);

static dl_iterate_phdr_t real_dl_iterate;
void *mocked_buffer = NULL;
size_t mocked_buffer_len = 0;

void start_mock_dl_iterate_phdr(void* buffer, size_t buffer_len) {
    if (buffer) {
        mocked_buffer = buffer;
        mocked_buffer_len = buffer_len;
    }
}

void stop_mock_dl_iterate_phdr(void) {
    mocked_buffer = NULL;
    mocked_buffer_len = 0;
}

struct dl_phdr_info *gen_dl_phdr_info(void) {
    struct dl_phdr_info* info = (struct dl_phdr_info*) malloc(sizeof(struct dl_phdr_info));
    if (!info) {
        fprintf(stderr, "ERROR! failed to allocate memory for dl_phdr_info!\n");
        exit(1);
    }

    // makes it easier to set the address for the buffer
    info->dlpi_addr = 0;

    // only one section
    info->dlpi_phnum = 1;
    ElfW(Phdr)* phdr = (ElfW(Phdr)*) malloc(sizeof(ElfW(Phdr)));

    phdr->p_filesz = mocked_buffer_len;
    phdr->p_vaddr = (ElfW(Addr)) mocked_buffer;
    phdr->p_flags = PF_R;
    phdr->p_type = PT_LOAD;
    info->dlpi_phdr = phdr;

    if (!info->dlpi_phdr) {
        fprintf(stderr, "ERROR! failed to allocate memory for ElfW(Phdr)!\n");
        exit(1);
    }

    
    info->dlpi_addr = 0;

    return info;

}

int dl_iterate_phdr(typeof(int (struct dl_phdr_info *info, size_t size, void *data)) *callback, void *data) {

    if (mocked_buffer) {
        printf("MOCKED gen_dl_phdr_info!\n");
        // use mocked path
        struct dl_phdr_info* info = gen_dl_phdr_info();
        if (!info) {
            fprintf(stderr, "gen_dl_phdr_info, aborting!\n");
            return 0;
        }

        int res = callback(info, 0, data);
        // don't forget, we don't want to leak memory ;)
        free((void *)info->dlpi_phdr);
        free(info);
        return res;
    } else {
        if (!real_dl_iterate) {
            void *sym = dlsym(RTLD_NEXT, "dl_iterate_phdr");
            if (!sym) {
                fprintf(stderr, "dlsym(dl_iterate_phdr) failed: %s\n", dlerror());
                return 0;
            }

            /* Avoid direct cast from void* to function pointer (pedantic). */
            *(void **)(&real_dl_iterate) = sym;
        }

        return real_dl_iterate(callback, data);

    }
}

