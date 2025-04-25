// need to add copyright header!

#include <curl/curl.h>
#include <dd/configuration.h>
#include <dd/log.h>
#include <stdlib.h>
#include <string.h>
#include <sys/time.h>

#include "http_client.h"

static size_t telemetry_curl_write_callback(char *ptr, size_t size, size_t nmemb, void *userdata) {
  (void)(ptr);
  (void)(userdata);
  return size * nmemb;
}

dd_http_client *http_client_new(const char *url_str, long connect_timeout_ms, long timeout_ms) {
  http_client_t *client = calloc(1, sizeof(http_client_t));
  if (!client) {
    return NULL;
  }

  client->curl = curl_easy_init();
  if (!client->curl) {
    debug_println("failed to init curl handle");
    goto error;
  }

  client->base_url = curl_url();
  if (!client->base_url) {
    debug_println("failed to init curl URL");
    goto error;
  }

  if (strncmp(url_str, "unix://", sizeof("unix://") - 1) == 0) {
    if (curl_url_set(client->base_url, CURLUPART_URL, "http://UDS", 0) != CURLUE_OK) {
      debug_println("failed to set URL using '%s'", url_str);
      goto error;
    }
    curl_easy_setopt(client->curl, CURLOPT_UNIX_SOCKET_PATH, url_str + sizeof("unix://") - 1);
    debug_println("using UDS path '%s'", url_str + sizeof("unix://") - 1);
  } else if (strncmp(url_str, "http://", sizeof("http://") - 1) == 0 ||
             strncmp(url_str, "https://", sizeof("https://") - 1) == 0) {
    if (curl_url_set(client->base_url, CURLUPART_URL, url_str, 0) != CURLUE_OK) {
      debug_println("failed to set URL using '%s'", url_str);
      goto error;
    }
  } else {
    debug_println("invalid URL '%s'", url_str);
    goto error;
  }

  curl_easy_setopt(client->curl, CURLOPT_WRITEFUNCTION, telemetry_curl_write_callback);
  curl_easy_setopt(client->curl, CURLOPT_CONNECTTIMEOUT_MS, connect_timeout_ms);
  curl_easy_setopt(client->curl, CURLOPT_TIMEOUT_MS, timeout_ms);

  return (dd_http_client *)client;

error:
  http_client_release((dd_http_client *)client);
  return NULL;
}

void http_client_release(dd_http_client *client) {
  if (CLIENT(client)->base_url) {
    curl_url_cleanup(CLIENT(client)->base_url);
    CLIENT(client)->base_url = NULL;
  }
  if (CLIENT(client)->curl) {
    curl_easy_cleanup(CLIENT(client)->curl);
    CLIENT(client)->curl = NULL;
  }
  free(client);
}

int http_client_send(
    ctx_t *ctx,
    dd_http_client *client,
    dd_http_client_request *request,
    dd_http_client_response *response
) {
  CURL *curl = CLIENT(client)->curl;
  CURLU *url = CLIENT(client)->base_url;

  curl_url_set(url, CURLUPART_PATH, request->path, 0);
  curl_easy_setopt(curl, CURLOPT_CURLU, url);

  if (config_log_level() == LOG_DEBUG && (config_log_sinks() & LOG_SINK_STDERR)) {
    char *url_str;
    if (curl_url_get(url, CURLUPART_URL, &url_str, 0) == CURLUE_OK) {
      debug_println("sending request to '%s'", url_str);
      curl_free(url_str);
    }
  }

  curl_easy_setopt(curl, CURLOPT_POSTFIELDS, request->content);
  curl_easy_setopt(curl, CURLOPT_CUSTOMREQUEST, request->method);

  struct curl_slist *headers = NULL;
  if (request->headers) {
    for (int i = 0; request->headers[i] != NULL; i++) {
      headers = curl_slist_append(headers, request->headers[i]);
    }
    curl_easy_setopt(curl, CURLOPT_HTTPHEADER, headers);
  }

  CURLcode res = curl_easy_perform(curl);
  if (res == CURLE_OK) {
    curl_easy_getinfo(curl, CURLINFO_RESPONSE_CODE, &response->status_code);
  }

  if (headers) {
    curl_slist_free_all(headers);
  }

  if (res != CURLE_OK) {
    ctx_set_error(ctx, curl_easy_strerror(res));
    return 0;
  }

  return 1;
}
