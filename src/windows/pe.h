#pragma once

#include <windows.h>

#include <stdbool.h>
#include <stdint.h>

/**
 * @brief Represents a parsed Portable Executable (PE) image.
 *
 * The PE structure stores essential pointers required to inspect and operate on a loaded Portable
 * Executable (PE) module.
 *
 * @note
 *     The pointers stored in this structure reference memory owned by the module. They become
 *     invalid if the module is unloaded.
 */
typedef struct {
  // Handle to the loaded module (base address of the image).
  HMODULE module;
  // Pointer to the IMAGE_DOS_HEADER located at the beginning of the module image.
  PIMAGE_DOS_HEADER dos_header;
  // Pointer to the IMAGE_NT_HEADERS structure, resolved from the DOS header (via e_lfanew offset).
  PIMAGE_NT_HEADERS nt_headers;
} PE;

/**
 * @brief Initializes a PE structure with the current process image.
 *
 * This function attempts to initialize the provided PE structure so that it
 * represents the Portable Executable (PE) image of the currently running
 * process.
 *
 * On success, the PE structure will contain metadata and state associated
 * with the current process image.
 *
 * @param pe Pointer to a PE structure to be initialized.

 * @return `true` if the PE structure was successfully set to represent the current process.
 *         `false` if the operation failed.
 *
 */
bool pe_current_process(PE *pe);

/**
 * @brief Finds a section in a PE image by name.
 *
 * This function searches (case-insensitive) the provided PE structure for a section
 * whose name matches the specified section name.
 *
 * @param pe A valid, initialized PE structure representing a loaded
 *           Portable Executable image.
 *
 * @param section_name Null-terminated string containing the name of the section
 *                     to locate (e.g., ".text", ".data", ".rdata").
 *
 * @return Pointer to the `IMAGE_SECTION_HEADER` corresponding to the
 *         requested section if found. `NULL` if the section does not exist or if the PE structure
 *         is invalid.
 */
PIMAGE_SECTION_HEADER pe_find_section(PE pe, const char *section_name);

/**
 * @brief Returns the base address of the PE image.
 *
 * This function retrieves the base memory address of the module
 * associated with the given PE structure.
 *
 * @param pe A valid, initialized PE structure.
 *
 * @return Pointer to the base address of the PE image.
 *        `NULL` if the PE structure does not reference a valid module.
 */
static inline BYTE *pe_addr(PE pe) {
  return (BYTE *)pe.module;
}
