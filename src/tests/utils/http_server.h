#pragma once

#include <stddef.h>
#include <stdint.h>

void http_server_run_thread(uint16_t port);
void http_server_stop_thread(void);

const char *http_server_get_last_request(void);
