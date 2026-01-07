"""
Windows test agent implementation using a simple HTTP server.
"""

import json
import threading
import time
from http.server import BaseHTTPRequestHandler


class TestAgentStore:
    """Thread-safe storage for test agent data."""

    def __init__(self):
        self.telemetry = []
        self.lock = threading.Lock()

    def add_request(self, method, path, headers, body):
        with self.lock:
            if path.endswith("/telemetry/proxy/api/v2/apmtelemetry"):
                try:
                    if body:
                        telemetry_data = json.loads(body)
                        self.telemetry.append(telemetry_data)
                except (json.JSONDecodeError, ValueError):
                    pass

    def clear(self):
        with self.lock:
            self.telemetry.clear()

    def get_telemetry(self):
        with self.lock:
            return list(self.telemetry)


class TestAgentHandler(BaseHTTPRequestHandler):
    """HTTP handler for the test server."""

    agent_store = None  # Will be set by the server

    def log_message(self, format, *args):
        # Disable default HTTP logs to avoid polluting test output
        pass

    def do_POST(self):
        content_length = int(self.headers.get("Content-Length", 0))
        body = (
            self.rfile.read(content_length).decode("utf-8")
            if content_length > 0
            else ""
        )

        if self.agent_store:
            self.agent_store.add_request("POST", self.path, self.headers, body)

        self.send_response(200)
        self.send_header("Content-Type", "application/json")
        self.end_headers()
        self.wfile.write(b'{"status": "ok"}')


class SimpleTestAgentClient:
    """
    Simplified test agent client compatible with TestAgentClient interface.
    Uses local HTTP server and direct data storage.
    """

    __test__ = False

    def __init__(self, host, port, agent_store):
        self.ip = host
        self.port = port
        self.base_url = f"http://{host}:{port}"
        self.agent_store = agent_store

    def clear(self):
        self.agent_store.clear()

    def telemetry(self, clear=False, **kwargs):
        """Retrieve telemetry events."""
        telemetry = self.agent_store.get_telemetry()
        if clear:
            self.clear()
        return telemetry

    def raw_telemetry(self, clear=False):
        """Retrieve raw telemetry requests."""
        raw_reqs = self.requests()
        reqs = []
        for req in raw_reqs:
            if req["url"].endswith("/telemetry/proxy/api/v2/apmtelemetry"):
                reqs.append(req)
        if clear:
            self.clear()
        return reqs

    def wait_for_telemetry_event(self, event_name, clear=False, wait_loops=200):
        """Wait for a specific telemetry event."""
        for i in range(wait_loops):
            try:
                events = self.telemetry(clear=False)
                for event in events:
                    if event.get("request_type") == "message-batch":
                        for message in event.get("payload", []):
                            if message.get("request_type") == event_name:
                                if clear:
                                    self.clear()
                                return message
                    elif event.get("request_type") == event_name:
                        if clear:
                            self.clear()
                        return event
            except Exception:
                pass
            time.sleep(0.01)
        raise AssertionError(f"Telemetry event {event_name!r} not found")

    def wait_for_num_telemetry_event(
        self, event_name, num=1, clear=False, wait_loops=300
    ):
        """Wait for a specific number of telemetry events."""
        for i in range(wait_loops):
            try:
                events = self.telemetry(clear=False)
                payloads = []

                for event in events:
                    if event.get("request_type") == "message-batch":
                        for message in event.get("payload", []):
                            if message.get("request_type") == event_name:
                                payloads.append(message)
                                if len(payloads) == num:
                                    if clear:
                                        self.clear()
                                    return payloads
                    elif event.get("request_type") == event_name:
                        payloads.append(event)
                        if len(payloads) == num:
                            if clear:
                                self.clear()
                            return payloads
            except Exception:
                pass
            time.sleep(0.01)
        raise AssertionError(
            f"Could not find {num} telemetry events of type {event_name!r}"
        )

    def wait_to_start(self, num_tries=10, delay=0.1):
        """Wait for the server to start by checking if it responds."""
        from http.client import HTTPConnection

        for i in range(num_tries):
            try:
                conn = HTTPConnection("127.0.0.1", self.port, timeout=1)
                conn.request("GET", "/")
                conn.getresponse()
                conn.close()
                return  # Server responded, we're good
            except Exception:
                pass
            time.sleep(delay)
        raise Exception(
            f"Test agent did not start in time ({num_tries * delay} seconds)"
        )
