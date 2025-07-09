import socket


def run_server(host="0.0.0.0", port=8080):
    # Create a TCP socket
    with socket.socket(socket.AF_INET, socket.SOCK_STREAM) as s:
        s.bind((host, port))
        s.listen(1)
        print(f"Serving on http://{host}:{port}")

        while True:
            conn, addr = s.accept()
            with conn:
                request = conn.recv(1024).decode("utf-8")
                print(f"Received request:\n{request}")

                response = (
                    "HTTP/1.1 200 OK\r\n"
                    "Content-Type: text/plain\r\n"
                    "Content-Length: 13\r\n"
                    "\r\n"
                    "Hello, world!"
                )
                conn.sendall(response.encode("utf-8"))


if __name__ == "__main__":
    run_server()
