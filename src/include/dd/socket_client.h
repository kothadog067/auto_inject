#pragma once

#include <stdbool.h>
#include <stddef.h>

#define TELEMETRY_SOCKET_DEFAULT_PATH "/var/run/datadog/injection/telemetry.sock"
#define TELEMETRY_SOCKET_ENV_VAR "DD_INJECTION_TELEMETRY_SOCKET"

/**
 * @brief Send a datagram to the telemetry socket.
 *
 * Sends `buf` as a single SOCK_DGRAM message to the telemetry Unix domain
 * socket. The socket path is determined by the DD_INJECTION_TELEMETRY_SOCKET
 * environment variable, falling back to TELEMETRY_SOCKET_DEFAULT_PATH.
 *
 * This is fire-and-forget: if the agent is not listening or the socket does
 * not exist, the send fails silently and returns false.
 *
 * @param buf  Pointer to the data to send.
 * @param len  Length of the data in bytes.
 * @return true if the datagram was sent successfully, false otherwise.
 */
bool socket_client_send(const void *buf, size_t len);
