#include <flatbuffers/flatbuffers.h>
#include <flatbuffers/idl.h>
#include <flatbuffers/reflection.h>
#include <flatbuffers/util.h>
#include <flatbuffers/minireflect.h>

#include <iostream>
#include <fstream>
#include <string>
#include <vector>

#include "policy_schema_bfbs.h"  // Contains `schema_policy_bfbs` and `schema_policy_bfbs_len`

int main(int argc, char* argv[]) {
    if (argc < 3) {
        std::cerr << "Usage: " << argv[0] << " '<json_string>' <output.bin>\n";
        return 1;
    }

    const char* json_str = argv[1];
    const char* output_path = argv[2];

    flatbuffers::Parser parser;

    // Load binary schema (.bfbs)
    if (!parser.Deserialize(reinterpret_cast<const uint8_t*>(schema_policy_bfbs), schema_policy_bfbs_len)) {
        std::cerr << "Failed to parse binary schema\n";
        return 1;
    }

    // Parse JSON string
    if (!parser.Parse(json_str)) {
        std::cerr << "Failed to parse JSON: " << parser.error_ << "\n";
        return 1;
    }

    // Write FlatBuffer binary
    std::ofstream out(output_path, std::ios::binary);
    if (!out) {
        std::cerr << "Failed to open output file: " << output_path << "\n";
        return 1;
    }
    out.write(reinterpret_cast<const char*>(parser.builder_.GetBufferPointer()),
              parser.builder_.GetSize());

    return 0;
}
