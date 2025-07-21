#include <action.h>
#include <error_codes.h>
#include <evaluator.h>
#include <policy.h>

#include <stdio.h>

int ACTION_INJECT_DENY(BooleanResult res, char *values[], size_t value_len, const char *description, int action_id) {
  printf("demo deny!\n");
  printf("action description: '%s' (id:%d)\n", description, action_id);
  printf("evaluation resut: %s\n", res == RESULT_FALSE  ? "false"
                                   : res == RESULT_TRUE ? "true"
                                                        : "dont-care");
  for (size_t ix = 0; ix < value_len; ++ix) {
    printf("string #%lu: '%s'\n", ix, values[ix]);
  }
  return 0;
}

int ACTION_INJECT_ALLOW(BooleanResult res, char *values[], size_t value_len, const char *description, int action_id) {
  printf("demo allow!\n");
  printf("action description: '%s' (id:%d)\n", description, action_id);
  printf("evaluation resut: %s\n", res == RESULT_FALSE  ? "false"
                                   : res == RESULT_TRUE ? "true"
                                                        : "dont-care");
  for (size_t ix = 0; ix < value_len; ++ix) {
    printf("string #%lu: '%s'\n", ix, values[ix]);
  }
  return 0;
}

BooleanResult EVALUATOR_RUNTIME_LANGUAGE(const char *policy, const StringComparator cmp, const char *ctx, const char* description, StringEvaluators eval_id) {
  printf("demo runtime evaluator\n");
  if (policy && ctx && description) {
    printf("evaluating: '%s' with '%s'\n", policy, ctx);
    printf("comparator: %d\n", cmp);
    printf("description: '%s' (id: %d)\n", description, eval_id);
  }
  return RESULT_TRUE;
}


int main(int argc, char *argv[]) {

  if (argc < 2) {
    fprintf(stderr, "wrong syntax: ./poc <path_to_buffer>\n");
    exit(EXIT_FAILURE);
  }

  printf("opening: '%s'\n", argv[1]);

  // Open the file in binary read mode
  FILE *file = fopen(argv[1], "rb");
  if (!file) {
    perror("Error opening file");
    exit(EXIT_FAILURE);
  }

  // Get the file size
  fseek(file, 0, SEEK_END);
  size_t file_size = (size_t)ftell(file);
  fseek(file, 0, SEEK_SET);

  // Allocate memory to hold the file contents
  uint8_t *buffer = (uint8_t *)malloc(file_size);
  if (!buffer) {
    perror("Memory allocation failed");
    fclose(file);
    exit(EXIT_FAILURE);
  }

  // Read the file into memory
  size_t read_size = fread(buffer, 1, file_size, file);
  fclose(file);

  if (read_size != file_size) {
    perror("Error reading file");
    free(buffer);
    exit(EXIT_FAILURE);
  }

  printf("Successfully read %ld bytes from file\n", file_size);
  eval_ctx_init();
  printf("ctx initialized\n");
  REGISTER_STR_EVAL_PARAM(RUNTIME_LANGUAGE, EVALUATOR_RUNTIME_LANGUAGE, "java");
  // REGISTER_STR_EVAL_PARAM(PROCESS_EXE_PATH, EVALUATOR_RUNTIME_LANGUAGE, "/some/path/to/runtime");
  // use the default evaluator but you have to set the parameter!
  ctx_set_str_eval_param(PROCESS_EXE_PATH, "/some/path/to/runtime");

  ctx_register_action(ACTION_INJECT_DENY, INJECT_DENY);
  ctx_register_action(ACTION_INJECT_ALLOW, INJECT_ALLOW);
  printf("evaluating policies:\n");

  int res = evaluate_buffer(buffer, get_eval_ctx());
  if (res != E_SUCCESS) {
    perror("Error parsing policy as root from buffer!\n");
    exit(EXIT_FAILURE);
  }
  return 0;
}