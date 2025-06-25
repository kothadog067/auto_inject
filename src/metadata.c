#include <dd/inject.h>
#include <dd/languages.h>
#include <dd/log.h>
#include <dd/memfd.h>
#include <dd/metadata.h>
#include <dd/platform.h>
#include <dd/runtime_id.h>

#include <mjson.h>

void record_memfd_info() {
  // Legacy memfd file containing only the language name
  if (write_data_to_memfd(MEMFD_LANGUAGE_DETECT_FILENAME, language_name()) < 0) {
    DD_LOG_WARNING("failed to write language to memfd");
  } else {
    DD_LOG_DEBUG("wrote language to memfd file");
  }

  // New memfd file encoded in json
  char content[256];
  int content_len = mjson_snprintf(
      content, sizeof(content),
      "{\n"
      "    \"runtime_id\": %Q,\n"
      "    \"language_name\": %Q,\n"
      "    \"language_version\": %Q,\n"
      "    \"command_line\": %Q\n"
      "}\n",
      get_runtime_id(), language_name(), language_version(), platform_command_line()
  );

  if (content_len < 0 || (size_t)content_len >= sizeof(content)) {
    DD_LOG_DEBUG("failed to format metadata content");
    return;
  }

  if (write_data_to_memfd(MEMFD_METADATA_FILENAME, content) < 0) {
    DD_LOG_DEBUG("failed to write metadata to memfd");
    return;
  }
}

injection_metadata_t *create_injection_metadata(
    injection_result_t inject_result,
    injection_result_class_t result_class,
    const char *result_reason
) {
  injection_metadata_t *metadata = (injection_metadata_t *)calloc(1, sizeof(injection_metadata_t));
  if (!metadata) {
    DD_LOG_ERROR("failed to allocate memory for injection_metadata_t");
    return NULL;
  }

  snprintf(metadata->component, sizeof(metadata->component), "%s", INJECTOR_COMPONENT);
  snprintf(metadata->component_version, sizeof(metadata->component_version), "%s", INJECT_VERSION);
  metadata->result = inject_result;
  snprintf(
      metadata->result_reason, sizeof(metadata->result_reason), "%s",
      result_reason ? result_reason : ""
  );
  metadata->result_class = result_class;
  snprintf(metadata->runtime_id, sizeof(metadata->runtime_id), "%s", get_runtime_id());
  snprintf(metadata->command_line, sizeof(metadata->command_line), "%s", platform_command_line());
  metadata->timestamp_millis = time(NULL) * 1000;
  metadata->create_time_millis = platform_create_time_millis();
  snprintf(metadata->language, sizeof(metadata->language), "%s", language_name());

  return metadata;
}

void submit_injection_metadata(injection_metadata_t *metadata) {
  if (!metadata) {
    DD_LOG_ERROR("cannot submit injection metadata, metadata is NULL");
    return;
  }

  char content[512];
  int content_len = mjson_snprintf(
      content, sizeof(content),
      "{\n"
      "    \"component\": %Q,\n"
      "    \"component_version\": %Q,\n"
      "    \"result\": %d,\n"
      "    \"result_reason\": %Q,\n"
      "    \"result_class\": %d,\n"
      "    \"runtime_id\": %Q,\n"
      "    \"command_line\": %Q,\n"
      "    \"timestamp_millis\": %ld,\n"
      "    \"create_time_millis\": %ld,\n"
      "    \"language\": %Q\n"
      "}\n",
      metadata->component, metadata->component_version, metadata->result, metadata->result_reason,
      metadata->result_class, metadata->runtime_id, metadata->command_line,
      metadata->timestamp_millis, metadata->create_time_millis, metadata->language
  );

  if (content_len < 0 || (size_t)content_len >= sizeof(content)) {
    DD_LOG_DEBUG("failed to format injection metadata content");
    return;
  }

  // write file to /tmp/dd_inject_metadata
  char tmp_path[64];
  snprintf(tmp_path, sizeof(tmp_path), "/tmp/dd_inject_metadata_%d", getpid());
  FILE *f = fopen(tmp_path, "w");
  if (!f) {
    DD_LOG_ERROR("failed to open %s for writing", tmp_path);
    return;
  }
  size_t written = fwrite(content, 1, (size_t)content_len, f);
  if (written != (size_t)content_len) {
    DD_LOG_ERROR("failed to write complete metadata to %s", tmp_path);
  }
  fclose(f);
}