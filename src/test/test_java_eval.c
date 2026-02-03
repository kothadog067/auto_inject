#define _GNU_SOURCE

#include <dd/languages.h>
#include <dd/process.h>
#include "../lang/jvm/cmdline.h"

#include "test.h"
#include "utils.h"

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
      {.args = {.argc = 1, .argv = (char *[]){(char *)"java"}},
       .entrypoint = NULL,
       .type = JAVA_NONE,
       .description = "Empty cmdline, only java executable"},

      {.args =
           {.argc = 4,
            .argv = (char *[]){(char *)"java", (char *)"--dry-run", (char *)"-jar",
                               (char *)"myapp.jar"}},
       .entrypoint = "myapp.jar",
       .type = JAVA_JAR,
       .description = "Make sure skip one arg works"},

      {.args = {.argc = 3, .argv = (char *[]){(char *)"java", (char *)"-jar", (char *)"myapp.jar"}},
       .entrypoint = "myapp.jar",
       .type = JAVA_JAR,
       .description = "JAR execution with -jar"},

      {.args = {.argc = 2, .argv = (char *[]){(char *)"java", (char *)"com.example.Main"}},
       .entrypoint = "com.example.Main",
       .type = JAVA_CLASS,
       .description = "basic class execution"},

      {.args =
           {.argc = 3, .argv = (char *[]){(char *)"java", (char *)"--source", (char *)"App.java"}},
       .entrypoint = "App.java",
       .type = JAVA_SOURCE,
       .description = "source file with --source"},

      {.args = {.argc = 3, .argv = (char *[]){(char *)"java", (char *)"-m", (char *)"my.mod/Main"}},
       .entrypoint = "my.mod/Main",
       .type = JAVA_MODULE,
       .description = "Module execution with -m"},

      {.args =
           {.argc = 3,
            .argv = (char *[]){(char *)"java", (char *)"--module", (char *)"mod/pkg.Main"}},
       .entrypoint = "mod/pkg.Main",
       .type = JAVA_MODULE,
       .description = "Module execution with --module"},

      {.args =
           {.argc = 4,
            .argv = (char *[]){(char *)"java", (char *)"-cp", (char *)"libs/*",
                               (char *)"com.example.Main"}},
       .entrypoint = "com.example.Main",
       .type = JAVA_CLASS,
       .description = "Class with -cp"},

      {.args =
           {.argc = 5,
            .argv = (char *[]){(char *)"java", (char *)"--module-path", (char *)"mods",
                               (char *)"-m", (char *)"my.mod/Main"}},
       .entrypoint = "my.mod/Main",
       .type = JAVA_MODULE,
       .description = "Module with --module-path"},

      {.args =
           {.argc = 3,
            .argv = (char *[]){(char *)"java", (char *)"-Ddebug=true", (char *)"com.foo.Bar"}},
       .entrypoint = "com.foo.Bar",
       .type = JAVA_CLASS,
       .description = "System properties and class"},

      {.args =
           {.argc = 6,
            .argv = (char *[]){(char *)"java", (char *)"-Ddebug=true", (char *)"-cp",
                               (char *)"libs/*", (char *)"-Xmx2g", (char *)"pkg.Runner"}},
       .entrypoint = "pkg.Runner",
       .type = JAVA_CLASS,
       .description = "Complex mix: -cp, -D, -Xmx and class"},

      {.args =
           {.argc = 5,
            .argv = (char *[]){(char *)"java", (char *)"--add-modules", (char *)"ALL-MODULE-PATH",
                               (char *)"-m", (char *)"mod/Runner"}},
       .entrypoint = "mod/Runner",
       .type = JAVA_MODULE,
       .description = "Module + --add-modules"},

      {.args =
           {.argc = 4,
            .argv = (char *[]){(char *)"java", (char *)"-Xint", (char *)"--source",
                               (char *)"Main.java"}},
       .entrypoint = "Main.java",
       .type = JAVA_SOURCE,
       .description = "Source with ignored options"},

      {.args =
           {.argc = 4,
            .argv =
                (char *[]){(char *)"java", (char *)"-Xmx1g", (char *)"-Xms256m", (char *)"Hello"}},
       .entrypoint = "Hello",
       .type = JAVA_CLASS,
       .description = "Class after memory tuning"},

      {.args =
           {.argc = 4,
            .argv =
                (char *[]){(char *)"java", (char *)"-ea", (char *)"-Xloggc:gc.log", (char *)"App"}},
       .entrypoint = "App",
       .type = JAVA_CLASS,
       .description = "Class after assertions and GC log"},

      {.args = {.argc = 2, .argv = (char *[]){(char *)"java", (char *)"--help"}},
       .entrypoint = NULL,
       .type = JAVA_NONE,
       .description = "java --help"},

      {.args =
           {.argc = 4,
            .argv = (char *[]){(char *)"java", (char *)"-esa", (char *)"-X", (char *)"Runner"}},
       .entrypoint = "Runner",
       .type = JAVA_CLASS,
       .description = "Multiple options with no value, then class"},

      {.args =
           {.argc = 4,
            .argv = (char *[]){(char *)"java", (char *)"-jar", (char *)"tool.jar",
                               (char *)"--run-mode", (char *)"safe"}},
       .entrypoint = "tool.jar",
       .type = JAVA_JAR,
       .description = "JAR with extra args"},

      {.args =
           {.argc = 4,
            .argv = (char *[]){(char *)"java", (char *)"com.example.Main",
                               (char *)"arg1", (char *)"arg2"}},
       .entrypoint = "com.example.Main",
       .type = JAVA_CLASS,
       .description = "test simple class with args: java com.example.Main arg1 arg2"},

      {.args =
           {.argc = 5,
            .argv = (char *[]){(char *)"java", (char *)"-cp", (char *)"bin", (char *)"com.Main",
                               (char *)"input.txt", (char *)"output.txt"}},
       .entrypoint = "com.Main",
       .type = JAVA_CLASS,
       .description = "Class with program args"},

      {.args =
           {.argc = 4,
            .argv = (char *[]){(char *)"java", (char *)"--source", (char *)"Tool.java",
                               (char *)"arg1", (char *)"arg2"}},
       .entrypoint = "Tool.java",
       .type = JAVA_SOURCE,
       .description = "Source with trailing args"},

      {.args = {.argc = 3, .argv = (char *[]){(char *)"java", (char *)"-cp", (char *)"com.Main"}},
       .entrypoint = NULL,
       .type = JAVA_CLASS,
       .description = "Missing value after -cp"},

      {.args = {.argc = 2, .argv = (char *[]){(char *)"java", (char *)"-jar"}},
       .entrypoint = NULL,
       .type = JAVA_NONE,
       .description = "Missing target after -jar"},

      {.args =
           {.argc = 4,
            .argv = (char *[]){(char *)"java", (char *)"-Xmx1g", (char *)"-ea", (char *)"-cp",
                               (char *)"lib"}},
       .entrypoint = NULL,
       .type = JAVA_NONE,
       .description = "Only options, no target"},

      {.args =
           {.argc = 3,
            .argv = (char *[]){(char *)"java", (char *)"-Xint", (char *)"SomeExecutable"}},
       .entrypoint = "SomeExecutable",
       .type = JAVA_CLASS,
       .description = "Unknown but valid executable"},

      {.args =
           {.argc = 3,
            .argv = (char *[]){(char *)"java", (char *)"-Xunknownoption", (char *)"Main"}},
       .entrypoint = "Main",
       .type = JAVA_CLASS,
       .description = "Nonsense prefix and class"},

      {.args = {.argc = 2, .argv = (char *[]){(char *)"java", (char *)"--module"}},
       .entrypoint = NULL,
       .type = JAVA_NONE,
       .description = "Module option with missing value"},

      {.args =
           {.argc = 4,
            .argv = (char *[]){(char *)"java", (char *)"-Dfoo=bar", (char *)"-Xmx1g",
                               (char *)"-Xdock:name=App"}},
       .entrypoint = NULL,
       .type = JAVA_NONE,
       .description = "Prefixed options only"},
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
