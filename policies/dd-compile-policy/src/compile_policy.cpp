#include <flatbuffers/flatbuffers.h>
#include <flatbuffers/idl.h>
#include <flatbuffers/minireflect.h>
#include <flatbuffers/reflection.h>
#include <flatbuffers/util.h>

#include <fstream>
#include <iostream>
#include <string>
#include <vector>

#include "policy_schema_bfbs.h" // Contains `schema_policy_bfbs` and `schema_policy_bfbs_len`

// Simple argument parser for named parameters
bool get_arg(int argc, char *argv[], const std::string &name,
             std::string &value) {
  for (int i = 1; i < argc - 1; ++i) {
    if (std::string(argv[i]) == name) {
      value = argv[i + 1];
      return true;
    }
  }
  return false;
}

int main(int argc, char *argv[]) {
  std::string json_str;
  std::string json_file;
  std::string output_path;

  if (!get_arg(argc, argv, "--input-json", json_file) ||
      !get_arg(argc, argv, "--output", output_path)) {
    std::cerr << "Usage: " << argv[0]
              << " --input-json '<json_string>' --output <output.bin>" << std::endl;
    return EXIT_FAILURE;
  }

  flatbuffers::Parser parser;

  // Load binary schema (.bfbs)
  if (!parser.Deserialize(reinterpret_cast<const uint8_t *>(schema_policy_bfbs),
                          schema_policy_bfbs_len)) {
    std::cerr << "Failed to parse binary schema\n";
    return EXIT_FAILURE;
  }

  std::cout << json_file << std::endl;
  bool ok = flatbuffers::LoadFile(json_file.c_str(), false, &json_str);
  if (!ok) {
    std::cerr << "failed to open file " << json_file << std::endl;
    return EXIT_FAILURE;
  }

  // Parse JSON string
  if (!parser.ParseJson(json_str.c_str())) {
    std::cerr << "Failed to parse JSON: " << parser.error_ << std::endl;
    return EXIT_FAILURE;
  }

  // Write FlatBuffer binary
  std::ofstream out(output_path, std::ios::binary);
  if (!out) {
    std::cerr << "Failed to open output file: " << output_path << std::endl;
    return EXIT_FAILURE;
  }
  out.write(reinterpret_cast<const char *>(parser.builder_.GetBufferPointer()),
            parser.builder_.GetSize());

  return EXIT_SUCCESS;
}
