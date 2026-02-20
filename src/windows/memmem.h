/*
 * Code extracted from MUSL: <https://git.musl-libc.org/cgit/musl/tree/src/string/memmem.c>
 *
 * Copyright © 2005-2020 Rich Felker, et al.
 *
 * Permission is hereby granted, free of charge, to any person obtaining a copy of this software and
 * associated documentation files (the "Software"), to deal in the Software without restriction,
 * including without limitation the rights to use, copy, modify, merge, publish, distribute,
 * sublicense, and/or sell copies of the Software, and to permit persons to whom the Software is
 * furnished to do so, subject to the following conditions: The above copyright notice and this
 * permission notice shall be included in all copies or substantial portions of the Software.
 *
 * THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR IMPLIED, INCLUDING BUT
 * NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY, FITNESS FOR A PARTICULAR PURPOSE AND
 * NONINFRINGEMENT. IN NO EVENT SHALL THE AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM,
 * DAMAGES OR OTHER LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
 * OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE SOFTWARE.
 */
#pragma once

#include <stddef.h>

/**
 * @brief Locate a byte substring within a block of memory
 *
 * Searches for the first occurrence of the byte sequence `needle`
 * within the memory block `haystack`. Unlike strstr(), this function
 * operates on arbitrary binary data and does not stop at null bytes.
 *
 * @param haystack      Pointer to the memory block to be searched.
 * @param haystack_len  Number of bytes in the haystack memory block.
 * @param needle        Pointer to the byte sequence to search for.
 * @param needle_len    Number of bytes in the needle sequence.
 *
 * @return Returns a pointer to the first occurrence of the needle
 *         within haystack. Returns NULL if the needle is not found.
 */
void *memmem(const void *haystack, size_t haystack_len, const void *needle, size_t needle_len);
