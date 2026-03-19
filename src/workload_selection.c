#include <stdbool.h>
#include <stdio.h>

#include <dd/log.h>
#include <dd/policies/policies.h>
#include <dd/telemetry.h>
#include <dd/workload_selection.h>

// HARDCODED WORKLOAD SELECTION POLICIES
// include hardcoded policies (auto generated file)
#include "workload_selection.h"
#include "workload_selection_actions.h"
#include "workload_selection_hardcoded.h"

#ifdef _WIN32
#define AGENT_ROOT "C:/ProgramData/Datadog"
#else
#define AGENT_ROOT "/etc/datadog-agent"
#endif

typedef struct policies_buffer {
  const char *description;
  uint8_t *buffer;
  size_t buffer_len;
  bool need_freeing;
} policies_buffer;

// this array contains all the policies buffer,
// !IMPORTANT! it also dictates the PRIORITY! !IMPORTANT!
static policies_buffer policies_buffer_order[WLS_MAX_POLICIES_PRIORITY];

void populate_buffer(
    policies_buffer *buffer,
    const uint8_t *buffer_src,
    size_t buffer_len,
    const char *description,
    bool free
) {
  if (!buffer) {
    DD_LOG_DEBUG("policies buffer is not initialized! (buffer description: '%s')", description);
    return;
  }
  buffer->buffer = (uint8_t *)buffer_src;
  buffer->buffer_len = buffer_len;
  buffer->description = description;
  buffer->need_freeing = free;
}

void populate_buffer_with_policy_file(
    const char *path,
    policies_buffer *policy_buffer,
    const char *description
) {
  FILE *file = fopen(path, "rb");

  if (!file) {
    DD_LOG_DEBUG("Could not find\\open %s", path);
    goto failed_read;
  }

  // get file size
  fseek(file, 0, SEEK_END);
  long file_len = ftell(file);
  if (file_len <= 0) {
    DD_LOG_DEBUG("An error occured while trying to assess the length of '%s', aborting!", path);
    goto failed_read;
  }

  uint8_t *buffer = malloc((size_t)file_len);
  if (!buffer) {
    DD_LOG_DEBUG("Could not allocate memory for '%s' policies!", path);
    goto failed_read;
  }

  // earlier we seeked to the end of the file, now we need to rewind.
  fseek(file, 0, SEEK_SET);
  size_t bytes_read = fread(buffer, 1, (size_t)file_len, file);
  fclose(file);

  if (bytes_read != (size_t)file_len) {
    DD_LOG_DEBUG("Failed to read '%s', aborting!", path);
    // no need to free here, we'll free in the teardown.
    goto failed_read;
  }

  DD_LOG_DEBUG(
      "Succesfully loaded policy: '%s' from '%s' [size: %zu]", description, path, bytes_read
  );

  populate_buffer(policy_buffer, buffer, (size_t)file_len, description, true);
  return;

failed_read:
  populate_buffer(policy_buffer, NULL, 0, NULL, false);
}

void wls_set_requirement_policy(const char *path) {
  if (!path) {
    return;
  }
  populate_buffer_with_policy_file(
      path, &policies_buffer_order[WLS_LANGUAGE_REQUIREMENTS], "requirements.bin from SDK policies"
  );
}

void evaluate_workload_selection(void) {
  // we want to make sure we evaluate in a clean state
  wls_actions_reset();

  // [re]evaluate all the policies by order (priority)
  for (wls_policies_priority ix = WLS_HARDCODED_POLICIES; ix < WLS_MAX_POLICIES_PRIORITY; ix++) {
    if (!policies_buffer_order[ix].buffer || policies_buffer_order[ix].buffer_len == 0) {
      continue;
    }
    DD_LOG_DEBUG("Evaluating '%s'", wls_policy_priority_to_string(ix));
    wls_action_set_current_policy_priority(ix);
    plcs_errors res = plcs_evaluate_buffer(
        policies_buffer_order[ix].buffer, policies_buffer_order[ix].buffer_len
    );
    if (res != PLCS_ESUCCESS) {
      DD_LOG_INFO("res: '%d', description: '%s'", res, policies_buffer_order[ix].description);
    }
  }
}

bool wls_allow_injection(bool final) {
  // this will trigger another FULL evaluation of all the policies.
  // TODO: make this more efficient, cache values and evaluation result.
  evaluate_workload_selection();
  bool res = wls_action_injection_state(final);
  if (final) {
    DD_LOG_DEBUG("Workload selection final evaluation!");
  }
  if (res) {
    DD_LOG_DEBUG("Workload selection allowed injection: continuing");
  } else {
    DD_LOG_DEBUG("Workload selection denied injection");
    // TODO: dd-requirements-converter in dd-policy-engine should have the policy description be the
    // deny rule instead of just "requirements" so we can send the rule in the telemetry.
    TELEMETRY_INCR("inject.skip", "reason:workload_selection_denied");
  }
  return res;
}

bool workload_selection_init(void) {
  // files to load (order doesnt matter as this will just populate the buffer, order is set in the
  // array 'policies_buffer_order')
  populate_buffer_with_policy_file(
      wls_get_rc_orgwide_policies_path(AGENT_ROOT), &policies_buffer_order[WLS_RC_ORGWIDE_POLICIES],
      "Remote Config, Organization wide policies."
  );

  populate_buffer_with_policy_file(
      wls_get_user_policies_path(AGENT_ROOT), &policies_buffer_order[WLS_USER_BREAKGLASS_POLICIES],
      "User provided 'break-the-glass' override policy."
  );

  populate_buffer_with_policy_file(
      wls_get_rc_targeted_policies_path(AGENT_ROOT),
      &policies_buffer_order[WLS_RC_TARGETED_POLICIES], "Remote Config targeted policies."
  );

  populate_buffer(
      &policies_buffer_order[WLS_HARDCODED_POLICIES], hardcoded_policies, hardcoded_policies_len,
      "Hardcoded allow/deny list.", false
  );

  // setup actions
  wls_actions_init();

  DD_LOG_DEBUG("Workload Selection initialized");
  return true;
}

bool workload_selection_teardown(void) {
  // free all freeable buffers

  for (wls_policies_priority ix = WLS_HARDCODED_POLICIES; ix < WLS_MAX_POLICIES_PRIORITY; ix++) {
    if (policies_buffer_order[ix].need_freeing) {
      free(policies_buffer_order[ix].buffer);
      policies_buffer_order[ix].buffer = 0;
      policies_buffer_order[ix].buffer_len = 0;
      policies_buffer_order[ix].need_freeing = false;
    }
  }

  DD_LOG_DEBUG("workload selection teardown done!");

  return true;
}
