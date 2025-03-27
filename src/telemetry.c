// need to add copyright header!

#include <stdio.h>
#include <sys/time.h>
#include <time.h>
#include <unistd.h>

#include <mjson.h>

#include <dd/http_client.h>

#include "telemetry.h"

#define AGENT_DEFAULT_HOST "localhost"
#define TRACE_AGENT_DEFAULT_PORT 8126
#define TRACE_AGENT_UNIX_DOMAIN_SOCKET_PATH "/var/run/datadog/apm.socket"

#define AGENT_HOST_ENV_VAR "DD_AGENT_HOST"
#define TRACE_AGENT_URL_ENV_VAR "DD_TRACE_AGENT_URL"
#define TRACE_AGENT_PORT_ENV_VAR "DD_TRACE_AGENT_PORT"

#define TELEMETRY_CLIENT_CONNECT_TIMEOUT_MS 1000
#define TELEMETRY_CLIENT_TIMEOUT_MS 1000

#define TELEMETRY_BODY_BUF_SIZE 2048

#define API_VERSION "v2"

#define STRINGIFY(x) #x
#define TOSTRING(x) STRINGIFY(x)

telemetry_client_t global_client = {0};

static CURLU *get_agent_url(ctx_t *ctx) {
  CURLU *url = curl_url();
  if (!url) {
    debug_println(ctx, "failed to init curl url");
    return NULL;
  }

  const char *url_str = getenv(TRACE_AGENT_URL_ENV_VAR);
  if (url_str) {
    if (curl_url_set(url, CURLUPART_URL, url_str, CURLU_NON_SUPPORT_SCHEME) != CURLUE_OK) {
      debug_println(ctx, "invalid DD_TRACE_AGENT_URL '%s'", url_str);
      goto error;
    }

    char *scheme;
    CURLUcode rc = curl_url_get(url, CURLUPART_SCHEME, &scheme, 0);
    if (rc != CURLUE_OK || (strcmp(scheme, "unix") != 0 && strcmp(scheme, "http") != 0 &&
                            strcmp(scheme, "https") != 0)) {
      if (rc == CURLUE_OK) {
        curl_free(scheme);
      }
      debug_println(ctx, "invalid scheme in DD_TRACE_AGENT_URL '%s'", url_str);
      goto error;
    }
    curl_free(scheme);

    return url;
  }

  const char *host_str = getenv(AGENT_HOST_ENV_VAR);
  const char *port_str = getenv(TRACE_AGENT_PORT_ENV_VAR);
  if (host_str || port_str) {
    const char *host = host_str ? host_str : AGENT_DEFAULT_HOST;
    uint16_t port = port_str ? (uint16_t)atoi(port_str) : TRACE_AGENT_DEFAULT_PORT;

    if (curl_url_set(url, CURLUPART_SCHEME, "http", 0) != CURLUE_OK) {
      debug_println(ctx, "invalid agent scheme 'http'");
      goto error;
    }
    if (curl_url_set(url, CURLUPART_HOST, host, 0) != CURLUE_OK) {
      debug_println(ctx, "invalid agent host '%s'", host);
      goto error;
    }
    if (curl_url_set(url, CURLUPART_PORT, port_str, 0) != CURLUE_OK) {
      debug_println(ctx, "invalid trace agent port '%d'", port);
      goto error;
    }

    return url;
  }

  if (access(TRACE_AGENT_UNIX_DOMAIN_SOCKET_PATH, F_OK) == 0) {
    if (curl_url_set(
            url, CURLUPART_URL, "unix://" TRACE_AGENT_UNIX_DOMAIN_SOCKET_PATH,
            CURLU_NON_SUPPORT_SCHEME
        ) != CURLUE_OK) {
      debug_println(ctx, "failed to set URL from UDS path %s", TRACE_AGENT_UNIX_DOMAIN_SOCKET_PATH);
      goto error;
    }

    return url;
  }

  if (curl_url_set(
          url, CURLUPART_URL, "http://" AGENT_DEFAULT_HOST ":" TOSTRING(TRACE_AGENT_DEFAULT_PORT), 0
      ) != CURLUE_OK) {
    debug_println(
        ctx,
        "failed to set default URL: "
        "http://" AGENT_DEFAULT_HOST ":" TOSTRING(TRACE_AGENT_DEFAULT_PORT)
    );
    goto error;
  }

  return url;

error:
  curl_url_cleanup(url);
  return NULL;
}

static dd_http_client *initialize_http_client(ctx_t *ctx) {
  CURLU *url = get_agent_url(ctx);
  if (!url) {
    debug_println(ctx, "failed to get agent URL");
    return NULL;
  }

  if (ctx->is_debug) {
    char *url_str;
    if (curl_url_get(url, CURLUPART_URL, &url_str, 0) == CURLUE_OK) {
      debug_println(ctx, "using agent URL: %s", url_str);
      curl_free(url_str);
    }
  }

  dd_http_client *http_client =
      http_client_new(ctx, url, TELEMETRY_CLIENT_CONNECT_TIMEOUT_MS, TELEMETRY_CLIENT_TIMEOUT_MS);
  if (!http_client) {
    curl_url_cleanup(url);
    debug_println(ctx, "failed to create HTTP client");
    return NULL;
  }

  return http_client;
}

static void initialize_telemetry(ctx_t *ctx, telemetry_client_t *client) {
  dd_http_client *http_client = initialize_http_client(ctx);
  if (!http_client) {
    client->status = TELEMETRY_STATUS_ERROR;
    debug_println(ctx, "Failed to initialize telemetry HTTP client");
    return;
  }

  client->http_client = http_client;
  client->status = TELEMETRY_STATUS_OK;

  client->base_tags[0] = "injector_version:" INJECT_VERSION;
  client->base_tags[1] = "platform:host";

  const char *platform = getenv("DD_INJECT_SENDER_TYPE");
  if (platform) {
    if (strcmp(platform, "docker") == 0) {
      client->base_tags[1] = "platform:docker";
    } else if (strcmp(platform, "k8s") == 0) {
      client->base_tags[1] = "platform:k8s";
    }
  }
}

void telemetry_client_release() {
  if (global_client.http_client) {
    http_client_release(global_client.http_client);
  }
  global_client.status = TELEMETRY_STATUS_UNINITIALIZED;
}

void telemetry_incr(ctx_t *ctx, dd_telemetry_metric metric) {
  if (global_client.status == TELEMETRY_STATUS_UNINITIALIZED) {
    initialize_telemetry(ctx, &global_client);
  }

  // Don't try to send telemetry again if an issue was encountered previously
  if (global_client.status == TELEMETRY_STATUS_ERROR) {
    return;
  }

  if (!telemetry_client_incr(ctx, &global_client, metric)) {
    global_client.status = TELEMETRY_STATUS_ERROR;
    debug_println(ctx, "unable to increment the telemetry metric '%s'", metric.name);
  }
}

static int mjson_tags_printer(mjson_print_fn_t fn, void *fndata, va_list *ap) {
  combined_tags_t tags = va_arg(*ap, combined_tags_t);
  if (!tags.base_tags[0] && !tags.tags) {
    return mjson_printf(fn, fndata, "[]");
  }

  int tag_count = 0;
  int count = 0;
  count += mjson_printf(fn, fndata, "[");
  for (int i = 0; tags.base_tags[i] != NULL; i++) {
    const char *fmt = (tag_count++) ? ",%Q" : "%Q";
    count += mjson_printf(fn, fndata, fmt, tags.base_tags[i]);
  }
  for (int i = 0; tags.tags[i] != NULL; i++) {
    const char *fmt = (tag_count++) ? ",%Q" : "%Q";
    count += mjson_printf(fn, fndata, fmt, tags.tags[i]);
  }
  count += mjson_printf(fn, fndata, "]");

  return count;
}

int telemetry_client_incr(ctx_t *ctx, telemetry_client_t *client, dd_telemetry_metric metric) {
  time_t now = time(NULL);

  combined_tags_t combined_tags = {.tags = metric.tags, .base_tags = client->base_tags};

  char content[TELEMETRY_BODY_BUF_SIZE];
  int content_len = mjson_snprintf(
      content, sizeof(content),
      "{\n"
      "    \"api_version\": \"" API_VERSION
      "\",\n"
      "    \"request_type\": \"generate-metrics\",\n"
      "    \"seq_id\": 1,\n"
      "    \"runtime_id\": \"unknown\",\n"
      "    \"tracer_time\": %ld,\n"
      "    \"payload\": {\n"
      "        \"namespace\": \"tracers\",\n"
      "        \"series\": [\n"
      "            {\n"
      "                \"metric\": %Q,\n"
      "                \"tags\": %M,\n"
      "                \"points\": [\n"
      "                    [\n"
      "                        %ld,\n"
      "                        1\n"
      "                    ]\n"
      "                ],\n"
      "                \"type\": \"count\",\n"
      "                \"common\": true\n"
      "            }\n"
      "        ]\n"
      "    },\n"
      "    \"application\": {\n"
      "        \"service_name\": \"unknown\",\n"
      "        \"tracer_version\": \"unknown\",\n"
      "        \"language_name\": \"unknown\",\n"
      "        \"language_version\": \"unknown\"\n"
      "    },\n"
      "    \"host\": {\n"
      "        \"hostname\": \"unknown\"\n"
      "    }\n"
      "}",
      now, metric.name, mjson_tags_printer, combined_tags, now
  );

  const char *headers[] = {
      "Content-Type: application/json", "DD-Telemetry-Request-Type: generate-metrics",
      NULL  // NULL-terminated
  };

  dd_http_client_request request = {
      .path = "/telemetry/proxy/api/" API_VERSION "/apmtelemetry",
      .content = content,
      .conten_len = content_len,
      .method = "POST",
      .headers = headers
  };
  dd_http_client_response response = {0};

  if (!http_client_send(ctx, client->http_client, &request, &response)) {
    debug_println(ctx, "unable to send the HTTP telemetry request: %s", ctx->error);
    return 0;
  }

  if (response.status_code < 200 || response.status_code >= 300) {
    debug_println(ctx, "invalid status code received: %d", response.status_code);
    return 0;
  }

  return 1;
}
