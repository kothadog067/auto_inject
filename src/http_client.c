// need to add copyright header!

#include <curl/curl.h>
#include <stdlib.h>
#include <sys/time.h>

#include "http_client.h"

#define URL_BUF_LEN 1024

static size_t telemetry_curl_write_callback(char *ptr, size_t size, size_t nmemb, void *userdata) {
  (void)(ptr);
  (void)(userdata);
  return size * nmemb;
}

dd_http_client *http_client_new(long connect_timeout_ms, long timeout_ms) {
  http_client_t *client = calloc(1, sizeof(http_client_t));
  if (!client) {
    return NULL;
  }

  client->curl = curl_easy_init();
  if (!client->curl) {
    free(client);
    return NULL;
  }

  curl_easy_setopt(client->curl, CURLOPT_WRITEFUNCTION, telemetry_curl_write_callback);
  curl_easy_setopt(client->curl, CURLOPT_CONNECTTIMEOUT_MS, connect_timeout_ms);
  curl_easy_setopt(client->curl, CURLOPT_TIMEOUT_MS, timeout_ms);

  return (dd_http_client *)client;
}

void http_client_release(dd_http_client *client) {
  curl_easy_cleanup(CLIENT(client)->curl);
  free(client);
}

void http_client_configure_transport_uds(dd_http_client *client, const char *socket_path) {
  CLIENT(client)->transport_type = HTTP_TRANSPORT_UDS;
  CLIENT(client)->transport.uds.socket_path = socket_path;
}

void http_client_configure_transport_tcp(dd_http_client *client, const char *host, uint16_t port) {
  CLIENT(client)->transport_type = HTTP_TRANSPORT_TCP;
  CLIENT(client)->transport.tcp.host = host;
  CLIENT(client)->transport.tcp.port = port;
}

int http_client_send(
    ctx_t *ctx,
    dd_http_client *client,
    dd_http_client_request *request,
    dd_http_client_response *response
) {
  CURL *curl = CLIENT(client)->curl;

  char url[URL_BUF_LEN] = {0};
  if (CLIENT(client)->transport_type == HTTP_TRANSPORT_UDS) {
    if (snprintf(url, sizeof(url), "http://UDS%s", request->path) < 0) {
      ctx_set_error(ctx, "URL too long");
      return 0;
    }
    curl_easy_setopt(curl, CURLOPT_UNIX_SOCKET_PATH, CLIENT(client)->transport.uds.socket_path);
  } else {
    if (snprintf(
            url, sizeof(url), "http://%s:%u%s", CLIENT(client)->transport.tcp.host,
            CLIENT(client)->transport.tcp.port, request->path
        ) < 0) {
      ctx_set_error(ctx, "URL too long");
      return 0;
    }
  }
  curl_easy_setopt(curl, CURLOPT_URL, url);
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
