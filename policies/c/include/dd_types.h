#pragma once

/**
 * @brief These are flatbuffers helpers as advised by the flatbuffers documentation.
 */

/**
 * @brief Translates an enum value to a new namespace.
 * 
 */
#define TRANSLATE_RENAME_ENUM(orig, new, ns) new = ns##_##orig
#define TRANSLATE_ENUM(name, ns) TRANSLATE_RENAME_ENUM(name, name, ns)

#undef ns
/**
 * @brief A namespace wrapper for flatbuffers types.
 * 
 */
#define ns(x) FLATBUFFERS_WRAP_NAMESPACE(dd_wls, x)
