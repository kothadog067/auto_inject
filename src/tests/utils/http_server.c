#include "http_server.h"
#include <netinet/in.h>
#include <pthread.h>
#include <stdbool.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <unistd.h>

#define BUF_SIZE 8192

typedef struct {
  uint16_t port;
  char *out_buffer;
  size_t max_len;
  pthread_mutex_t mutex;
  pthread_cond_t cond;
  bool server_ready;
  int server_fd;
  volatile bool running;
} http_server_args_t;

static pthread_t server_thread;
static http_server_args_t server_args;
static char last_http_request[BUF_SIZE];
static bool thread_active = false;

static void *http_server_thread(void *arg) {
  http_server_args_t *args = (http_server_args_t *)arg;

  args->server_fd = socket(AF_INET, SOCK_STREAM, 0);
  if (args->server_fd < 0) {
    perror("socket creation failed");
    return NULL;
  }

  int opt = 1;
  setsockopt(args->server_fd, SOL_SOCKET, SO_REUSEADDR, &opt, sizeof(opt));

  struct sockaddr_in addr = {0};
  addr.sin_family = AF_INET;
  addr.sin_port = htons(args->port);
  addr.sin_addr.s_addr = INADDR_ANY;

  if (bind(args->server_fd, (struct sockaddr *)&addr, sizeof(addr)) < 0) {
    perror("bind failed");
    close(args->server_fd);
    return NULL;
  }

  if (listen(args->server_fd, 1) < 0) {
    perror("listen failed");
    close(args->server_fd);
    return NULL;
  }

  pthread_mutex_lock(&args->mutex);
  args->server_ready = true;
  pthread_cond_signal(&args->cond);
  pthread_mutex_unlock(&args->mutex);

  int client_fd = accept(args->server_fd, NULL, NULL);
  if (client_fd >= 0) {
    ssize_t len = read(client_fd, args->out_buffer, args->max_len - 1);
    if (len > 0) {
      args->out_buffer[len] = '\0';
    }

    const char *response = "HTTP/1.1 200 OK\r\nContent-Length: 2\r\n\r\nOK";
    write(client_fd, response, strlen(response));

    close(client_fd);
  }

  close(args->server_fd);
  args->server_fd = -1;

  return NULL;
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
  server_args.server_ready = false;
  server_args.server_fd = -1;
  server_args.running = true;

  pthread_mutex_init(&server_args.mutex, NULL);
  pthread_cond_init(&server_args.cond, NULL);

  if (pthread_create(&server_thread, NULL, http_server_thread, &server_args) != 0) {
    perror("pthread_create failed");
    return;
  }
  thread_active = true;

  pthread_mutex_lock(&server_args.mutex);
  while (!server_args.server_ready && server_args.running) {
    pthread_cond_wait(&server_args.cond, &server_args.mutex);
  }
  pthread_mutex_unlock(&server_args.mutex);
}

void http_server_stop_thread(void) {
  if (!thread_active) {
    return;
  }

  if (server_args.server_fd >= 0) {
    close(server_args.server_fd);
    server_args.server_fd = -1;
  }

  pthread_join(server_thread, NULL);

  pthread_mutex_destroy(&server_args.mutex);
  pthread_cond_destroy(&server_args.cond);

  thread_active = false;
}

const char *http_server_get_last_request(void) {
  return last_http_request;
}
