#include "http_server.h"

// Windows networking headers - order is important!
#define WIN32_LEAN_AND_MEAN
#include <winsock2.h>
#include <ws2tcpip.h>
#include <windows.h>

#include <stdbool.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

#define BUF_SIZE 8192

typedef struct {
  uint16_t port;
  char *out_buffer;
  size_t max_len;
  HANDLE ready_event;
  SOCKET server_socket;
} http_server_args_t;

static HANDLE server_thread = NULL;
static http_server_args_t server_args;
static char last_http_request[BUF_SIZE];
static bool thread_active = false;
static bool winsock_initialized = false;

static DWORD WINAPI http_server_thread(LPVOID arg) {
  http_server_args_t *args = (http_server_args_t *)arg;

  // Initialize Winsock
  WSADATA wsaData;
  if (WSAStartup(MAKEWORD(2, 2), &wsaData) != 0) {
    fprintf(stderr, "WSAStartup failed\n");
    return 1;
  }
  winsock_initialized = true;

  args->server_socket = socket(AF_INET, SOCK_STREAM, IPPROTO_TCP);
  if (args->server_socket == INVALID_SOCKET) {
    fprintf(stderr, "socket creation failed: %lu\n", (unsigned long)WSAGetLastError());
    WSACleanup();
    return 1;
  }

  BOOL opt = TRUE;
  setsockopt(args->server_socket, SOL_SOCKET, SO_REUSEADDR, (char *)&opt, sizeof(opt));

  struct sockaddr_in addr = {0};
  addr.sin_family = AF_INET;
  addr.sin_port = htons(args->port);
  addr.sin_addr.s_addr = INADDR_ANY;

  if (bind(args->server_socket, (struct sockaddr *)&addr, sizeof(addr)) == SOCKET_ERROR) {
    fprintf(stderr, "bind failed: %lu\n", (unsigned long)WSAGetLastError());
    closesocket(args->server_socket);
    WSACleanup();
    return 1;
  }

  if (listen(args->server_socket, 1) == SOCKET_ERROR) {
    fprintf(stderr, "listen failed: %lu\n", (unsigned long)WSAGetLastError());
    closesocket(args->server_socket);
    WSACleanup();
    return 1;
  }

  SetEvent(args->ready_event);

  SOCKET client_socket = accept(args->server_socket, NULL, NULL);
  if (client_socket != INVALID_SOCKET) {
    int len = recv(client_socket, args->out_buffer, (int)(args->max_len - 1), 0);
    if (len > 0) {
      args->out_buffer[len] = '\0';
    }

    const char *response = "HTTP/1.1 200 OK\r\nContent-Length: 2\r\n\r\nOK";
    send(client_socket, response, (int)strlen(response), 0);

    closesocket(client_socket);
  }

  closesocket(args->server_socket);
  args->server_socket = INVALID_SOCKET;

  WSACleanup();
  winsock_initialized = false;

  return 0;
}

void http_server_run_thread(uint16_t port) {
  if (thread_active) {
    http_server_stop_thread();
  }

  memset(last_http_request, 0, BUF_SIZE);

  memset(&server_args, 0, sizeof(server_args));
  server_args.port = port;
  server_args.out_buffer = last_http_request;
  server_args.max_len = sizeof(last_http_request);
  server_args.server_socket = INVALID_SOCKET;

  server_args.ready_event = CreateEvent(NULL, TRUE, FALSE, NULL);

  if (server_args.ready_event == NULL) {
    fprintf(stderr, "Failed to create synchronization objects\n");
    return;
  }

  server_thread = CreateThread(NULL, 0, http_server_thread, &server_args, 0, NULL);
  if (server_thread == NULL) {
    fprintf(stderr, "CreateThread failed: %lu\n", (unsigned long)GetLastError());
    CloseHandle(server_args.ready_event);
    return;
  }
  thread_active = true;

  WaitForSingleObject(server_args.ready_event, INFINITE);
}

void http_server_stop_thread() {
  if (!thread_active) {
    return;
  }

  if (server_args.server_socket != INVALID_SOCKET) {
    closesocket(server_args.server_socket);
    server_args.server_socket = INVALID_SOCKET;
  }

  WaitForSingleObject(server_thread, INFINITE);
  CloseHandle(server_thread);
  server_thread = NULL;

  CloseHandle(server_args.ready_event);

  thread_active = false;

  if (winsock_initialized) {
    WSACleanup();
    winsock_initialized = false;
  }
}

const char *http_server_get_last_request() {
  return last_http_request;
}
