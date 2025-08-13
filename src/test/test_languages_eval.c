#define _GNU_SOURCE

#include <dd/languages.h>
#include <dd/process.h>
#include "../lang/jvm/cmdline.h"
#include "../lang/python/evals.h"

#include "test.h"
#include "utils.h"

#define VA_ARGV(...) ((char *[]){__VA_ARGS__})

#define PY_TEST(desc, expected, ...)                                                               \
  {.args =                                                                                         \
       {.argc = sizeof((char *[]){__VA_ARGS__}) / sizeof(char *),                                  \
        .argv = VA_ARGV(__VA_ARGS__),                                                              \
        .init = true},                                                                             \
   .expected_result = expected,                                                                    \
   .description = desc}

#define JAVA_TEST(desc, expected, t, ...)                                                          \
  {.args =                                                                                         \
       {.argc = sizeof((char *[]){__VA_ARGS__}) / sizeof(char *),                                  \
        .argv = VA_ARGV(__VA_ARGS__),                                                              \
        .init = true},                                                                             \
   .entrypoint = expected,                                                                         \
   .type = t,                                                                                      \
   .description = desc}

UTEST(language, python_entrypoint_file) {
  struct {
    args_t args;
    const char *expected_result;
    const char *description;
  } tests[] = {
      // OK
      PY_TEST("Empty cmdline, only python executable", NULL, (char *)"python"),

      PY_TEST(
          "python executable with module, no entry file", NULL, (char *)"python", (char *)"-m",
          (char *)"something"
      ),

      PY_TEST(
          "code evaluation, ignore entry file", NULL, (char *)"python", (char *)"-c",
          (char *)"'print(\"hi\")'", (char *)"/path/to/some/file.py"
      ),

      PY_TEST(
          "execute with an option that takes no value", "/path/to/somefile.py", (char *)"python",
          (char *)"-no_arg_option", (char *)"/path/to/somefile.py"
      ),

      PY_TEST(
          "execute with an option that takes value (-X)", "/path/to/somefile.py", (char *)"python",
          (char *)"-X", (char *)"some_opt", (char *)"/path/to/somefile.py"
      ),

      PY_TEST(
          "execute with an option that takes value (-W)", "/path/to/somefile.py", (char *)"python",
          (char *)"-W", (char *)"some_opt", (char *)"/path/to/somefile.py"
      ),

      PY_TEST(
          "one valid option with value and one invalid option with value", NULL, (char *)"python",
          (char *)"-W", (char *)"some_opt", (char *)"-X", (char *)"/path/to/somefile.py"
      ),

      PY_TEST(
          "option with value, module and file", NULL, (char *)"python", (char *)"-W",
          (char *)"some_opt", (char *)"-m", (char *)"some module", (char *)"/path/to/somefile.py"
      ),

  };

  for (size_t i = 0; i < sizeof(tests) / sizeof(tests[0]); i++) {
    python_parse_cmdline(&(tests[i].args));
    const char *evaluated = python_get_entrypoint_file();
    if (!tests[i].expected_result) {
      EXPECT_EQ(tests[i].expected_result, evaluated);
    } else {
      EXPECT_STREQ(tests[i].expected_result, evaluated);
    }
  }
}

typedef enum java_entrypoint {
  JAVA_NONE,
  JAVA_JAR,
  JAVA_CLASS,
  JAVA_MODULE,
  JAVA_SOURCE
} java_entrypoint;

UTEST(language, java_entrypoint_tests) {
  struct {
    args_t args;
    const char *entrypoint;
    java_entrypoint type;
    const char *description;
  } tests[] = {
      // OK
      // some basic cases
      JAVA_TEST("Empty cmdline, only java executable", NULL, JAVA_NONE, (char *)"java"),

      JAVA_TEST(
          "Make sure skip one arg works", "myapp.jar", JAVA_JAR, (char *)"java",
          (char *)"--dry-run", (char *)"-jar", (char *)"myapp.jar"
      ),
      JAVA_TEST(
          "JAR execution with -jar", "myapp.jar", JAVA_JAR, (char *)"java", (char *)"-jar",
          (char *)"myapp.jar"
      ),

      JAVA_TEST(
          "basic class execution", "com.example.Main", JAVA_CLASS, (char *)"java",
          (char *)"com.example.Main"
      ),

      JAVA_TEST(
          "source file with --source", "App.java", JAVA_SOURCE, (char *)"java", (char *)"--source",
          (char *)"App.java"
      ),

      JAVA_TEST(
          "Module execution with -m", "my.mod/Main", JAVA_MODULE, (char *)"java", (char *)"-m",
          (char *)"my.mod/Main"
      ),

      JAVA_TEST(
          "Module execution with --module", "mod/pkg.Main", JAVA_MODULE, (char *)"java",
          (char *)"--module", (char *)"mod/pkg.Main"
      ),

      // options preceeding targets
      JAVA_TEST(
          "Class with -cp", "com.example.Main", JAVA_CLASS, (char *)"java", (char *)"-cp",
          (char *)"libs/*", (char *)"com.example.Main"
      ),

      JAVA_TEST(
          "Module with --module-path", "my.mod/Main", JAVA_MODULE, (char *)"java",
          (char *)"--module-path", (char *)"mods", (char *)"-m", (char *)"my.mod/Main"
      ),

      JAVA_TEST(
          "System properties and class", "com.foo.Bar", JAVA_CLASS, (char *)"java",
          (char *)"-Ddebug=true", (char *)"com.foo.Bar"
      ),

      JAVA_TEST(
          "Complex mix: -cp, -D, -Xmx and class", "pkg.Runner", JAVA_CLASS, (char *)"java",
          (char *)"-Ddebug=true", (char *)"-cp", (char *)"libs/*", (char *)"-Xmx2g",
          (char *)"pkg.Runner"
      ),

      JAVA_TEST(
          "Module + --add-modules", "mod/Runner", JAVA_MODULE, (char *)"java",
          (char *)"--add-modules", (char *)"ALL-MODULE-PATH", (char *)"-m", (char *)"mod/Runner"
      ),

      JAVA_TEST(
          "Source with ignored options", "Main.java", JAVA_SOURCE, (char *)"java", (char *)"-Xint",
          (char *)"--source", (char *)"Main.java"
      ),

      JAVA_TEST(
          "Class after memory tuning", "Hello", JAVA_CLASS, (char *)"java", (char *)"-Xmx1g",
          (char *)"-Xms256m", (char *)"Hello"
      ),

      JAVA_TEST(
          "Class after assertions and GC log", "App", JAVA_CLASS, (char *)"java", (char *)"-ea",
          (char *)"-Xloggc:gc.log", (char *)"App"
      ),

      // options with no values
      JAVA_TEST("java --help", NULL, JAVA_NONE, (char *)"java", (char *)"--help"),

      JAVA_TEST(
          "Multiple options with no value, then class", "Runner", JAVA_CLASS, (char *)"java",
          (char *)"-esa", (char *)"-X", (char *)"Runner"
      ),

      // cmdlines with arguments to the application runnin in the runtime
      JAVA_TEST(
          "JAR with extra args", "tool.jar", JAVA_JAR, (char *)"java", (char *)"-jar",
          (char *)"tool.jar", (char *)"--run-mode", (char *)"safe"
      ),

      JAVA_TEST(
          "test simple class with args: java com.example.Main arg1 arg2", "com.example.Main",
          JAVA_CLASS, (char *)"java", (char *)"com.example.Main", (char *)"arg1", (char *)"arg2"
      ),

      JAVA_TEST(
          "Class with program args", "com.Main", JAVA_CLASS, (char *)"java", (char *)"-cp",
          (char *)"bin", (char *)"com.Main", (char *)"input.txt", (char *)"output.txt"
      ),

      JAVA_TEST(
          "Source with trailing args", "Tool.java", JAVA_SOURCE, (char *)"java", (char *)"--source",
          (char *)"Tool.java", (char *)"arg1", (char *)"arg2"
      ),

      // options with missing values
      JAVA_TEST(
          "Missing value after -cp", NULL, JAVA_CLASS, (char *)"java", (char *)"-cp",
          (char *)"com.Main"
      ),  // -cp with no value, we should skip everything

      JAVA_TEST("Missing target after -jar", NULL, JAVA_NONE, (char *)"java", (char *)"-jar"),

      JAVA_TEST(
          "Only options, no target", NULL, JAVA_NONE, (char *)"java", (char *)"-Xmx1g",
          (char *)"-ea", (char *)"-cp", (char *)"lib"
      ),

      // Unexpected cases
      JAVA_TEST(
          "Unknown but valid executable", "SomeExecutable", JAVA_CLASS, (char *)"java",
          (char *)"-Xint", (char *)"SomeExecutable"
      ),

      JAVA_TEST(
          "Nonsense prefix and class", "Main", JAVA_CLASS, (char *)"java",
          (char *)"-Xunknownoption", (char *)"Main"
      ),

      JAVA_TEST(
          "Module option with missing value", NULL, JAVA_NONE, (char *)"java", (char *)"--module"
      ),

      JAVA_TEST(
          "Prefixed options only", NULL, JAVA_NONE, (char *)"java", (char *)"-Dfoo=bar",
          (char *)"-Xmx1g", (char *)"-Xdock:name=App"
      ),
  };

  for (size_t i = 0; i < sizeof(tests) / sizeof(tests[0]); i++) {
    jvm_parse_cmdline(&(tests[i].args));

    const char *expected = tests[i].entrypoint;
    const char *evaluated = NULL;
    switch (tests[i].type) {
      case JAVA_CLASS:
        evaluated = jvm_get_entrypoint_class();
        EXPECT_EQ((char *)NULL, jvm_get_entrypoint_jar());
        EXPECT_EQ((char *)NULL, jvm_get_entrypoint_module());
        EXPECT_EQ((char *)NULL, jvm_get_entrypoint_source());
        break;

      case JAVA_JAR:
        evaluated = jvm_get_entrypoint_jar();
        EXPECT_EQ((char *)NULL, jvm_get_entrypoint_class());
        EXPECT_EQ((char *)NULL, jvm_get_entrypoint_module());
        EXPECT_EQ((char *)NULL, jvm_get_entrypoint_source());
        break;

      case JAVA_MODULE:
        evaluated = jvm_get_entrypoint_module();
        EXPECT_EQ((char *)NULL, jvm_get_entrypoint_class());
        EXPECT_EQ((char *)NULL, jvm_get_entrypoint_jar());
        EXPECT_EQ((char *)NULL, jvm_get_entrypoint_source());
        break;

      case JAVA_SOURCE:
        evaluated = jvm_get_entrypoint_source();
        EXPECT_EQ((char *)NULL, jvm_get_entrypoint_class());
        EXPECT_EQ((char *)NULL, jvm_get_entrypoint_jar());
        EXPECT_EQ((char *)NULL, jvm_get_entrypoint_module());
        break;

      case JAVA_NONE:
        break;
    }
    if (!expected) {
      EXPECT_EQ(expected, evaluated);
    } else {
      EXPECT_STREQ(expected, evaluated);
    }
  }
}
