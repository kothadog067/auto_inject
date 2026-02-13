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

  client.base_tags[0] = "global_foo:bar";

  dd_telemetry_client_metric_point telemetry_point = {.timestamp = 1744364680, .value = 1};
  const char *tags[] = {"tag1:bim", "tag2:bam", NULL};
  bool res = telemetry_client_send_metric(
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
        "{\n"
        "    \"api_version\": \"v2\",\n"
        "    \"request_type\": \"generate-metrics\",\n"
        "    \"seq_id\": 1,\n"
        "    \"runtime_id\": \"%s\",\n"
        "    \"tracer_time\": %d,\n"
        "    \"payload\": {\n"
        "        \"namespace\": \"tracers\",\n"
        "        \"series\": [\n"
        "            {\n"
        "                \"metric\": \"my_counter_metric\",\n"
        "                \"tags\": [\"global_foo:bar\",\"tag1:bim\",\"tag2:bam\"],\n"
        "                \"points\": [[1744364680, 1]],\n"
        "                \"type\": \"count\",\n"
        "                \"common\": true\n"
        "            }\n"
        "        ]\n"
        "    },\n"
        "    \"application\": {\n"
        "        \"service_name\": \"injector\",\n"
        "        \"tracer_version\": \"" INJECT_VERSION
        "\",\n"
        "        \"language_name\": \"native\",\n"
        "        \"language_version\": \"" STRINGIFY(__STDC_VERSION__
        ) "\"\n"
          "    },\n"
          "    \"host\": {\n"
          "        \"hostname\": \"%s\",\n"
          "        \"architecture\": \"%s\",\n"
          "        \"kernel_name\": \"%s\",\n"
          "        \"kernel_release\": \"%s\",\n"
          "        \"kernel_version\": \"%s\",\n"
          "        \"os\": \"" TEST_OS_NAME
          "\",\n"
          "        \"os_version\": \"%s\"\n"
          "    }\n"
          "}\n";

  EXPECT_STRMATCH(expected_format, http_server_get_last_request());
  http_client_release(client.http_client);
}

UTEST_F(telemetry_client, distribution) {
  SUPRESS_UNUSED_WARNING();

  runtime_id_init();
  http_server_run_thread(HTTP_SERVER_PORT);

  telemetry_client_t client = {0};
  client.http_client = http_client_new("http://127.0.0.1:" TOSTRING(HTTP_SERVER_PORT), 1000, 1000);

  client.base_tags[0] = "global_foo:bar";

  dd_telemetry_client_metric_point telemetry_point = {.timestamp = 1744364680, .value = 6.42};
  const char *tags[] = {"tag1:bim", "tag2:bam", NULL};
  bool res = telemetry_client_send_metric(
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
        "{\n"
        "    \"api_version\": \"v2\",\n"
        "    \"request_type\": \"generate-metrics\",\n"
        "    \"seq_id\": 1,\n"
        "    \"runtime_id\": \"%s\",\n"
        "    \"tracer_time\": %d,\n"
        "    \"payload\": {\n"
        "        \"namespace\": \"tracers\",\n"
        "        \"series\": [\n"
        "            {\n"
        "                \"metric\": \"my_distribution_metric\",\n"
        "                \"tags\": [\"global_foo:bar\",\"tag1:bim\",\"tag2:bam\"],\n"
        "                \"points\": [[1744364680, 6.42]],\n"
        "                \"type\": \"distribution\",\n"
        "                \"common\": true\n"
        "            }\n"
        "        ]\n"
        "    },\n"
        "    \"application\": {\n"
        "        \"service_name\": \"injector\",\n"
        "        \"tracer_version\": \"" INJECT_VERSION
        "\",\n"
        "        \"language_name\": \"native\",\n"
        "        \"language_version\": \"" STRINGIFY(__STDC_VERSION__
        ) "\"\n"
          "    },\n"
          "    \"host\": {\n"
          "        \"hostname\": \"%s\",\n"
          "        \"architecture\": \"%s\",\n"
          "        \"kernel_name\": \"%s\",\n"
          "        \"kernel_release\": \"%s\",\n"
          "        \"kernel_version\": \"%s\",\n"
          "        \"os\": \"" TEST_OS_NAME
          "\",\n"
          "        \"os_version\": \"%s\"\n"
          "    }\n"
          "}\n";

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

  telemetry_client_send_metric(&client, (dd_telemetry_client_metric){});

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

  client.base_tags[0] = "global_foo:bar";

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

  bool res = telemetry_client_send_metric_multi(&client, metrics);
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
        "{\n"
        "    \"api_version\": \"v2\",\n"
        "    \"request_type\": \"generate-metrics\",\n"
        "    \"seq_id\": 1,\n"
        "    \"runtime_id\": \"%s\",\n"
        "    \"tracer_time\": %d,\n"
        "    \"payload\": {\n"
        "        \"namespace\": \"tracers\",\n"
        "        \"series\": [\n"
        "            {\n"
        "                \"metric\": \"my_counter_metric\",\n"
        "                \"tags\": [\"global_foo:bar\",\"tag1:bim\",\"tag2:bam\"],\n"
        "                \"points\": [[1744364680, 1]],\n"
        "                \"type\": \"count\",\n"
        "                \"common\": true\n"
        "            },\n"
        "            {\n"
        "                \"metric\": \"my_distribution_metric\",\n"
        "                \"tags\": [\"global_foo:bar\",\"tag2:bim\",\"tag2:bam\"],\n"
        "                \"points\": [[1744364777, 2],[1744364778, 3]],\n"
        "                \"type\": \"distribution\",\n"
        "                \"common\": true\n"
        "            }\n"
        "        ]\n"
        "    },\n"
        "    \"application\": {\n"
        "        \"service_name\": \"injector\",\n"
        "        \"tracer_version\": \"" INJECT_VERSION
        "\",\n"
        "        \"language_name\": \"native\",\n"
        "        \"language_version\": \"" STRINGIFY(__STDC_VERSION__
        ) "\"\n"
          "    },\n"
          "    \"host\": {\n"
          "        \"hostname\": \"%s\",\n"
          "        \"architecture\": \"%s\",\n"
          "        \"kernel_name\": \"%s\",\n"
          "        \"kernel_release\": \"%s\",\n"
          "        \"kernel_version\": \"%s\",\n"
          "        \"os\": \"" TEST_OS_NAME
          "\",\n"
          "        \"os_version\": \"%s\"\n"
          "    }\n"
          "}\n";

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

  telemetry_client_send_metric(&client, (dd_telemetry_client_metric){});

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
        "{\n"
        "    \"api_version\": \"v2\",\n"
        "    \"request_type\": \"generate-metrics\",\n"
        "    \"seq_id\": 1,\n"
        "    \"runtime_id\": \"%s\",\n"
        "    \"tracer_time\": %d,\n"
        "    \"payload\": {\n"
        "        \"namespace\": \"tracers\",\n"
        "        \"series\": [\n"
        "            {\n"
        "                \"metric\": \"\",\n"
        "                \"tags\": [],\n"
        "                \"points\": [],\n"
        "                \"type\": \"count\",\n"
        "                \"common\": false\n"
        "            }\n"
        "        ]\n"
        "    },\n"
        "    \"application\": {\n"
        "        \"service_name\": \"injector\",\n"
        "        \"tracer_version\": \"" INJECT_VERSION
        "\",\n"
        "        \"language_name\": \"native\",\n"
        "        \"language_version\": \"" STRINGIFY(__STDC_VERSION__
        ) "\"\n"
          "    },\n"
          "    \"host\": {\n"
          "        \"hostname\": \"%s\",\n"
          "        \"architecture\": \"%s\",\n"
          "        \"kernel_name\": \"%s\",\n"
          "        \"kernel_release\": \"%s\",\n"
          "        \"kernel_version\": \"%s\",\n"
          "        \"os\": \"" TEST_OS_NAME
          "\",\n"
          "        \"os_version\": \"%s\"\n"
          "    }\n"
          "}\n";

  EXPECT_STRMATCH(expected_format, http_server_get_last_request());
  http_client_release(client.http_client);
}
