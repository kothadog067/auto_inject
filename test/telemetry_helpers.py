"""
Shared telemetry test utilities.
"""


def create_apm_telemetry_validator(test_agent):
    """
    Creates an APM telemetry validator function.

    Args:
        test_agent: Test agent client instance

    Returns:
        Validator function that accepts a list of expected metrics
    """

    def _find_series_and_event_for_metric(events, metric_name):
        series = []
        event = None
        for e in events:
            for s in e["payload"]["series"]:
                if s["metric"] == metric_name:
                    series.append(s)
                    event = e

        return (series, event)

    def _assert_series_matches_metric(events, m):
        (series_list, event) = _find_series_and_event_for_metric(events, m["name"])
        if m.get("omitted", False):
            assert len(series_list) == 0, (
                f"Expected metric {m['name']} to not be in telemetry, but it was"
            )
            return

        assert len(series_list) > 0, (
            f"Expected metric {m['name']} not found in telemetry, got {events}"
        )

        # Check the service info
        if "application" in m:
            assert event["application"] == m["application"]

        # Check the host info
        if "host" in m:
            assert event["host"] == m["host"]

        series = series_list[m.get("series_at_idx", 0)]

        if "type" in m:
            assert series["type"] == m["type"], f"Epxected metric type {m['type']}"
        else:
            assert series["type"] == "count"

        if "values" in m:
            for idx, value in enumerate(m["values"]):
                assert series["points"][idx][1] == value
        elif series["type"] == "count":
            assert series["points"][0][1] == 1

        tags = {}
        for tag in series["tags"] or []:
            tags[tag] = True

        # Check the tags
        for t in m.get("tags", []):
            if t.startswith("language_name:"):
                assert event["application"]["language_name"] == t.split(":")[1]
                continue

            assert t in tags, (
                f"Expected tag '{t}' not found in telemetry, got tags {tags}"
            )

    def _assert_apm_telemetry(expected_apm_metrics):
        try:
            test_agent.wait_for_telemetry_event("generate-metrics")
        except AssertionError:
            if len(expected_apm_metrics) == 0:
                # If no metrics are expected, we should not have received any telemetry
                return
            raise

        events = [
            e for e in test_agent.telemetry() if e["request_type"] == "generate-metrics"
        ]

        for m in expected_apm_metrics:
            _assert_series_matches_metric(events, m)

    return _assert_apm_telemetry


def create_apm_no_telemetry_validator(test_agent):
    """
    Creates an APM no-telemetry validator function.

    Args:
        test_agent: Test agent client instance

    Returns:
        Validator function that asserts no telemetry was sent
    """

    def _assert_apm_no_telemetry():
        # Check that no telemetry events were sent
        events = [
            e for e in test_agent.telemetry() if e["request_type"] == "generate-metrics"
        ]

        assert len(events) == 0, (
            f"Expected no telemetry events, but got {len(events)} event(s)"
        )

    return _assert_apm_no_telemetry


def assert_inject_success_not_forced(test_agent):
    """
    Asserts that no inject.success series in telemetry have the injection_forced:true tag.
    Use for successful-injection tests when DD_FORCE_INJECT is not set.
    """
    events = [
        e for e in test_agent.telemetry() if e["request_type"] == "generate-metrics"
    ]
    for e in events:
        for s in e.get("payload", {}).get("series", []):
            if s.get("metric") == "inject.success":
                tags = s.get("tags") or []
                assert "injection_forced:true" not in tags, (
                    "inject.success should not have injection_forced:true when "
                    f"DD_FORCE_INJECT is not set, got tags: {tags}"
                )
