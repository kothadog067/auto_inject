
#include <action.h>
#include <dd_types.h>
#include <error_codes.h>
#include <eval_ctx.h>
#include <policy.h>

#include <stdio.h>

dd_ns(Policy_vec_t) get_policies(const uint8_t *buffer) {
  if (!buffer) {
    // errlog
    return NULL;
  }

  dd_ns(Policies_table_t) policies_root = dd_ns(Policies_as_root)(buffer);
  if (!policies_root) {
    // errlog
    return NULL;
  }

  dd_ns(Policy_vec_t) policies = dd_ns(Policies_policies)(policies_root);
  if (!policies) {
    // errlog
    return NULL;
  }

  return policies;
}
