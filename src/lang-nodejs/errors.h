#pragma once

#define NODE_JS_ERROR_CODES                                                    \
  X(NODEJS_OK, "Operaion finished ok!")                                        \
  X(NODEJS_ERROR, "Something wen't wrong")                                     \
  X(NODEJS_VERSION_FAIL, "Failed to get nodejs version")                       \
  X(NODEJS_NO_VERSION_FUNCTION, "napi_get_node_version was not found")
