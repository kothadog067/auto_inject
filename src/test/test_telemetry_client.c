#define _GNU_SOURCE
#include <assert.h>
#include <errno.h>
#include <string.h>
#include <sys/socket.h>
#include <sys/un.h>
#include <unistd.h>

#include "../lang/python/python.h"

#include "test.h"
#include "utils.h"

#include <stdbool.h>
#include <stdlib.h>

#include "dd/inject.h"
#include "dd/runtime_id.h"
#include "dd/socket_client.h"
#include "dd/telemetry.h"
#include "dd/telemetry_client.h"
#include "dd/version.h"

// flatcc generated reader headers for verifying the flatbuffer content
#include "telemetry_reader.h"
#include "telemetry_verifier.h"

// Namespace macro matching telemetry_client.c
#define telem_ns(x) FLATBUFFERS_WRAP_NAMESPACE(dd_inject_telemetry, x)

struct telemetry_client {
  // Socket path for the test receiver
  char socket_path[108];
  int recv_fd;
};

static void setup_test_socket(struct telemetry_client *fixture) {
  snprintf(
      fixture->socket_path, sizeof(fixture->socket_path), "%s/telemetry_test_%d.sock",
      TESTS_TEMP_DIR, getpid()
  );

  // Remove any stale socket
  unlink(fixture->socket_path);

  fixture->recv_fd = socket(AF_UNIX, SOCK_DGRAM | SOCK_NONBLOCK, 0);
  ASSERT_NE(fixture->recv_fd, -1);

  struct sockaddr_un addr = {.sun_family = AF_UNIX};
  strncpy(addr.sun_path, fixture->socket_path, sizeof(addr.sun_path) - 1);

  int rc = bind(fixture->recv_fd, (struct sockaddr *)&addr, sizeof(addr));
  ASSERT_EQ_MSG(rc, 0, strerror(errno));

  // Point the socket client at our test socket
  setenv("DD_INJECTION_TELEMETRY_SOCKET", fixture->socket_path, 1);
}

static void teardown_test_socket(struct telemetry_client *fixture) {
  if (fixture->recv_fd >= 0) {
    close(fixture->recv_fd);
    fixture->recv_fd = -1;
  }
  unlink(fixture->socket_path);
  unsetenv("DD_INJECTION_TELEMETRY_SOCKET");
}

// Read a datagram from the test receiver socket into the provided buffer.
// Returns the number of bytes received, or -1 on error.
static ssize_t recv_datagram(int fd, void *buf, size_t buf_size) {
  return recvfrom(fd, buf, buf_size, 0, NULL, NULL);
}

UTEST_F_SETUP(telemetry_client) {
  SUPRESS_UNUSED_WARNING();
  setup_test_socket(utest_fixture);
}

UTEST_F_TEARDOWN(telemetry_client) {
  SUPRESS_UNUSED_WARNING();
  teardown_test_socket(utest_fixture);
  unsetenv("DD_EXTERNAL_ENV");
  set_language(NULL);
  set_sdk_version("");
}

UTEST_F(telemetry_client, counter) {
  SUPRESS_UNUSED_WARNING();

  runtime_id_init();

  telemetry_client_t client = {0};
  telemetry_client_initialize(&client);
  client.base_tags[0] = "global_foo:bar";

  dd_telemetry_client_metric_point telemetry_point = {.timestamp = 1744364680, .value = 1};
  const char *tags[] = {"tag1:bim", "tag2:bam", NULL};
  bool res = telemetry_client_send_metric(
      &client,
      (dd_telemetry_client_metric){
          .name = "my_counter_metric",
          .type = METRIC_TYPE_COUNTER,
          .common = true,
          .points = (const dd_telemetry_client_metric_point *[]){&telemetry_point, NULL},
          .tags = tags}
  );
  ASSERT_TRUE(res);

  // Receive and verify the flatbuffer
  uint8_t recv_buf[4096];
  ssize_t recv_len = recv_datagram(utest_fixture->recv_fd, recv_buf, sizeof(recv_buf));
  ASSERT_GT(recv_len, 0);

  // Verify it's a valid flatbuffer
  int verify_rc = telem_ns(TelemetryMetric_verify_as_root(recv_buf, (size_t)recv_len));
  ASSERT_EQ_MSG(verify_rc, 0, "flatbuffer verification failed");

  telem_ns(TelemetryMetric_table_t) msg = telem_ns(TelemetryMetric_as_root(recv_buf));
  ASSERT_TRUE(msg != NULL);

  // Verify fields
  ASSERT_STREQ(telem_ns(TelemetryMetric_name(msg)), "my_counter_metric");
  ASSERT_EQ((int)telem_ns(TelemetryMetric_type(msg)), (int)telem_ns(MetricType_Counter));
  ASSERT_EQ(telem_ns(TelemetryMetric_value(msg)), 1.0);

  // Verify tags: base_tags + metric tags
  flatbuffers_string_vec_t tag_vec = telem_ns(TelemetryMetric_tags(msg));
  ASSERT_TRUE(tag_vec != NULL);
  size_t tag_count = flatbuffers_string_vec_len(tag_vec);
  ASSERT_EQ(tag_count, (size_t)3);
  ASSERT_STREQ(flatbuffers_string_vec_at(tag_vec, 0), "global_foo:bar");
  ASSERT_STREQ(flatbuffers_string_vec_at(tag_vec, 1), "tag1:bim");
  ASSERT_STREQ(flatbuffers_string_vec_at(tag_vec, 2), "tag2:bam");

  // Verify runtime_id is set
  ASSERT_TRUE(telem_ns(TelemetryMetric_runtime_id(msg)) != NULL);
  ASSERT_GT(strlen(telem_ns(TelemetryMetric_runtime_id(msg))), (size_t)0);

  telemetry_client_release(&client);
}

UTEST_F(telemetry_client, distribution) {
  SUPRESS_UNUSED_WARNING();

  runtime_id_init();

  telemetry_client_t client = {0};
  telemetry_client_initialize(&client);
  client.base_tags[0] = "global_foo:bar";

  dd_telemetry_client_metric_point telemetry_point = {.timestamp = 1744364680, .value = 6.42};
  const char *tags[] = {"tag1:bim", "tag2:bam", NULL};
  bool res = telemetry_client_send_metric(
      &client,
      (dd_telemetry_client_metric){
          .name = "my_distribution_metric",
          .type = METRIC_TYPE_DISTRIBUTION,
          .common = true,
          .points = (const dd_telemetry_client_metric_point *[]){&telemetry_point, NULL},
          .tags = tags}
  );
  ASSERT_TRUE(res);

  uint8_t recv_buf[4096];
  ssize_t recv_len = recv_datagram(utest_fixture->recv_fd, recv_buf, sizeof(recv_buf));
  ASSERT_GT(recv_len, 0);

  int verify_rc = telem_ns(TelemetryMetric_verify_as_root(recv_buf, (size_t)recv_len));
  ASSERT_EQ_MSG(verify_rc, 0, "flatbuffer verification failed");

  telem_ns(TelemetryMetric_table_t) msg = telem_ns(TelemetryMetric_as_root(recv_buf));
  ASSERT_TRUE(msg != NULL);

  ASSERT_STREQ(telem_ns(TelemetryMetric_name(msg)), "my_distribution_metric");
  ASSERT_EQ((int)telem_ns(TelemetryMetric_type(msg)), (int)telem_ns(MetricType_Distribution));
  ASSERT_EQ(telem_ns(TelemetryMetric_value(msg)), 6.42);

  telemetry_client_release(&client);
}

UTEST_F(telemetry_client, with_external_env) {
  SUPRESS_UNUSED_WARNING();

  runtime_id_init();

  setenv("DD_EXTERNAL_ENV", "test_env", 1);

  telemetry_client_t client = {0};
  telemetry_client_initialize(&client);

  telemetry_client_send_metric(&client, (dd_telemetry_client_metric){});

  uint8_t recv_buf[4096];
  ssize_t recv_len = recv_datagram(utest_fixture->recv_fd, recv_buf, sizeof(recv_buf));
  ASSERT_GT(recv_len, 0);

  telem_ns(TelemetryMetric_table_t) msg = telem_ns(TelemetryMetric_as_root(recv_buf));
  ASSERT_TRUE(msg != NULL);

  ASSERT_STREQ(telem_ns(TelemetryMetric_external_env(msg)), "test_env");

  telemetry_client_release(&client);
}

UTEST_F(telemetry_client, multi) {
  SUPRESS_UNUSED_WARNING();

  runtime_id_init();

  telemetry_client_t client = {0};
  telemetry_client_initialize(&client);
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

  dd_telemetry_client_metric_point telemetry_point2 = {.timestamp = 1744364777, .value = 2};
  const char *tags2[] = {"tag2:bim", "tag2:bam", NULL};
  dd_telemetry_client_metric metric2 = {
      .name = "my_distribution_metric",
      .type = METRIC_TYPE_DISTRIBUTION,
      .common = true,
      .points = (const dd_telemetry_client_metric_point *[]){&telemetry_point2, NULL},
      .tags = tags2
  };

  dd_telemetry_client_metric *metrics[] = {&metric1, &metric2, NULL};

  bool res = telemetry_client_send_metric_multi(&client, metrics);
  ASSERT_TRUE(res);

  // Should receive two separate datagrams (one per metric)
  uint8_t recv_buf[4096];

  // First datagram: counter
  ssize_t recv_len = recv_datagram(utest_fixture->recv_fd, recv_buf, sizeof(recv_buf));
  ASSERT_GT(recv_len, 0);
  telem_ns(TelemetryMetric_table_t) msg1 = telem_ns(TelemetryMetric_as_root(recv_buf));
  ASSERT_STREQ(telem_ns(TelemetryMetric_name(msg1)), "my_counter_metric");
  ASSERT_EQ((int)telem_ns(TelemetryMetric_type(msg1)), (int)telem_ns(MetricType_Counter));
  ASSERT_EQ(telem_ns(TelemetryMetric_value(msg1)), 1.0);

  // Second datagram: distribution
  recv_len = recv_datagram(utest_fixture->recv_fd, recv_buf, sizeof(recv_buf));
  ASSERT_GT(recv_len, 0);
  telem_ns(TelemetryMetric_table_t) msg2 = telem_ns(TelemetryMetric_as_root(recv_buf));
  ASSERT_STREQ(telem_ns(TelemetryMetric_name(msg2)), "my_distribution_metric");
  ASSERT_EQ((int)telem_ns(TelemetryMetric_type(msg2)), (int)telem_ns(MetricType_Distribution));
  ASSERT_EQ(telem_ns(TelemetryMetric_value(msg2)), 2.0);

  telemetry_client_release(&client);
}

const version_tuple_t *python_get_version_3_10_0_mock(void) {
  static const version_tuple_t python_version_3_10_0 = GEN_SEMVER_VERSION_VAR(3, 10, 0);

  return &python_version_3_10_0;
}

UTEST_F(telemetry_client, metadata) {
  SUPRESS_UNUSED_WARNING();

  runtime_id_init();

  telemetry_client_t client = {0};
  telemetry_client_initialize(&client);

  language_operations const python_operations_mock = {
      .codename = python_operations.codename,
      .get_version = python_get_version_3_10_0_mock,
      .inject = python_operations.inject,
      .is_match = python_operations.is_match
  };
  set_language(&python_operations_mock);
  set_sdk_version("1.2.3-foobar");

  telemetry_client_send_metric(&client, (dd_telemetry_client_metric){});

  uint8_t recv_buf[4096];
  ssize_t recv_len = recv_datagram(utest_fixture->recv_fd, recv_buf, sizeof(recv_buf));
  ASSERT_GT(recv_len, 0);

  telem_ns(TelemetryMetric_table_t) msg = telem_ns(TelemetryMetric_as_root(recv_buf));
  ASSERT_TRUE(msg != NULL);

  ASSERT_STREQ(telem_ns(TelemetryMetric_language_name(msg)), "python");
  ASSERT_STREQ(telem_ns(TelemetryMetric_language_version(msg)), "3.10.0");
  ASSERT_STREQ(telem_ns(TelemetryMetric_injector_version(msg)), "1.2.3-foobar");

  telemetry_client_release(&client);
}

UTEST_F(telemetry_client, socket_not_available) {
  SUPRESS_UNUSED_WARNING();

  runtime_id_init();

  // Point at a non-existent socket
  setenv("DD_INJECTION_TELEMETRY_SOCKET", "/tmp/nonexistent_telemetry_test.sock", 1);

  telemetry_client_t client = {0};
  telemetry_client_initialize(&client);

  // Should fail gracefully (return false, not crash)
  bool res = telemetry_client_send_metric(
      &client,
      (dd_telemetry_client_metric){
          .name = "my_metric",
          .type = METRIC_TYPE_COUNTER,
          .common = true,
          .points = NULL,
          .tags = NULL}
  );
  ASSERT_FALSE(res);

  telemetry_client_release(&client);
}
