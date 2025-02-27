#include <curl/curl.h>

#include <dd/telemetry.h>

#define CURL_INITIALIZED 1
#define CURL_NOT_INITIALIZED 0

typedef struct curl_status {
  int init;
  CURL *curl_handle;
} curl_status_t;

static curl_status_t curl_status = {.init = CURL_NOT_INITIALIZED};

static int curl_init(void) {
  if (curl_status.init == CURL_INITIALIZED) {
    return 1;  // Already initialized
  }

  curl_status.curl_handle = curl_easy_init();
  if (!curl_status.curl_handle) {
    return 0;  // Initialization failed
  }

  curl_status.init = CURL_INITIALIZED;
  return 1;  // Success
}

int setup_telemetry(telemetry_config_t *config) {
    if (!curl_init()) {
        return 0;  // Failed to initialize curl
    }
    
    curl_easy_setopt(curl_status.curl_handle, CURLOPT_URL, config->agent_url);
    curl_easy_setopt(curl_status.curl_handle, CURLOPT_TIMEOUT_MS, config->timeout_ms);
    
    return 1;  // Success
}

static const char* telemetry_type_to_string(telemetry_type_t type) {
    switch (type) {
        case TELEMETRY_JSON:
            return "Content-Type: application/json";
        case TELEMETRY_STRING:
            return "Content-Type: text/plain";
        default:
            return 0;  // Invalid type
    }
}

int send_raw_telemetry(const char *data, size_t data_len, telemetry_type_t type) {
    if (curl_status.init != CURL_INITIALIZED) {
        return 0;  // Curl not initialized
    }

    // set content and content length
    curl_easy_setopt(curl_status.curl_handle, CURLOPT_POSTFIELDS, data);
    curl_easy_setopt(curl_status.curl_handle, CURLOPT_POSTFIELDSIZE, data_len);

    // set content type headers
    struct curl_slist *headers = NULL;
    const char *content_type = telemetry_type_to_string(type);
    if (content_type) {
        headers = curl_slist_append(headers, content_type);
    } else {
        // log error
    }

    // perform the request
    CURLcode res = curl_easy_perform(curl_status.curl_handle);
    if (res != CURLE_OK) {
        return 0;  // Failed to send telemetry
    }

    return 1;  // Success
}
