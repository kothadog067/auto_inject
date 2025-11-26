#include <dd/workload_selection.h>

const char *wls_get_rc_orgwide_policies_path(void) {
  return "/etc/datadog-agent/managed/rc-orgwide-wls-policy.bin";
}

const char *wls_get_rc_targeted_policies_path(void) {
  return "/etc/datadog-agent/managed/rc-targeted-wls-policy.bin";
}

const char *wls_get_user_policies_path(void) {
  return "/etc/datadog-agent/user-wls-policy.bin";
}
