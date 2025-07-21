
#include <action.h>
#include <eval_ctx.h>
#include <dd_types.h>
#include <error_codes.h>
#include <policy.h>

#include <stdarg.h>
#include <stdio.h>

ns(Policy_vec_t) get_policies(uint8_t *buffer) {
  if (!buffer) {
    // errlog
    return NULL;
  }
  ns(Policies_table_t) policies_root = ns(Policies_as_root)(buffer);
  ns(Policy_vec_t) policies = ns(Policies_policies)(policies_root);
  if (!policies) {
    // errlog
    return NULL;
  }

  return policies;
}
