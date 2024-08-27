import http.server
import socketserver
from http import HTTPStatus
from ddtrace import tracer

class Handler(http.server.SimpleHTTPRequestHandler):
    @tracer.wrap()
    def do_GET(self):
        self.send_response(HTTPStatus.OK)
        self.end_headers()
        self.wfile.write(b'Hello world')

httpd = socketserver.TCPServer(('', 8080), Handler)
httpd.serve_forever()

