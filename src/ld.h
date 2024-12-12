#pragma once

const char interp_section[] __attribute__((section(".interp"))) = DD_LD_PATH;


#ifndef DD_START
    #define DD_START "_dd_start"
#endif

// https://github.com/bminor/musl/blob/master/arch/x86_64/crt_arch.h
__asm__(
".text \n"
".global " DD_START " \n"
DD_START ": \n"
"	xor %rbp,%rbp \n"
"	mov %rsp,%rdi \n"
".weak _DYNAMIC \n"
".hidden _DYNAMIC \n"
"	lea _DYNAMIC(%rip),%rsi \n"
"	andq $-16,%rsp \n"
"	call _dd_entry \n"
);
