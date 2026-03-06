import pytest

from .common import (
    language_test_image,
)


@pytest.mark.parametrize(
    "library_dockerfile,cmd,language,language_version",
    [
        (
            language_test_image("python:3.13.5", "python"),
            "python3 webserver.py",
            "python",
            "3.13.5",
        ),
    ],
    ids=["python"],
)
def test_injection_metadata(
    build_library_image, cmd, language, language_version, test_agent
):
    build_library_image.run(
        ["bash", "-c", cmd],
        env={
            "DD_ENTITY_ID": "entity-id",
            "DD_EXTERNAL_ENV": "external-env",
            "DD_AGENT_HOST": test_agent.ip,
            "DD_TRACE_AGENT_PORT": str(test_agent.port),
        },
        detach=True,
    )

    events = test_agent.wait_for_num_telemetry_event("injection-metadata", 2)
    events = sorted(events, key=lambda e: e["payload"]["timestamp_millis"])

    # Ensure we have an event for the injector.
    assert events[0]["payload"]["component"] == "injector"
    assert events[0]["payload"]["result"] == "success"
    assert events[0]["payload"]["result_class"] == "success"
    assert events[0]["payload"]["result_reason"] != ""

    # Ensure we have an event for the tracer.
    assert events[1]["payload"]["component"] == language
    assert events[1]["payload"]["result"] == "success"
    assert events[1]["payload"]["result_class"] == "success"
    assert events[1]["payload"]["result_reason"] != ""

    # ensure our headers are correct
    for r in test_agent.raw_telemetry():
        assert "Datadog-Entity-Id" not in r["headers"]
        assert r["headers"]["Datadog-External-Env"] == "external-env"
