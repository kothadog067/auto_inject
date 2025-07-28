#include "wls.h"

#include <iostream>

namespace wls = datadog::wls;

int main(int argc, char *argv[]) {
  if (argc < 2) {
    std::cerr << "wrong syntax: " << argv[0] << " <BUFFER_FILE>\n";
    return 1;
  }

  wls::init();

  // NOTE: should we call these parameters instead of evaluator?
  // TODO:
  //  - overload set_params with all the evaluator type.
  //  - add `ctx` to func ptr to allow idiomatic C++.
  //  - search flatcc deps in CMake.
  //
  // How about:
  // wls::Parameters params;
  // params.insert(wls::param::runtime_language, "cpp");
  //
  // wls::Evaluators evaluators;
  // evaluators.insert(wls::evaluator::runtime_language, [](...) {});
  //
  // wls::Actions actions;
  // actions.insert(wls::decision::inject_allow, [](...) {});
  //
  // auto maybe_err = wls::init(params, evaluators, actions)
  // if (maybe_err) ...
  //
  // Why?
  //  it enforces an init everytime any of these arguments are updated. That will be less
  //  error-prone.
  wls::set_params(wls::StringEvaluator::RUNTIME_LANGUAGE, "cpp");
  wls::set_params(wls::StringEvaluator::PROCESS_EXE_PATH, argv[0]);

  wls::register_evaluator(
      wls::StringEvaluator::PROCESS_EXE_PATH,
      [](const char *policy, const char *ctx, const char *description) {
        std::cout << "demo runtime evaluator\n";
        if (policy && ctx && description) {
          std::cout << "evaluating: '" << policy << "' with '" << ctx << "'\n"
                    << "description: '" << description << "' (id: PROCESS_EXE_PATH)\n";
        }
        return wls::Result::TRUE;
      }
  );

  wls::register_action(
      wls::Action::INJECT_DENY,
      [](wls::Result result, const std::vector<const char *> &values,
         const char *description) -> std::optional<wls::Error> {
        std::cout << "demo deny!\n"
                  << "action description: '" << description << "' (id:INJECT_DENY)\n"
                  << "evaluation result: " << result << "\n";
        for (auto v : values) {
          std::cout << "string: '" << v << "'\n";
        }
        return std::nullopt;
      }
  );
  wls::register_action(
      wls::Action::INJECT_ALLOW,
      [](wls::Result result, const std::vector<const char *> &values,
         const char *description) -> std::optional<wls::Error> {
        std::cout << "demo allow!\n"
                  << "action description: '" << description << "' (id: INJECT_ALLOW) \n"
                  << "evaluation result: " << result << "\n";
        for (auto v : values) {
          std::cout << "string: '" << v << "'\n";
        }
        return std::nullopt;
      }
  );

  if (auto maybe_errors = wls::evaluate_buffer_from_file(argv[1]); maybe_errors) {
    std::cout << "Error parsing policy as root from buffer!\n";
    return 1;
  }

  // NOTE: I'd rather get a list of policies and handle myself multithreading
  // instead of letting the library do it one at the time.
  // NOTE: Remove action, no need for the library to do the action actually.
  return 0;
}
