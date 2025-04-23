#define _GNU_SOURCE
#define RUNNING_TESTS

#include <dd/configuration.h>
#include <dd/log.h>
#include "test.h"
#include "utils.h"

// ----------------------------
// Test fixtures
//
struct platform {
    char c;
};

UTEST_F_SETUP(platform) {
    (void)utest_result;  // suppress unused warning
    (void)utest_fixture;  // suppress unused warning
    config_init();
}

UTEST_F_TEARDOWN(platform) {
    (void)utest_result;  // suppress unused warning
    (void)utest_fixture;  // suppress unused warning
}

// ----------------------------
// Tests
// ----------------------------

#define TEST_HOSTNAME "test-hostname"

UTEST_F(platform, hostname) {
    (void)utest_fixture;  // suppress unused warning
    int res = sethostname(TEST_HOSTNAME, sizeof(TEST_HOSTNAME));
    if (res) {
        perror("sethostname");
    }
    platform_init();
    const char *hostname = platform_hostname();
    ASSERT_TRUE(hostname != NULL);
    ASSERT_STREQ(TEST_HOSTNAME, hostname);

}
