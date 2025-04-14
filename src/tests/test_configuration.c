#define _DEFAULT_SOURCE
#include "test.h"

#include <dd/configuration.h>
#include <stdlib.h>
#include "../envar.h"

UTEST(envar, get_envar_bool_or_default) {
  bool v;

  // Successful true
  setenv("INJECTOR_TEST", "true", 1);
  GET_ENVAR_BOOL_OR_DEFAULT(v, "INJECTOR_TEST", true);
  EXPECT_TRUE(v);
  setenv("INJECTOR_TEST", "True", 1);
  GET_ENVAR_BOOL_OR_DEFAULT(v, "INJECTOR_TEST", true);
  EXPECT_TRUE(v);
  setenv("INJECTOR_TEST", "TrUe", 1);
  GET_ENVAR_BOOL_OR_DEFAULT(v, "INJECTOR_TEST", false);
  EXPECT_TRUE(v);
  setenv("INJECTOR_TEST", "y", 1);
  GET_ENVAR_BOOL_OR_DEFAULT(v, "INJECTOR_TEST", false);
  EXPECT_TRUE(v);
  setenv("INJECTOR_TEST", "Y", 1);
  GET_ENVAR_BOOL_OR_DEFAULT(v, "INJECTOR_TEST", false);
  EXPECT_TRUE(v);
  setenv("INJECTOR_TEST", "1", 1);
  GET_ENVAR_BOOL_OR_DEFAULT(v, "INJECTOR_TEST", false);
  EXPECT_TRUE(v);

  // Invalid Default false
  setenv("INJECTOR_TEST", "1111", 1);
  GET_ENVAR_BOOL_OR_DEFAULT(v, "INJECTOR_TEST", false);
  EXPECT_FALSE(v);
  setenv("INJECTOR_TEST", "something else", 1);
  GET_ENVAR_BOOL_OR_DEFAULT(v, "INJECTOR_TEST", false);
  EXPECT_FALSE(v);

  // Successful false
  setenv("INJECTOR_TEST", "false", 1);
  GET_ENVAR_BOOL_OR_DEFAULT(v, "INJECTOR_TEST", true);
  EXPECT_FALSE(v);
  setenv("INJECTOR_TEST", "False", 1);
  GET_ENVAR_BOOL_OR_DEFAULT(v, "INJECTOR_TEST", true);
  EXPECT_FALSE(v);
  setenv("INJECTOR_TEST", "FaLsE", 1);
  GET_ENVAR_BOOL_OR_DEFAULT(v, "INJECTOR_TEST", true);
  EXPECT_FALSE(v);
  setenv("INJECTOR_TEST", "n", 1);
  GET_ENVAR_BOOL_OR_DEFAULT(v, "INJECTOR_TEST", true);
  EXPECT_FALSE(v);
  setenv("INJECTOR_TEST", "N", 1);
  GET_ENVAR_BOOL_OR_DEFAULT(v, "INJECTOR_TEST", true);
  EXPECT_FALSE(v);
  setenv("INJECTOR_TEST", "0", 1);
  GET_ENVAR_BOOL_OR_DEFAULT(v, "INJECTOR_TEST", true);
  EXPECT_FALSE(v);

  // Invalid Default true
  setenv("INJECTOR_TEST", "0000", 1);
  GET_ENVAR_BOOL_OR_DEFAULT(v, "INJECTOR_TEST", true);
  EXPECT_TRUE(v);
  setenv("INJECTOR_TEST", "something else", 1);
  GET_ENVAR_BOOL_OR_DEFAULT(v, "INJECTOR_TEST", true);
  EXPECT_TRUE(v);

  // Unset Default
  unsetenv("INJECTOR_TEST");
  GET_ENVAR_BOOL_OR_DEFAULT(v, "INJECTOR_TEST", true);
  EXPECT_TRUE(v);
  GET_ENVAR_BOOL_OR_DEFAULT(v, "INJECTOR_TEST", false);
  EXPECT_FALSE(v);
}

UTEST(envar, get_envar_string_or_default) {
  const char *v;

  setenv("INJECTOR_TEST", "hello", 1);
  GET_ENVAR_STRING_OR_DEFAULT(v, "INJECTOR_TEST", "DEFAULT");
  EXPECT_STREQ("hello", v);

  // Unset default
  unsetenv("INJECTOR_TEST");
  GET_ENVAR_STRING_OR_DEFAULT(v, "INJECTOR_TEST", "DEFAULT");
  EXPECT_STREQ("DEFAULT", v);
}

UTEST(envar, get_envar_uint_or_default) {
  unsigned int i;

  // Valid numbers
  setenv("INJECTOR_TEST", "2", 1);
  GET_ENVAR_UINT_OR_DEFAULT(i, "INJECTOR_TEST", 123);
  EXPECT_EQ(i, (unsigned int)2);
  setenv("INJECTOR_TEST", "200", 1);
  GET_ENVAR_UINT_OR_DEFAULT(i, "INJECTOR_TEST", 123);
  EXPECT_EQ(i, (unsigned int)200);

  // Invalid numbers
  setenv("INJECTOR_TEST", "200hello", 1);
  GET_ENVAR_UINT_OR_DEFAULT(i, "INJECTOR_TEST", 123);
  EXPECT_EQ(i, (unsigned int)123);
  setenv("INJECTOR_TEST", "hello200", 1);
  GET_ENVAR_UINT_OR_DEFAULT(i, "INJECTOR_TEST", 123);
  EXPECT_EQ(i, (unsigned int)123);
  setenv("INJECTOR_TEST", "f00d", 1);  // hex
  GET_ENVAR_UINT_OR_DEFAULT(i, "INJECTOR_TEST", 123);
  EXPECT_EQ(i, (unsigned int)123);
  setenv("INJECTOR_TEST", "10000000000000000000000000000", 1);  // overflow
  GET_ENVAR_UINT_OR_DEFAULT(i, "INJECTOR_TEST", 123);
  EXPECT_EQ(i, (unsigned int)123);

  // Testing typecasting (these should fail to compile)
  // char buf[1024];
  // buf[1023]=0;
  // snprintf(buf, 1023, "%d", (unsigned int)INT_MAX + 1);

  // int x;
  // setenv("INJECTOR_TEST", buf, 1);
  // GET_ENVAR_UINT_OR_DEFAULT(x, "INJECTOR_TEST", 123);
  // printf("X: %d\n", x);
  // EXPECT_EQ(x, (int)123);

  // char x;
  // setenv("INJECTOR_TEST", "1024", 1);
  // GET_ENVAR_UINT_OR_DEFAULT(x, "INJECTOR_TEST", 123);
  // EXPECT_EQ(x, (char)123);
}

UTEST(configuration, is_debug) {
  // true
  setenv("DD_APM_INSTRUMENTATION_DEBUG", "true", 1);
  config_init();
  EXPECT_TRUE(config_is_debug());

  // false
  setenv("DD_APM_INSTRUMENTATION_DEBUG", "false", 1);
  config_init();
  EXPECT_FALSE(config_is_debug());

  // invalid
  setenv("DD_APM_INSTRUMENTATION_DEBUG", "invalid", 1);
  config_init();
  EXPECT_FALSE(config_is_debug());

  // unset
  unsetenv("DD_APM_INSTRUMENTATION_DEBUG");
  config_init();
  EXPECT_FALSE(config_is_debug());
}

UTEST(configuration, is_enabled) {
  // true
  setenv("DD_INSTRUMENT_SERVICE_WITH_APM", "true", 1);
  config_init();
  EXPECT_TRUE(config_is_enabled());

  // false
  setenv("DD_INSTRUMENT_SERVICE_WITH_APM", "false", 1);
  config_init();
  EXPECT_FALSE(config_is_enabled());

  // invalid
  setenv("DD_INSTRUMENT_SERVICE_WITH_APM", "invalid", 1);
  config_init();
  EXPECT_TRUE(config_is_enabled());

  // unset
  unsetenv("DD_INSTRUMENT_SERVICE_WITH_APM");
  config_init();
  EXPECT_TRUE(config_is_enabled());
}

UTEST(configuration, telemetry_is_enabled) {
  // true
  setenv("DD_INSTRUMENTATION_TELEMETRY_ENABLED", "true", 1);
  config_init();
  EXPECT_TRUE(config_telemetry_is_enabled());

  // false
  setenv("DD_INSTRUMENTATION_TELEMETRY_ENABLED", "false", 1);
  config_init();
  EXPECT_FALSE(config_telemetry_is_enabled());

  // invalid
  setenv("DD_INSTRUMENTATION_TELEMETRY_ENABLED", "invalid", 1);
  config_init();
  EXPECT_TRUE(config_telemetry_is_enabled());

  // unset
  unsetenv("DD_INSTRUMENTATION_TELEMETRY_ENABLED");
  config_init();
  EXPECT_TRUE(config_telemetry_is_enabled());
}
