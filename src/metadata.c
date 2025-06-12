#include <dd/log.h>
#include <dd/memfd.h>
#include <dd/runtime.h>

#include <mjson.h>

void record_metadata() {
  char content[256];
  int content_len = mjson_snprintf(
      content, sizeof(content),
      "{\n"
      "    \"runtime_id\": %Q,\n"
      "    \"language_name\": %Q,\n"
      "    \"language_version\": %Q\n"
      "}\n",
      runtime_id(), runtime_language_name(), runtime_language_version()
  );

  if (content_len < 0 || (size_t)content_len >= sizeof(content)) {
    DD_LOG_DEBUG("failed to format metadata content");
    return;
  }

  if (write_data_to_memfd(MEMFD_METADATA_FILENAME, content) < 0) {
    DD_LOG_WARNING("failed to write metadata to memfd");
  } else {
    DD_LOG_DEBUG("wrote metadata to memfd file");
  }

  // For historical reasons, we also write the language name to a separate memfd file.
  if (strlen(runtime_language_name()) > 0 &&
      write_data_to_memfd(MEMFD_LANGUAGE_DETECT_FILENAME, runtime_language_name()) < 0) {
    DD_LOG_WARNING("failed to write language to memfd");
  } else {
    DD_LOG_DEBUG("wrote language to memfd file");
  }
}