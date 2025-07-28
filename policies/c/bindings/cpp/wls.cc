#include "wls.h"

extern "C" {
#include "eval_ctx.h"
#include "evaluator.h"
}

#ifndef _MSC_VER
#include <fstream>
#else
#include <cstdio>
#endif
#include <array>
#include <iostream>

namespace fs = std::filesystem;

namespace datadog::wls {

namespace {

template <typename T, size_t N>
constexpr auto make_empty_array() -> std::array<T, N> {
  std::array<T, N> res;
  res.fill(nullptr);
  return res;
}

// NOTE(@dmehala): Temporary workaround because the API doesn't offer the possibility to store additional context.
auto actions_callback = make_empty_array<ActionFunc, ACTIONS_COUNT>();
auto string_evaluators_callback = make_empty_array<StringEvaluatorFunc, STR_EVAL_COUNT>();
auto numeric_evaluators_callback = make_empty_array<NumericEvaluatorFunc, NUM_EVAL_COUNT>();

EvaluationResult
on_str_evaluator(const char *policy, const StringComparator, const char *ctx, const char *desc, StringEvaluators id) {
  auto callback = string_evaluators_callback[id];
  /*if (callback == nullptr)*/
  /*  return RESULT_ABSTAIN;*/

  return static_cast<EvaluationResult>(callback(policy, ctx, desc));
}

EvaluationResult on_numeric_evaluator(
    const long policy,
    const NumericComparator,
    const long ctx,
    const char *desc,
    ::NumericEvaluators id
) {
  auto callback = numeric_evaluators_callback[id];
  /*if (callback == nullptr)*/
  /*  return RESULT_ABSTAIN;*/

  return static_cast<EvaluationResult>(callback(policy, ctx, desc));
}

policies_errors
on_actions(EvaluationResult result, char *values[], size_t values_len, const char *desc, int action_id) {
  auto callback = actions_callback[action_id];
  /*if (callback == nullptr)*/
  /*  return DD_EUNKNOWN_EVAL_IX;*/

  auto v = std::vector<const char *>{};
  v.reserve(values_len);
  for (auto i = 0; i < values_len; ++i) {
    v.emplace_back(values[i]);
  }

  auto maybe_error = callback(static_cast<Result>(result), v, desc);
  return maybe_error ? static_cast<policies_errors>(*maybe_error) : DD_ESUCCESS;
}

}  // namespace

std::ostream &operator<<(std::ostream &os, Result res) {
  switch (res) {
    case Result::TRUE:
      os << "true";
      break;

    case Result::FALSE:
      os << "false";
      break;

    case Result::ABSTAIN:
      os << "abstain";
      break;
  }
  return os;
}

void init() {
  eval_ctx_init();
}

void set_params(NumericEvaluators evaluator, long value) {
  eval_ctx_set_num_eval_param(static_cast<NumericEvaluators>(evaluator), value);
}

void set_params(NumericEvaluators evaluator, unsigned long value) {
  eval_ctx_set_unum_eval_param(static_cast<NumericEvaluators>(evaluator), value);
}

void set_params(StringEvaluator evaluator, std::string_view value) {
  // TODO: Make sure value ends with `\0`.
  eval_ctx_set_str_eval_param(static_cast<StringEvaluators>(evaluator), value.data());
}

void register_evaluator(StringEvaluator id, StringEvaluatorFunc cb) {
  string_evaluators_callback[static_cast<size_t>(id)] = cb;
  eval_ctx_register_string_evaluator(on_str_evaluator, static_cast<::StringEvaluators>(id));
}

void register_evaluator(NumericEvaluator id, NumericEvaluatorFunc cb) {
  numeric_evaluators_callback[static_cast<size_t>(id)] = cb;
  eval_ctx_register_numeric_evaluator(on_numeric_evaluator, static_cast<::NumericEvaluators>(id));
};

void register_action(Action action, ActionFunc cb) {
  actions_callback[static_cast<size_t>(action)] = cb;
  eval_ctx_register_action(on_actions, static_cast<Actions>(action));
}

std::optional<Result> evaluate_buffer(const std::vector<uint8_t> &buffer) {
  auto res = ::evaluate_buffer((uint8_t *)(buffer.data()));
  (void)res;
  return std::nullopt;
}

#ifdef _MSC_VER
// MSVC is broken ffs.
std::optional<Result> evaluate_buffer_from_file(const std::filesystem::path &filepath) {
  if (!fs::exists(filepath))
    return std::nullopt;

  FILE *file = NULL;
  fopen_s(&file, filepath.string().c_str(), "rb");
  if (!file) {
    return std::nullopt;
  }

  fseek(file, 0, SEEK_END);
  const auto file_size = ftell(file);
  fseek(file, 0, SEEK_SET);

  std::vector<uint8_t> buffer;
  buffer.reserve(file_size);

  const auto read_size = fread(buffer.data(), 1, file_size, file);
  fclose(file);

  if (read_size != file_size) {
    return std::nullopt;
  }

  return evaluate_buffer(buffer);
}
#else
std::optional<Result> evaluate_buffer_from_file(const std::filesystem::path &filepath) {
  if (!fs::exists(filepath))
    return std::nullopt;

  std::ifstream f(filepath, std::ios::binary);
  if (!f.is_open()) {
    return std::nullopt;
  }

  std::vector<uint8_t> buffer(std::istreambuf_iterator<char>(f), {});
  return evaluate_buffer(buffer);
}
#endif

}  // namespace datadog::wls
