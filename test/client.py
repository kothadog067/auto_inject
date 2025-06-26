import json
import os
import subprocess
import time
from typing import Any
from typing import List
from typing import cast
import urllib.parse

import requests
import httpx


from ddapm_test_agent.trace import Trace


class TestAgentConnectionError(Exception):
    pass


class TestAgentClientConnector:
    def __init__(self, *args, **kwargs):
        raise NotImplementedError

    def request(self, *args, **kwargs):
        raise NotImplementedError


class TestAgentClientConnectorNetwork:
    def __init__(self, base_url: str, uds_path: str):
        self._base_url = base_url
        self._uds_path = uds_path
        if base_url:
            self._session = requests.Session()
        if uds_path:
            self._session = httpx.Client(transport=httpx.HTTPTransport(uds=uds_path))

    def _url(self, path: str) -> str:
        if self._base_url:
            return urllib.parse.urljoin(self._base_url, path)
        elif self._uds_path:
            sock_name = self._uds_path.split(os.path.sep)[-1]
            return f"http://{sock_name}{path}"

    def request(self, path, **kwargs):
        resp = self._session.get(self._url(path), **kwargs)
        resp.raise_for_status()
        return resp.json()


class TestAgentClientConnectorDocker:
    def __init__(self, container_id: str, port: str):
        self._container_id = container_id
        self._port = port

    def request(self, path, json_resp=True):
        try:
            p = subprocess.run(
                [
                    "docker",
                    "exec",
                    self._container_id,
                    "curl",
                    "-S",
                    f"http://localhost:{self._port}{path}",
                ],
                stdout=subprocess.PIPE,
                stderr=subprocess.PIPE,
                text=True,
                check=True,
            )
            return json.loads(p.stdout) if json_resp else None
        except subprocess.CalledProcessError as e:
            raise TestAgentConnectionError(e.stderr)


class TestAgentClient:
    __test__ = False

    def __init__(
        self, base_url: str, uds_path: str, container_id: str, port: str, ip: str
    ):
        self.ip = ip
        self.port = port
        if container_id and port:
            self._conn = TestAgentClientConnectorDocker(container_id, port)
        else:
            self._conn = TestAgentClientConnectorNetwork(base_url, uds_path)

    def traces(self, clear: bool = False, **kwargs: Any) -> List[Trace]:
        resp = self._conn.request("/test/session/traces", **kwargs)
        if clear:
            self.clear()
        return cast(List[Trace], resp)

    def requests(self, **kwargs: Any) -> List[Any]:
        resp = self._conn.request("/test/session/requests", **kwargs)
        return cast(List[Any], resp)

    def raw_telemetry(self, clear: bool = False) -> List[Any]:
        raw_reqs = self.requests()
        reqs = []
        for req in raw_reqs:
            if req["url"].endswith("/telemetry/proxy/api/v2/apmtelemetry"):
                reqs.append(req)
        if clear:
            self.clear()
        return reqs

    def telemetry(self, clear: bool = False, **kwargs: Any) -> List[Any]:
        resp = self._conn.request("/test/session/apmtelemetry", **kwargs)
        if clear:
            self.clear()
        return cast(List[Any], resp)

    def clear(self, **kwargs: Any) -> None:
        self._conn.request("/test/session/clear", json_resp=False)

    def info(self, **kwargs):
        resp = self._conn.request("/info", **kwargs)
        return resp

    def wait_for_num_traces(
        self, num: int, clear: bool = False, wait_loops: int = 30
    ) -> List[Trace]:
        """Wait for `num` traces to be received from the test agent.

        Returns after the number of traces has been received or raises otherwise after 2 seconds of polling.

        Returned traces are sorted by the first span start time to simplify assertions for more than one trace by knowing that returned traces are in the same order as they have been created.
        """
        num_received = 0
        traces = []
        for i in range(wait_loops):
            try:
                traces = self.traces(clear=False)
            except requests.exceptions.RequestException:
                pass
            else:
                num_received = len(traces)
                if num_received == num:
                    if clear:
                        self.clear()
                    return sorted(traces, key=lambda trace: trace[0]["start"])
            time.sleep(0.1)
        raise ValueError(
            "Number (%r) of traces not available from test agent, got %r:\n%r"
            % (num, num_received, traces)
        )

    def wait_for_num_spans(
        self, num: int, clear: bool = False, wait_loops: int = 30
    ) -> List[Trace]:
        """Wait for `num` spans to be received from the test agent.

        Returns after the number of spans has been received or raises otherwise after 2 seconds of polling.

        Returned traces are sorted by the first span start time to simplify assertions for more than one trace by knowing that returned traces are in the same order as they have been created.
        """
        num_received = None
        for i in range(wait_loops):
            try:
                traces = self.traces(clear=False)
            except Exception:
                pass
            else:
                num_received = 0
                for trace in traces:
                    num_received += len(trace)
                if num_received == num:
                    if clear:
                        self.clear()
                    return sorted(traces, key=lambda trace: trace[0]["start"])
            time.sleep(0.1)
        raise ValueError(
            "Number (%r) of spans not available from test agent, got %r"
            % (num, num_received)
        )

    def wait_for_num_telemetry_event(
        self, event_name: str, num: 1, clear: bool = False, wait_loops: int = 200
    ) -> Any:
        """Wait for and return the given telemetry event from the test agent."""
        for i in range(wait_loops):
            try:
                events = self.telemetry(clear=False)
            except requests.exceptions.RequestException:
                pass
            else:
                payloads = []

                for event in events:
                    if event["request_type"] == "message-batch":
                        for message in event["payload"]:
                            if message["request_type"] == event_name:
                                if clear:
                                    self.clear()

                                payloads.append(message)
                                if len(payloads) == num:
                                    return payloads
                    elif event["request_type"] == event_name:
                        if clear:
                            self.clear()

                        payloads.append(event)
                        if len(payloads) == num:
                            return payloads
            time.sleep(0.01)
        raise AssertionError(
            "Could not find %s telemetry events of type %r" % (num, event_name)
        )

    def wait_for_telemetry_event(
        self, event_name: str, clear: bool = False, wait_loops: int = 200
    ) -> Any:
        """Wait for and return the given telemetry event from the test agent."""
        for i in range(wait_loops):
            try:
                events = self.telemetry(clear=False)
            except requests.exceptions.RequestException:
                pass
            else:
                for event in events:
                    if event["request_type"] == "message-batch":
                        for message in event["payload"]:
                            if message["request_type"] == event_name:
                                if clear:
                                    self.clear()
                                return message
                    elif event["request_type"] == event_name:
                        if clear:
                            self.clear()
                        return event
            time.sleep(0.01)
        raise AssertionError("Telemetry event %r not found" % event_name)

    def wait_to_start(self, num_tries: int = 50, delay: float = 0.1) -> None:
        exc = []
        for i in range(num_tries):
            try:
                self.info()
            except TestAgentConnectionError as e:
                exc.append(e)
                time.sleep(delay)
            else:
                return
        raise TestAgentConnectionError(
            f"Test agent did not start in time ({num_tries * delay} seconds). Got {exc[-1]}"
        )
