#include <dd/languages.h>
#include <dd/log.h>
#include <dd/memfd.h>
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
      "    \"language_version\": %Q\n"
      "}\n",
      get_runtime_id(), language_name(), language_version()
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
