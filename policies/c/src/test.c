#include <action.h>
#include <error_codes.h>
#include <evaluator.h>
#include <policy.h>

#include <stdio.h>

int ACTION_INJECT_DENY(BooleanResult res, flatbuffers_string_vec_t values_vec) {
  printf("demo deny!\n");
  printf("evaluation resut: %s\n", res == RESULT_FALSE  ? "false"
                                   : res == RESULT_TRUE ? "true"
                                                        : "dont-care");
  for (size_t ix = 0; ix < flatbuffers_vec_len(values_vec); ++ix) {
    printf("string #%lu: '%s'\n", ix,
           flatbuffers_string_vec_at(values_vec, ix));
  }
  return 0;
}

BooleanResult EVALUATOR_RUNTIME_LANGUAGE(ns(StrEvaluator_table_t) eval,
                                         const char *param) {
  printf("demo runtime evaluator\n");
  if (eval) {
    printf("evaluating: '%s' with '%s'\n", dd_wls_StrEvaluator_value(eval),
           param);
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
<<<<<<< HEAD
<<<<<<< HEAD
  REGISTER_STR_EVAL_PARAM(RUNTIME_LANGUAGE, EVALUATOR_RUNTIME_LANGUAGE, "java");
  // REGISTER_STR_EVAL_PARAM(PROCESS_EXE_PATH, EVALUATOR_RUNTIME_LANGUAGE, "/some/path/to/runtime");
  // use the default evaluator but you have to set the parameter!
  ctx_set_str_eval_param(PROCESS_EXE_PATH, "/some/path/to/runtime");
=======
  REGISTER_EVAL_PARAM(RUNTIME_LANGUAGE, EVALUATOR_RUNTIME_LANGUAGE, "java");
  REGISTER_EVAL_PARAM(PROCESS_EXE_PATH, EVALUATOR_RUNTIME_LANGUAGE, "/some/path/to/runtime");
>>>>>>> 69705897 (INPLAT-681 added test reader for policies in C)
=======
  REGISTER_STR_EVAL_PARAM(RUNTIME_LANGUAGE, EVALUATOR_RUNTIME_LANGUAGE, "java");
  REGISTER_STR_EVAL_PARAM(PROCESS_EXE_PATH, EVALUATOR_RUNTIME_LANGUAGE, "/some/path/to/runtime");
>>>>>>> fb50da69 (INPLAT-680 include a faltbuffers writer in GO - can be used as a base for converting hardcoded\requirements.json to faltbuffers)
  ctx_register_action(ACTION_INJECT_DENY, INJECT_DENY);
  printf("evaluating policies:\n");

  int res = evaluate_buffer(buffer, get_ctx());
  if (res != E_SUCCESS) {
    perror("Error parsing policy as root from buffer!\n");
    exit(EXIT_FAILURE);
  }
  return 0;
}