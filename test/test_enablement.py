import pytest
import msgpack

from .test_python import ubuntu_python_image
from .common import (
    parse_docker_base_image,
)


@pytest.mark.parametrize(
    "library_dockerfile", [ubuntu_python_image("22.04")], ids=parse_docker_base_image
)
@pytest.mark.parametrize(
    "test",
    [
        {
            "name": "simple_allow",
            "rules": {
                "version": "1",
            },
            "invocation": "python3 -c 'import ddtrace' || true",
            "outcome": "MatchAllow",
        },
        {
            "name": "simple_block",
            "rules": {"version": "1", "default": "block"},
            "invocation": "python3 -c 'import ddtrace' || true",
            "outcome": "MatchBlock",
        },
        {
            "name": "wildcard_exe_rule",
            "rules": {
                "version": "1",
                "default": "block",
                "rules": [
                    {
                        "outcome": "allow",
                        "conditions": [
                            {
                                "property": "exe_filename",
                                "operator": {
                                    "type": "wildcard_match",
                                    "value": "python3*",
                                },
                            }
                        ],
                    }
                ],
            },
            "invocation": "python3 -c 'import ddtrace' || true",
            "outcome": "MatchAllow",
        },
        {
            "name": "wildcard_exe_rule",
            "rules": {
                "version": "1",
                "default": "block",
                "rules": [
                    {
                        "outcome": "allow",
                        "conditions": [
                            {
                                "property": "exe_filename",
                                "operator": {
                                    "type": "wildcard_match",
                                    "value": "python3*",
                                },
                            }
                        ],
                    }
                ],
            },
            "invocation": "python3 -c 'import ddtrace' || true",
            "outcome": "MatchAllow",
        },
        {
            "name": "wildcard_exe_rule",
            "rules": {
                "version": "1",
                "default": "block",
                "rules": [
                    {
                        "outcome": "allow",
                        "conditions": [
                            {
                                "property": "exe_filename",
                                "operator": {
                                    "type": "wildcard_match",
                                    "value": "python3*",
                                },
                            }
                        ],
                    }
                ],
            },
            "invocation": "python3 -c 'import ddtrace' || true",
            "outcome": "MatchAllow",
        },
        {
            "name": "wildcard_arguments_rule",
            "rules": {
                "version": "1",
                "default": "block",
                "rules": [
                    {
                        "outcome": "allow",
                        "conditions": [
                            {
                                "property": "detected_language",
                                "operator": {
                                    "type": "exact_match",
                                    "value": "python",
                                },
                            },
                            {
                                "property": "arguments",
                                "operator": {
                                    "type": "wildcard_match",
                                    "value": "*-m foo.bar*",
                                },
                            }
                        ],
                    }
                ],
            },
            "invocation": "python3 -m foo.bar || true",
            "outcome": "MatchAllow",
        },
    ],
    ids=lambda t: t["name"],
)
def test_ssi_rules_enablement(build_library_image, library_dockerfile, test):
    serialized_rules: bytes = msgpack.packb(test["rules"])
    serialized_rules_hex = "".join((f"\\x{b:02x}" for b in serialized_rules))
    raw_logs: bytes = build_library_image.run(
        [
            "bash",
            "-c",
            f"""
            mkdir -p /etc/datadog-packages/datadog-apm-inject/stable
            echo -ne '{serialized_rules_hex}' > /etc/datadog-packages/datadog-apm-inject/stable/injector.msgpack
            {test['invocation']}
        """,
        ],
        env={
            "DD_APM_INSTRUMENTATION_DEBUG": "true",
        },
    )
    logs: str = raw_logs.decode()
    assert "ssi enablement rules outcome" in logs
    outcome = next(
        (line for line in logs.splitlines() if "ssi enablement rules outcome" in line)
    )
    assert test["outcome"] in outcome
