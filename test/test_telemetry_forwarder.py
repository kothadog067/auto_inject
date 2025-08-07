import pytest

test_cases =  [
        {
            "name": "abort_metric",
            "stdin": """{
   "metadata": {
       "runtime_name": "cpython",
       "runtime_version": "3.12.1",
       "language_name": "python",
       "language_version": "3.12.1",
       "tracer_version": "2.8.3",
       "pid": 1234
   },
   "points": [
      {"name": "library_entrypoint.abort", "tags": ["reason:integration"]},
      {"name": "library_entrypoint.abort.integration", "tags": ["integration:flask", "integration_version:0.28.1"]}
   ]
}""",
            "expected_apm_metrics": [
                {
                    "name": "library_entrypoint.abort",
                    "tags": [
                        "language_name:python",
                        "injector_version:unknown",
                        "platform:host",
                        "reason:integration",
                    ],
                },
                {
                    "name": "library_entrypoint.abort.integration",
                    "tags": [
                        "language_name:python",
                        "injector_version:unknown",
                        "platform:host",
                        "integration:flask",
                        "integration_version:0.28.1",
                        "runtime_name:cpython",
                        "runtime_version:3.12.1",
                    ],
                },
            ],
        },
        {
            "name": "bad_json_metric",
            "stdin": """asdf""",
            "expected_apm_metrics": [
                {
                    "name": "library_entrypoint.injector.error",
                    "tags": [
                        "injector_version:unknown",
                        "platform:host",
                        "reason:json_decode",
                    ],
                },
            ],
        },
        {
            "name": "complete_metric",
            "stdin": """{
   "metadata": {
       "runtime_name": "cpython",
       "runtime_version": "3.12.1",
       "language_name": "python",
       "language_version": "3.12.1",
       "tracer_version": "2.8.3",
       "pid": 1234
   },
   "points": [
      {"name": "library_entrypoint.complete", "tags": ["injection_forced:false"]}
   ]
}""",
            "expected_apm_metrics": [
                {
                    "name": "library_entrypoint.complete",
                    "application": {
                        "service_name": "unknown",
                        "env": "unknown",
                        "tracer_version": "2.8.3",
                        "language_name": "python",
                        "language_version": "3.12.1",
                    },
                    "tags": [
                        "language_name:python",
                        "injector_version:unknown",
                        "platform:host",
                        "runtime_name:cpython",
                        "runtime_version:3.12.1",
                        "injection_forced:false",
                    ],
                },
            ],
        },
    ]

@pytest.mark.parametrize(
    "test",
    test_cases,
    ids=lambda test: test["name"],
)
def test_process(
    build_library_image,
    library_dockerfile,
    test_agent,
    assert_apm_telemetry,
    test,
):
    env = test.get("input_env", [])
    env += ["DD_APM_RECEIVER_SOCKET=/var/run/datadog/apm.socket"]

    # Run the command and capture the output
    logs, err = build_library_image.run(
        ["/opt/datadog/apm/inject/process", "library_entrypoint", test["stdin"]],
        env=env,
    )
    assert logs == ""

    if "expected_apm_metrics" in test:
        assert_apm_telemetry(test["expected_apm_metrics"])

@pytest.mark.parametrize(
    "test",
    test_cases,
    ids=lambda test: test["name"],
)
def test_forwarder(
    build_library_image,
    library_dockerfile,
    test_agent,
    assert_apm_telemetry,
    test,
):
    env = test.get("input_env", [])
    env += ["DD_APM_RECEIVER_SOCKET=/var/run/datadog/apm.socket"]

    # Run the command and capture the output
    logs, err = build_library_image.run(
        ["/opt/datadog/apm/inject/telemetry_forwarder", "library_entrypoint", test["stdin"]],
        env=env,
    )
    assert logs == ""
    assert err == ""

    if "expected_apm_metrics" in test:
        assert_apm_telemetry(test["expected_apm_metrics"])
