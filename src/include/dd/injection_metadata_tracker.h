#pragma once

/**
 * Tracks the injection outcome metadata throughout the constructor lifecycle.
 * Call the appropriate set_* function at each decision point, then call
 * send_injection_metadata() once in cleanup to emit the telemetry event.
 *
 * Functions marked "suppresses telemetry" prevent send_injection_metadata()
 * from emitting anything — matching the Go IgnoreTypeNoTelemetry behavior
 * for processes that are clearly not injection candidates (e.g. java -version).
 */

void injection_metadata_tracker_init(const char *component_version);

void set_injection_metadata_command_line(const char *command_line);
void set_injection_metadata_language(const char *language);

// libinject-level decisions
void set_injection_metadata_abort_due_to_wls(void);
void set_injection_metadata_abort_due_to_disabled(void);
void set_injection_metadata_abort_due_to_unsafe_exe(void);
void set_injection_metadata_abort_due_to_language_unknown(void);
void set_injection_metadata_success_reexec(void);
void set_injection_metadata_success(void);

// language-level decisions (from <lang>_inject / <lang>_inject_ignore)
void set_injection_metadata_abort_not_installed(void);
void set_injection_metadata_abort_already_instrumented(void);
void set_injection_metadata_abort_not_service(const char *reason);
void set_injection_metadata_abort_builtin(void);  // suppresses telemetry
void set_injection_metadata_abort_incompatible_runtime(const char *reason);
void set_injection_metadata_error_internal(const char *reason);

void send_injection_metadata(void);
