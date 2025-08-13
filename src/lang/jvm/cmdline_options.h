#pragma once
#include <stddef.h>

#define OPTION_LEN(opt) {opt, sizeof(opt) - 1, JVM_CMDLINE_NOT_STORED}
#define OPTION_LEN_WITH_ID(opt, id) {opt, sizeof(opt) - 1, id}

typedef enum OptionsToStoreID {
  JVM_CMDLINE_NOT_STORED = 0,
  JVM_CMDLINE_DOPTION,
  JVM_CMDLINE_XMN
} OptionsToStoreID;

typedef struct OptionWithLength {
  const char *option;
  size_t length;
  OptionsToStoreID id;
} OptionWithLength;

/**
 * @brief These were generating by parsing 'java --help, java --help-extra'
 */
// these are followed by a value so we skip them and the following argv if exists.
// NOTE: some of these might later be moved and used as data for evaluation (classpath?)
const OptionWithLength JVM_OPTIONS_WITH_VALUES_LEN[] = {
    OPTION_LEN("-cp"),
    OPTION_LEN("-classpath"),
    OPTION_LEN("--class-path"),
    OPTION_LEN("-p"),
    OPTION_LEN("--module-path"),
    OPTION_LEN("--upgrade-module-path"),
    OPTION_LEN("--add-modules"),
    OPTION_LEN("--describe-module"),
    OPTION_LEN("-d"),
    OPTION_LEN("--patch-module"),
    OPTION_LEN("-agentlib"),
    OPTION_LEN("-agentpath"),
    OPTION_LEN("-javaagent"),
    OPTION_LEN("-splash")
};

// these are exact compare, and we skip them.
const OptionWithLength JVM_BOOLEAN_OPTIONS_LEN[] = {
    OPTION_LEN("--list-modules"),
    OPTION_LEN("--dry-run"),
    OPTION_LEN("--validate-modules"),
    OPTION_LEN("-showversion"),
    OPTION_LEN("--show-version"),
    OPTION_LEN("--show-module-resolution"),
    OPTION_LEN("-X"),
    OPTION_LEN("-esa"),
    OPTION_LEN("-enablesystemassertions"),
    OPTION_LEN("-dsa"),
    OPTION_LEN("-disablesystemassertions"),
    OPTION_LEN("--enable-preview"),
    OPTION_LEN("-Xbatch"),
    OPTION_LEN("-Xcheck:jni"),
    OPTION_LEN("-Xcomp"),
    OPTION_LEN("-Xdebug"),
    OPTION_LEN("-Xdiag"),
    OPTION_LEN("-Xfuture"),
    OPTION_LEN("-Xint"),
    OPTION_LEN("-Xinternalversion"),
    OPTION_LEN("-Xmixed"),
    OPTION_LEN("-Xnoclassgc"),
    OPTION_LEN("-Xrs"),
    OPTION_LEN("-Xshare:auto"),
    OPTION_LEN("-Xshare:off"),
    OPTION_LEN("-Xshare:on"),
    OPTION_LEN("-XshowSettings"),
    OPTION_LEN("-XshowSettings:all"),
    OPTION_LEN("-XshowSettings:locale"),
    OPTION_LEN("-XshowSettings:properties"),
    OPTION_LEN("-XshowSettings:vm"),
    OPTION_LEN("-XshowSettings:system"),
    OPTION_LEN("--disable-@files"),
    OPTION_LEN("-XstartOnFirstThread")
};

// these are tricky, we need to decide if and how to handle them.
const OptionWithLength JVM_SPECIAL_FORMAT_OPTIONS_LEN[] = {
    OPTION_LEN("--add-reads"), OPTION_LEN("--add-exports"), OPTION_LEN("--add-opens"),
    OPTION_LEN("--illegal-access"), OPTION_LEN("--limit-modules")
};

// we check if the option starts with this, if it is we ignore the whole argument.
const OptionWithLength JVM_PREFIX_OPTIONS_LEN[] = {
    /*OPTION_LEN("-D"), we store this one */
    OPTION_LEN("-ea"), OPTION_LEN("-enableassertions"), OPTION_LEN("-da"),
    OPTION_LEN("-disableassertions"),
    /*OPTION_LEN("-Xmn"), we store this one */
    OPTION_LEN("-Xms"), OPTION_LEN("-Xmx"), OPTION_LEN("-Xss"), OPTION_LEN("-Xloggc:"),
    OPTION_LEN("-Xdock:name="), OPTION_LEN("-Xdock:icon=")
};

// anyone of these should short circuit injection
const OptionWithLength JVM_SHORT_CIRCUIT_BREAKER_OPTIONS[] = {
    OPTION_LEN("-?"),           OPTION_LEN("-h"),     OPTION_LEN("-help"),
    OPTION_LEN("--help-extra"), OPTION_LEN("--help"), OPTION_LEN("-version"),
    OPTION_LEN("--version"),
};

const OptionWithLength JVM_OPTIONS_TO_STORE[] = {
    OPTION_LEN_WITH_ID("-D", JVM_CMDLINE_DOPTION),
    OPTION_LEN_WITH_ID("-Xmn", JVM_CMDLINE_XMN),
};
