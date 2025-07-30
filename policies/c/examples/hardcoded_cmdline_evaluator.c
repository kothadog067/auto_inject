#include <action.h>
#include <error_codes.h>
#include <evaluator_default.h>
#include <evaluator.h>
#include <policy.h>
#include <stdio.h>
#include <stdlib.h>

#define DEFAULT_ALLOW_INJECTION RESULT_TRUE

EvaluationResult allow_injection = DEFAULT_ALLOW_INJECTION; // Default to allowing injection

const char* res_to_str(EvaluationResult res) {
    switch (res) {
        case RESULT_FALSE:
        return "RESULT_FALSE";

        case RESULT_TRUE:
        return "RESULT_TRUE";

        case RESULT_ABSTAIN:
        return "RESULT_ABSTAIN";
    }

    return "<unknown>";
}

void set_allow_injection(EvaluationResult res) {
    printf("allow_injection: '%s' -> '%s'\n", res_to_str(allow_injection), res_to_str(res));
    allow_injection = res;
}

// Demo action handler for INJECT_DENY action
policies_errors ACTION_INJECT_DENY(
    EvaluationResult res,
    char *values[],
    size_t value_len,
    const char *description,
    int action_id) {
    printf("Action: DENY [%s][%s][%s]\n", description, dd_wls_ActionId_name((dd_wls_ActionId_enum_t)action_id), res_to_str(res));

    for (size_t ix = 0; ix < value_len; ++ix) {
        printf("  -> Value[%lu]: '%s'\n", ix, values[ix]);
    }

    switch (res) {
        case RESULT_TRUE:
            set_allow_injection(RESULT_FALSE);
            break;
        case RESULT_FALSE:
            // do nothing, it means we didn't really match
            break;
        case RESULT_ABSTAIN:
            // do nothing!
            // set_allow_injection(DEFAULT_ALLOW_INJECTION);
            break;
    }
    return DD_ESUCCESS;
}


policies_errors ACTION_INJECT_ALLOW(
    EvaluationResult res,
    char *values[],
    size_t value_len,
    const char *description,
    int action_id) {
    printf("Action: ALLOW [%s][%s][%s]\n", description, dd_wls_ActionId_name((dd_wls_ActionId_enum_t)action_id), res_to_str(res));

    for (size_t ix = 0; ix < value_len; ++ix) {
        printf("  -> Value[%lu]: '%s'\n", ix, values[ix]);
    }


    switch (res) {
        case RESULT_TRUE:
            set_allow_injection(RESULT_TRUE);
            break;
        case RESULT_FALSE:
            // do nothing, it means we didn't really match
            break;
        case RESULT_ABSTAIN:
            // do whatever the default says
            set_allow_injection(DEFAULT_ALLOW_INJECTION);
            break;
    }

    return DD_ESUCCESS;
}


// Demo evaluator for runtime language detection
EvaluationResult EVALUATOR_RUNTIME_LANGUAGE(
    const char *policy,
    const StringComparator cmp,
    const char *ctx,
    const char *description,
    StringEvaluators eval_id) {
        EvaluationResult res = default_string_evaluator(
        policy, cmp, ctx, description, eval_id
    );
    printf("Debug Evaluator: [%s](%s [%s] %s = %s)[%s]\n", dd_wls_StringEvaluators_name((dd_wls_StringEvaluators_enum_t) eval_id), policy, dd_wls_CmpTypeSTR_name((dd_wls_CmpTypeSTR_enum_t) cmp), ctx, res_to_str(res), description );
    
    return res;
}

static uint8_t *read_file_contents(const char *filepath, size_t *out_size) {
    FILE *file = fopen(filepath, "rb");
    if (!file) {
        perror("Error opening file");
        return NULL;
    }

    // Get file size
    if (fseek(file, 0, SEEK_END) != 0) {
        perror("Error seeking file");
        fclose(file);
        return NULL;
    }
    
    long file_size = ftell(file);
    if (file_size < 0) {
        perror("Error getting file size");
        fclose(file);
        return NULL;
    }
    
    if (fseek(file, 0, SEEK_SET) != 0) {
        perror("Error seeking to start of file");
        fclose(file);
        return NULL;
    }

    // Allocate buffer
    uint8_t *buffer = (uint8_t *)malloc((size_t)file_size);
    if (!buffer) {
        perror("Memory allocation failed");
        fclose(file);
        return NULL;
    }

    // Read file
    size_t bytes_read = fread(buffer, 1, (size_t)file_size, file);
    fclose(file);

    if (bytes_read != (size_t)file_size) {
        perror("Error reading file");
        free(buffer);
        return NULL;
    }

    *out_size = bytes_read;
    return buffer;
}


void init() {
    // Initialize policy evaluation context
    int res = eval_ctx_init();
    if (res != DD_ESUCCESS) {
        eval_ctx_reset();
    }
    set_allow_injection(DEFAULT_ALLOW_INJECTION);
    printf("Evaluation context initialized\n");

    // Register action handlers
    eval_ctx_register_action(ACTION_INJECT_DENY, INJECT_DENY);
    eval_ctx_register_action(ACTION_INJECT_ALLOW, INJECT_ALLOW);
}

policies_errors test_java_classes(const char *classname, uint8_t *buffer) {
    init();
    // Register evaluators and set parameters
    REGISTER_STR_EVAL_PARAM(RUNTIME_LANGUAGE, EVALUATOR_RUNTIME_LANGUAGE, "jvm");
    REGISTER_STR_EVAL_PARAM(RUNTIME_ENTRY_POINT_CLASS, EVALUATOR_RUNTIME_LANGUAGE, classname);


    // Evaluate policy
    printf("test_java_classes ('%s')\n\tEvaluating policies...\n", classname);
    return evaluate_buffer(buffer);

}

policies_errors test_python_entry(const char *entry_file, uint8_t *buffer) {
    init();
    // Register evaluators and set parameters
    REGISTER_STR_EVAL_PARAM(RUNTIME_LANGUAGE, EVALUATOR_RUNTIME_LANGUAGE, "python");
    REGISTER_STR_EVAL_PARAM(RUNTIME_ENTRY_POINT_FILE, EVALUATOR_RUNTIME_LANGUAGE, entry_file);


    // Evaluate policy
    printf("test_python_entry ('%s')\n\tEvaluating policies...\n", entry_file);
    return evaluate_buffer(buffer);

}

policies_errors test_any_bin(const char *filepath, const char *runtime, uint8_t *buffer) {
    init();
    // Register evaluators and set parameters
    REGISTER_STR_EVAL_PARAM(RUNTIME_LANGUAGE, EVALUATOR_RUNTIME_LANGUAGE, runtime);
    REGISTER_STR_EVAL_PARAM(RUNTIME_ENTRY_POINT_FILE, EVALUATOR_RUNTIME_LANGUAGE, filepath);


    // Evaluate policy
    printf("test_any_bin ('%s')\n\tEvaluating policies...\n", filepath);
    return evaluate_buffer(buffer);
}

void print_test_end() {
    printf("Allow injection: %s\n", allow_injection == RESULT_TRUE ? "true" : allow_injection == RESULT_FALSE ? "false" : "dont-care");
    printf("Evaluation completed\n");
    printf("--------------------------------------------------\n");
}

void tests_java_classes(uint8_t *buffer) {
    const char *test_files[] = {
        "org.apache.hadoop.hbase",
        "org.apache.hadoop.hbase.something.someClass",
        "org.apache.hadoop",
        NULL
    };

    for (size_t i = 0; test_files[i] != NULL; i++) {
        printf("Testing binary: %s\n", test_files[i]);
        policies_errors res = test_java_classes(test_files[i], buffer);
        printf("Result for '%s': %s\n", test_files[i],
               res == DD_ESUCCESS ? "Success" : "Failure");
               print_test_end();
    }
}


void tests_python_entry(uint8_t *buffer) {
    const char *test_files[] = {
        "/bin/ls",
        "/usr/bin/python3",
        "/usr/bin/gunicorn",
        "/usr/bin/java",
        NULL
    };

    for (size_t i = 0; test_files[i] != NULL; i++) {
        printf("Testing binary: %s\n", test_files[i]);
        policies_errors res = test_python_entry(test_files[i], buffer);
        printf("Result for '%s': %s\n", test_files[i],
               res == DD_ESUCCESS ? "Success" : "Failure");
        print_test_end();
    }
}

void tests_any_bin(uint8_t *buffer) {
    struct {
        const char *path;
        const char *runtime;
    } test_cases[] = {
        {"/bin/ls", "cpp"},
        {"/sbin/some_java_entry_file", "jvm"}, // although we're not doing java entryfile
        {"/usr/bin/some_unlisted_python_entry_file", "python"},
        {"/usr/bin/should_be_denied_ruby_entry", "ruby"},
        {NULL, NULL}
    };

    for (int i = 0; test_cases[i].path != NULL; i++) {
        printf("Testing binary: %s (runtime: %s)\n", test_cases[i].path, test_cases[i].runtime);
        policies_errors res = test_any_bin(test_cases[i].path, test_cases[i].runtime, buffer);
        printf("Result for '%s'/'%s': %s\n", test_cases[i].path, test_cases[i].runtime,
               res == DD_ESUCCESS ? "Success" : "Failure");
        print_test_end();
    }
}

int main(int argc, char *argv[]) {
    if (argc < 2) {
        fprintf(stderr, "Usage: %s <path_to_policy_file>\n", argv[0]);
        return EXIT_FAILURE;
    }

    // Read policy file
    size_t buffer_size;
    uint8_t *buffer = read_file_contents(argv[1], &buffer_size);
    if (!buffer) {
        return EXIT_FAILURE;
    }
    printf("Successfully read %zu bytes from '%s'\n", buffer_size, argv[1]);

    printf("Starting policy evaluation...\n");

    tests_any_bin(buffer);
    tests_java_classes(buffer);
    tests_python_entry(buffer);

    free(buffer);

    printf("Policy evaluation completed successfully\n");
    return EXIT_SUCCESS;
}
