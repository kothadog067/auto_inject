#define _GNU_SOURCE
#include <assert.h>

#include "test.h"
#include "utils.h"

#include <stdbool.h>
#include <stdlib.h>

#include "dd/runtime_id.h"
#include "dd/telemetry_client.h"
#include "dd/telemetry_injection_metadata.h"

#include <cjson/cJSON.h>

#include "utils/expect_strmatch.h"
#include "utils/http_server.h"

#define HTTP_SERVER_PORT 9876

#define STRINGIFY(x) #x
#define TOSTRING(x) STRINGIFY(x)

#ifdef _WIN32
#define TEST_OS_NAME "Windows"
#else
#define TEST_OS_NAME "Alpine Linux"
#endif

static cJSON *parse_response_body(const char *raw_http) {
  const char *body = strstr(raw_http, "\r\n\r\n");
  assert(body != NULL);
  body += 4;
  cJSON *json = cJSON_Parse(body);
  assert(json != NULL);
  return json;
}

static void assert_json_string(cJSON *obj, const char *key, const char *expected) {
  cJSON *item = cJSON_GetObjectItem(obj, key);
  assert(item != NULL);
  assert(cJSON_IsString(item));
  assert(strcmp(item->valuestring, expected) == 0);
}

static void assert_json_int(cJSON *obj, const char *key, long long expected) {
  cJSON *item = cJSON_GetObjectItem(obj, key);
  assert(item != NULL);
  assert(cJSON_IsNumber(item));
  assert((long long)item->valuedouble == expected);
}

struct injection_metadata {
  char c;
};

UTEST_F_SETUP(injection_metadata) {
  SUPRESS_UNUSED_WARNING();
}

UTEST_F_TEARDOWN(injection_metadata) {
  SUPRESS_UNUSED_WARNING();
  unsetenv("DD_EXTERNAL_ENV");
  set_language(NULL);
  set_sdk_version("");
}

UTEST_F(injection_metadata, success) {
  SUPRESS_UNUSED_WARNING();

  runtime_id_init();
  http_server_run_thread(HTTP_SERVER_PORT);

  telemetry_client_t client = {0};
  client.http_client = http_client_new("http://127.0.0.1:" TOSTRING(HTTP_SERVER_PORT), 1000, 1000);

  dd_injection_metadata meta = {
      .component = "injector",
      .component_version = "1.0.0",
      .result = INJECTION_RESULT_SUCCESS,
      .result_reason = "",
      .result_class = INJECTION_RESULT_CLASS_SUCCESS,
      .command_line = "/usr/bin/python3 app.py",
      .timestamp_millis = 1700000000000LL,
      .create_time_millis = 1699999999000LL,
      .language = "python",
  };

  bool res = telemetry_injection_metadata_send(&client, meta);
  ASSERT_TRUE(res);

  http_server_stop_thread();

  const char *expected_format =
      "POST /telemetry/proxy/api/v2/apmtelemetry HTTP/1.1\r\n"
      "Host: 127.0.0.1:" TOSTRING(HTTP_SERVER_PORT
      ) "\r\n"
        "Accept: */*\r\n"
        "Content-Type: application/json\r\n"
        "DD-Telemetry-API-Version: v1\r\n"
        "DD-Telemetry-Request-Type: injection-metadata\r\n"
        "Content-Length: %d\r\n"
        "\r\n"
        "{\"api_version\":\"v1\","
        "\"request_type\":\"injection-metadata\","
        "\"seq_id\":1,"
        "\"runtime_id\":\"%s\","
        "\"tracer_time\":%d,"
        "\"payload\":{"
        "\"runtime_id\":\"%s\","
        "\"component\":\"injector\","
        "\"component_version\":\"1.0.0\","
        "\"injector_version\":\"" INJECT_VERSION "\","
        "\"result\":\"success\","
        "\"result_reason\":\"\","
        "\"result_class\":\"success\","
        "\"command_line\":\"/usr/bin/python3 app.py\","
        "\"timestamp_millis\":1700000000000,"
        "\"create_time_millis\":1699999999000,"
        "\"language\":\"python\""
        "},"
        "\"application\":{"
        "\"service_name\":\"unknown\","
        "\"env\":\"\","
        "\"tracer_version\":\"" INJECT_VERSION "\","
        "\"language_name\":\"unknown\","
        "\"language_version\":\"unknown\"},"
        "\"host\":{"
        "\"hostname\":\"%s\","
        "\"architecture\":\"%s\","
        "\"kernel_name\":\"%s\","
        "\"kernel_release\":\"%s\","
        "\"kernel_version\":\"%s\","
        "\"os\":\"" TEST_OS_NAME "\","
        "\"os_version\":\"%s\"}}";

  EXPECT_STRMATCH(expected_format, http_server_get_last_request());
  http_client_release(client.http_client);
}

UTEST_F(injection_metadata, error_with_reason) {
  SUPRESS_UNUSED_WARNING();

  runtime_id_init();
  http_server_run_thread(HTTP_SERVER_PORT);

  telemetry_client_t client = {0};
  client.http_client = http_client_new("http://127.0.0.1:" TOSTRING(HTTP_SERVER_PORT), 1000, 1000);

  dd_injection_metadata meta = {
      .component = "injector",
      .component_version = "2.0.0",
      .result = INJECTION_RESULT_ERROR,
      .result_reason = "incompatible glibc version",
      .result_class = INJECTION_RESULT_CLASS_INCOMPATIBLE_RUNTIME,
      .command_line = "/usr/bin/node index.js",
      .timestamp_millis = 1700000001000LL,
      .create_time_millis = 1700000000000LL,
      .language = "nodejs",
  };

  bool res = telemetry_injection_metadata_send(&client, meta);
  ASSERT_TRUE(res);

  http_server_stop_thread();

  const char *expected_format =
      "POST /telemetry/proxy/api/v2/apmtelemetry HTTP/1.1\r\n"
      "Host: 127.0.0.1:" TOSTRING(HTTP_SERVER_PORT
      ) "\r\n"
        "Accept: */*\r\n"
        "Content-Type: application/json\r\n"
        "DD-Telemetry-API-Version: v1\r\n"
        "DD-Telemetry-Request-Type: injection-metadata\r\n"
        "Content-Length: %d\r\n"
        "\r\n"
        "{\"api_version\":\"v1\","
        "\"request_type\":\"injection-metadata\","
        "\"seq_id\":1,"
        "\"runtime_id\":\"%s\","
        "\"tracer_time\":%d,"
        "\"payload\":{"
        "\"runtime_id\":\"%s\","
        "\"component\":\"injector\","
        "\"component_version\":\"2.0.0\","
        "\"injector_version\":\"" INJECT_VERSION "\","
        "\"result\":\"error\","
        "\"result_reason\":\"incompatible glibc version\","
        "\"result_class\":\"incompatible_runtime\","
        "\"command_line\":\"/usr/bin/node index.js\","
        "\"timestamp_millis\":1700000001000,"
        "\"create_time_millis\":1700000000000,"
        "\"language\":\"nodejs\""
        "},"
        "\"application\":{"
        "\"service_name\":\"unknown\","
        "\"env\":\"\","
        "\"tracer_version\":\"" INJECT_VERSION "\","
        "\"language_name\":\"unknown\","
        "\"language_version\":\"unknown\"},"
        "\"host\":{"
        "\"hostname\":\"%s\","
        "\"architecture\":\"%s\","
        "\"kernel_name\":\"%s\","
        "\"kernel_release\":\"%s\","
        "\"kernel_version\":\"%s\","
        "\"os\":\"" TEST_OS_NAME "\","
        "\"os_version\":\"%s\"}}";

  EXPECT_STRMATCH(expected_format, http_server_get_last_request());
  http_client_release(client.http_client);
}

UTEST_F(injection_metadata, disabled_result_class) {
  SUPRESS_UNUSED_WARNING();

  runtime_id_init();
  http_server_run_thread(HTTP_SERVER_PORT);

  telemetry_client_t client = {0};
  client.http_client = http_client_new("http://127.0.0.1:" TOSTRING(HTTP_SERVER_PORT), 1000, 1000);

  dd_injection_metadata meta = {
      .component = "injector",
      .component_version = "1.0.0",
      .result = INJECTION_RESULT_ABORT,
      .result_reason = "injection disabled by configuration",
      .result_class = INJECTION_RESULT_CLASS_DISABLED,
      .command_line = "/usr/bin/python3 app.py",
      .timestamp_millis = 1700000000000LL,
      .create_time_millis = 1699999999000LL,
      .language = "python",
  };

  bool res = telemetry_injection_metadata_send(&client, meta);
  ASSERT_TRUE(res);

  http_server_stop_thread();

  cJSON *root = parse_response_body(http_server_get_last_request());

  assert_json_string(root, "api_version", "v1");
  assert_json_string(root, "request_type", "injection-metadata");
  assert_json_int(root, "seq_id", 1);

  cJSON *payload = cJSON_GetObjectItem(root, "payload");
  ASSERT_TRUE(payload != NULL);
  assert_json_string(payload, "component", "injector");
  assert_json_string(payload, "component_version", "1.0.0");
  assert_json_string(payload, "injector_version", INJECT_VERSION);
  assert_json_string(payload, "result", "abort");
  assert_json_string(payload, "result_reason", "injection disabled by configuration");
  assert_json_string(payload, "result_class", "disabled");
  assert_json_string(payload, "command_line", "/usr/bin/python3 app.py");
  assert_json_int(payload, "timestamp_millis", 1700000000000LL);
  assert_json_int(payload, "create_time_millis", 1699999999000LL);
  assert_json_string(payload, "language", "python");

  cJSON_Delete(root);
  http_client_release(client.http_client);
}

UTEST_F(injection_metadata, workload_selection_result_class) {
  SUPRESS_UNUSED_WARNING();

  runtime_id_init();
  http_server_run_thread(HTTP_SERVER_PORT);

  telemetry_client_t client = {0};
  client.http_client = http_client_new("http://127.0.0.1:" TOSTRING(HTTP_SERVER_PORT), 1000, 1000);

  dd_injection_metadata meta = {
      .component = "injector",
      .component_version = "1.0.0",
      .result = INJECTION_RESULT_ABORT,
      .result_reason = "rejected by workload selection",
      .result_class = INJECTION_RESULT_CLASS_WORKLOAD_SELECTION,
      .command_line = "/usr/bin/node index.js",
      .timestamp_millis = 1700000001000LL,
      .create_time_millis = 1700000000000LL,
      .language = "nodejs",
  };

  bool res = telemetry_injection_metadata_send(&client, meta);
  ASSERT_TRUE(res);

  http_server_stop_thread();

  cJSON *root = parse_response_body(http_server_get_last_request());

  assert_json_string(root, "api_version", "v1");
  assert_json_string(root, "request_type", "injection-metadata");
  assert_json_int(root, "seq_id", 1);

  cJSON *payload = cJSON_GetObjectItem(root, "payload");
  ASSERT_TRUE(payload != NULL);
  assert_json_string(payload, "component", "injector");
  assert_json_string(payload, "component_version", "1.0.0");
  assert_json_string(payload, "injector_version", INJECT_VERSION);
  assert_json_string(payload, "result", "abort");
  assert_json_string(payload, "result_reason", "rejected by workload selection");
  assert_json_string(payload, "result_class", "Instrumentation Rules");
  assert_json_string(payload, "command_line", "/usr/bin/node index.js");
  assert_json_int(payload, "timestamp_millis", 1700000001000LL);
  assert_json_int(payload, "create_time_millis", 1700000000000LL);
  assert_json_string(payload, "language", "nodejs");

  cJSON_Delete(root);
  http_client_release(client.http_client);
}

UTEST_F(injection_metadata, external_env_header) {
  SUPRESS_UNUSED_WARNING();

  runtime_id_init();
  http_server_run_thread(HTTP_SERVER_PORT);

  telemetry_client_t client = {0};

  setenv("DD_EXTERNAL_ENV", "test_env_value", 1);

  client.http_client = http_client_new("http://127.0.0.1:" TOSTRING(HTTP_SERVER_PORT), 1000, 1000);

  dd_injection_metadata meta = {
      .component = "injector",
      .result = INJECTION_RESULT_SUCCESS,
      .result_class = INJECTION_RESULT_CLASS_SUCCESS,
  };

  bool res = telemetry_injection_metadata_send(&client, meta);
  ASSERT_TRUE(res);

  http_server_stop_thread();

  const char *expected_format =
      "POST /telemetry/proxy/api/v2/apmtelemetry HTTP/1.1\r\n"
      "Host: 127.0.0.1:" TOSTRING(HTTP_SERVER_PORT
      ) "\r\n"
        "Accept: */*\r\n"
        "Content-Type: application/json\r\n"
        "DD-Telemetry-API-Version: v1\r\n"
        "DD-Telemetry-Request-Type: injection-metadata\r\n"
        "Datadog-External-Env: test_env_value\r\n"
        "Content-Length: %d\r\n"
        "\r\n"
        "%A";

  EXPECT_STRMATCH(expected_format, http_server_get_last_request());
  http_client_release(client.http_client);
}
