#pragma once

// !IMPORTANT! this dictates the PRIORITY! !IMPORTANT!
#define WLS_POLICY_PRIORITIES(X)                                                                   \
  X(WLS_POLICY_PRIORITY_UNSET)                                                                     \
  X(WLS_HARDCODED_POLICIES)                                                                        \
  X(WLS_LANGUAGE_REQUIREMENTS)                                                                     \
  X(WLS_USER_BREAKGLASS_POLICIES)                                                                  \
  X(WLS_RC_ORGWIDE_POLICIES)                                                                       \
  X(WLS_RC_TARGETED_POLICIES)

// Generate the enum from the list
typedef enum wls_policies_priority {
#define X(name) name,
  WLS_POLICY_PRIORITIES(X)
#undef X
      WLS_MAX_POLICIES_PRIORITY
} wls_policies_priority;

// Generate the string table from the same list
static inline const char *wls_policy_priority_to_string(wls_policies_priority p) {
  static const char *const names[] = {
#define X(name) #name,
      WLS_POLICY_PRIORITIES(X)
#undef X
  };
  return (p >= 0 && p < WLS_MAX_POLICIES_PRIORITY) ? names[p] : "WLS_POLICY_PRIORITY_UNKNOWN";
}
