#define _GNU_SOURCE
#include <assert.h>
#include "../lang/python/python.h"

#include "test.h"
#include "utils.h"

#include <stdbool.h>
#include <stdlib.h>

#include "dd/inject.h"
#include "dd/runtime_id.h"
#include "dd/telemetry.h"
#include "dd/telemetry_client.h"
#include "dd/telemetry_metric.h"
#include "dd/version.h"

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

struct telemetry_client {
  char c;
};

UTEST_F_SETUP(telemetry_client) {
  SUPRESS_UNUSED_WARNING();
}

UTEST_F_TEARDOWN(telemetry_client) {
  SUPRESS_UNUSED_WARNING();
  unsetenv("DD_EXTERNAL_ENV");
  set_language(NULL);
  set_sdk_version("");
}

UTEST_F(telemetry_client, counter) {
  SUPRESS_UNUSED_WARNING();

  runtime_id_init();
  http_server_run_thread(HTTP_SERVER_PORT);
  set_language(NULL);

  telemetry_client_t client = {0};
  client.http_client = http_client_new("http://127.0.0.1:" TOSTRING(HTTP_SERVER_PORT), 1000, 1000);

  snprintf(client.base_tags_json, sizeof(client.base_tags_json), "\"global_foo:bar\"");

  dd_telemetry_client_metric_point telemetry_point = {.timestamp = 1744364680, .value = 1};
  const char *tags[] = {"tag1:bim", "tag2:bam", NULL};
  bool res = telemetry_metric_send(
      &client, (dd_telemetry_client_metric
               ){.name = "my_counter_metric",
                 .type = METRIC_TYPE_COUNTER,
                 .common = true,
                 .points = (const dd_telemetry_client_metric_point *[]){&telemetry_point, NULL},
                 .tags = tags}
  );
  ASSERT_TRUE(res);

  http_server_stop_thread();

  const char *expected_format =
      "POST /telemetry/proxy/api/v2/apmtelemetry HTTP/1.1\r\n"
      "Host: 127.0.0.1:" TOSTRING(HTTP_SERVER_PORT
      ) "\r\n"
        "Accept: */*\r\n"
        "Content-Type: application/json\r\n"
        "DD-Telemetry-Request-Type: generate-metrics\r\n"
        "Content-Length: %d\r\n"
        "\r\n"
        "{\"api_version\":\"v2\","
        "\"request_type\":\"generate-metrics\","
        "\"seq_id\":1,"
        "\"runtime_id\":\"%s\","
        "\"tracer_time\":%d,"
        "\"payload\":{\"namespace\":\"tracers\","
        "\"series\":[{"
        "\"metric\":\"my_counter_metric\","
        "\"tags\":[\"global_foo:bar\",\"tag1:bim\",\"tag2:bam\"],"
        "\"points\":[[1744364680,1]],"
        "\"type\":\"count\","
        "\"common\":true"
        "}]},"
        "\"application\":{"
        "\"service_name\":\"unknown\","
        "\"tracer_version\":\"unknown\","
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

UTEST_F(telemetry_client, distribution) {
  SUPRESS_UNUSED_WARNING();

  runtime_id_init();
  http_server_run_thread(HTTP_SERVER_PORT);

  telemetry_client_t client = {0};
  client.http_client = http_client_new("http://127.0.0.1:" TOSTRING(HTTP_SERVER_PORT), 1000, 1000);

  snprintf(client.base_tags_json, sizeof(client.base_tags_json), "\"global_foo:bar\"");

  dd_telemetry_client_metric_point telemetry_point = {.timestamp = 1744364680, .value = 6.42};
  const char *tags[] = {"tag1:bim", "tag2:bam", NULL};
  bool res = telemetry_metric_send(
      &client, (dd_telemetry_client_metric
               ){.name = "my_distribution_metric",
                 .type = METRIC_TYPE_DISTRIBUTION,
                 .common = true,
                 .points = (const dd_telemetry_client_metric_point *[]){&telemetry_point, NULL},
                 .tags = tags}
  );
  ASSERT_TRUE(res);

  http_server_stop_thread();

  const char *expected_format =
      "POST /telemetry/proxy/api/v2/apmtelemetry HTTP/1.1\r\n"
      "Host: 127.0.0.1:" TOSTRING(HTTP_SERVER_PORT
      ) "\r\n"
        "Accept: */*\r\n"
        "Content-Type: application/json\r\n"
        "DD-Telemetry-Request-Type: generate-metrics\r\n"
        "Content-Length: %d\r\n"
        "\r\n"
        "{\"api_version\":\"v2\","
        "\"request_type\":\"generate-metrics\","
        "\"seq_id\":1,"
        "\"runtime_id\":\"%s\","
        "\"tracer_time\":%d,"
        "\"payload\":{\"namespace\":\"tracers\","
        "\"series\":[{"
        "\"metric\":\"my_distribution_metric\","
        "\"tags\":[\"global_foo:bar\",\"tag1:bim\",\"tag2:bam\"],"
        "\"points\":[[1744364680,6.42]],"
        "\"type\":\"distribution\","
        "\"common\":true"
        "}]},"
        "\"application\":{"
        "\"service_name\":\"unknown\","
        "\"tracer_version\":\"unknown\","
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

UTEST_F(telemetry_client, with_entity_id_and_external_env) {
  SUPRESS_UNUSED_WARNING();

  runtime_id_init();
  http_server_run_thread(HTTP_SERVER_PORT);

  telemetry_client_t client = {0};

  setenv("DD_EXTERNAL_ENV", "test", 1);

  client.http_client = http_client_new("http://127.0.0.1:" TOSTRING(HTTP_SERVER_PORT), 1000, 1000);

  telemetry_metric_send(&client, (dd_telemetry_client_metric){});

  http_server_stop_thread();

  const char *expected_format =
      "POST /telemetry/proxy/api/v2/apmtelemetry HTTP/1.1\r\n"
      "Host: 127.0.0.1:" TOSTRING(HTTP_SERVER_PORT
      ) "\r\n"
        "Accept: */*\r\n"
        "Content-Type: application/json\r\n"
        "DD-Telemetry-Request-Type: generate-metrics\r\n"
        "Datadog-External-Env: test\r\n"
        "Content-Length: %d\r\n"
        "\r\n"
        "%A";

  EXPECT_STRMATCH(expected_format, http_server_get_last_request());
  http_client_release(client.http_client);
}

UTEST_F(telemetry_client, multi) {
  SUPRESS_UNUSED_WARNING();

  runtime_id_init();
  http_server_run_thread(HTTP_SERVER_PORT);

  telemetry_client_t client = {0};
  client.http_client = http_client_new("http://127.0.0.1:" TOSTRING(HTTP_SERVER_PORT), 1000, 1000);

  snprintf(client.base_tags_json, sizeof(client.base_tags_json), "\"global_foo:bar\"");

  dd_telemetry_client_metric_point telemetry_point1 = {.timestamp = 1744364680, .value = 1};
  const char *tags1[] = {"tag1:bim", "tag2:bam", NULL};
  dd_telemetry_client_metric metric1 = {
      .name = "my_counter_metric",
      .type = METRIC_TYPE_COUNTER,
      .common = true,
      .points = (const dd_telemetry_client_metric_point *[]){&telemetry_point1, NULL},
      .tags = tags1
  };

  dd_telemetry_client_metric_point telemetry_point2_1 = {.timestamp = 1744364777, .value = 2};
  dd_telemetry_client_metric_point telemetry_point2_2 = {.timestamp = 1744364778, .value = 3};
  const char *tags2[] = {"tag2:bim", "tag2:bam", NULL};
  dd_telemetry_client_metric metric2 = {
      .name = "my_distribution_metric",
      .type = METRIC_TYPE_DISTRIBUTION,
      .common = true,
      .points = (const dd_telemetry_client_metric_point *[]){&telemetry_point2_1,
                                                             &telemetry_point2_2, NULL},
      .tags = tags2
  };

  dd_telemetry_client_metric *metrics[] = {&metric1, &metric2, NULL};

  bool res = telemetry_metric_send_multi(&client, metrics);
  ASSERT_TRUE(res);

  http_server_stop_thread();

  const char *expected_format =
      "POST /telemetry/proxy/api/v2/apmtelemetry HTTP/1.1\r\n"
      "Host: 127.0.0.1:" TOSTRING(HTTP_SERVER_PORT
      ) "\r\n"
        "Accept: */*\r\n"
        "Content-Type: application/json\r\n"
        "DD-Telemetry-Request-Type: generate-metrics\r\n"
        "Content-Length: %d\r\n"
        "\r\n"
        "{\"api_version\":\"v2\","
        "\"request_type\":\"generate-metrics\","
        "\"seq_id\":1,"
        "\"runtime_id\":\"%s\","
        "\"tracer_time\":%d,"
        "\"payload\":{\"namespace\":\"tracers\","
        "\"series\":["
        "{\"metric\":\"my_counter_metric\","
        "\"tags\":[\"global_foo:bar\",\"tag1:bim\",\"tag2:bam\"],"
        "\"points\":[[1744364680,1]],"
        "\"type\":\"count\","
        "\"common\":true},"
        "{\"metric\":\"my_distribution_metric\","
        "\"tags\":[\"global_foo:bar\",\"tag2:bim\",\"tag2:bam\"],"
        "\"points\":[[1744364777,2],[1744364778,3]],"
        "\"type\":\"distribution\","
        "\"common\":true}"
        "]},"
        "\"application\":{"
        "\"service_name\":\"unknown\","
        "\"tracer_version\":\"unknown\","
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

const version_tuple_t *python_get_version_3_10_0_mock(void) {
  static const version_tuple_t python_version_3_10_0 = GEN_SEMVER_VERSION_VAR(3, 10, 0);

  return &python_version_3_10_0;
}

UTEST_F(telemetry_client, metadata) {
  SUPRESS_UNUSED_WARNING();

  runtime_id_init();
  http_server_run_thread(HTTP_SERVER_PORT);

  telemetry_client_t client = {0};

  client.http_client = http_client_new("http://127.0.0.1:" TOSTRING(HTTP_SERVER_PORT), 1000, 1000);

  // , "3.10.0"
  language_operations const python_operations_mock = {
      .codename = python_operations.codename,
      .get_version = python_get_version_3_10_0_mock,
      .inject = python_operations.inject,
      .is_match = python_operations.is_match
  };
  set_language(&python_operations_mock);
  set_sdk_version("1.2.3-foobar");

  telemetry_metric_send(&client, (dd_telemetry_client_metric){});

  http_server_stop_thread();

  const char *expected_format =
      "POST /telemetry/proxy/api/v2/apmtelemetry HTTP/1.1\r\n"
      "Host: 127.0.0.1:" TOSTRING(HTTP_SERVER_PORT
      ) "\r\n"
        "Accept: */*\r\n"
        "Content-Type: application/json\r\n"
        "DD-Telemetry-Request-Type: generate-metrics\r\n"
        "Content-Length: %d\r\n"
        "\r\n"
        "{\"api_version\":\"v2\","
        "\"request_type\":\"generate-metrics\","
        "\"seq_id\":1,"
        "\"runtime_id\":\"%s\","
        "\"tracer_time\":%d,"
        "\"payload\":{\"namespace\":\"tracers\","
        "\"series\":[{"
        "\"metric\":\"\","
        "\"tags\":[],"
        "\"points\":[],"
        "\"type\":\"count\","
        "\"common\":false"
        "}]},"
        "\"application\":{"
        "\"service_name\":\"unknown\","
        "\"tracer_version\":\"1.2.3-foobar\","
        "\"language_name\":\"python\","
        "\"language_version\":\"3.10.0\"},"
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
