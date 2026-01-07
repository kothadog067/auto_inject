import re
import pytest
import platform

from .common import (
    oci_package_language,
    DATADOG_INSTALLER_UBUNTU,
    parse_docker_base_image,
)


def ubuntu_java_image(ubuntu_version):
    return f"""
FROM ubuntu:{ubuntu_version}
RUN apt-get update && apt-get install -y curl default-jdk-headless
RUN apt-get install -y maven

{DATADOG_INSTALLER_UBUNTU}
{oci_package_language("apm-library-java-package", "latest")}
# Create a sample java class we can test against
RUN echo 'public class Sample {{ public static void main(String ... args) {{ System.out.println(\"Hello \" + java.util.Arrays.toString(args)); }} }}' > Sample.java
RUN javac Sample.java
"""


def injector_oci_java_migration(ubuntu_version):
    return f"""
FROM ubuntu:{ubuntu_version}
RUN apt-get update && apt-get install -y default-jre
{DATADOG_INSTALLER_UBUNTU}
{oci_package_language("apm-library-java-package", "latest")}
"""


@pytest.mark.parametrize(
    "library_dockerfile", [ubuntu_java_image("22.04")], ids=parse_docker_base_image
)
@pytest.mark.parametrize(
    "new_injection_mode",
    [True, False],
    ids=["new_injection_mode", "old_injection_mode"],
)
def test_library_injected(build_library_image, library_dockerfile, new_injection_mode):
    # Java commands without a jar or module fail with an exit code of 1
    stdout, stderr = build_library_image.run(
        [
            "bash",
            "-c",
            "java -verbose:class || true",
        ],
        env={
            "DD_APM_INSTRUMENTATION_DEBUG": "true",
            "DD_NEW_INJECTION_MODE": "1" if new_injection_mode else "0",
        },
    )

    if new_injection_mode:
        assert "setting envs using new injection mode" in stderr
    else:
        assert "injection configs match!" in stderr

    # Assert datadog classes are loaded
    assert "datadog.trace" in stdout


@pytest.mark.parametrize(
    "library_dockerfile", [ubuntu_java_image("22.04")], ids=parse_docker_base_image
)
@pytest.mark.parametrize(
    "new_injection_mode",
    [True, False],
    ids=["new_injection_mode", "old_injection_mode"],
)
def test_crash_tracking_scripts_created(
    build_library_image, library_dockerfile, new_injection_mode
):
    stdout, stderr = build_library_image.run(
        [
            "bash",
            "-c",
            "java -Ddatadog.slf4j.simpleLogger.defaultLogLevel=debug -Ddd.dogstatsd.start-delay=0 -cp . Sample from auto_inject && ls -la /tmp/datadog/java",
        ],
        env={
            "DD_APM_INSTRUMENTATION_DEBUG": "true",
            "DD_NEW_INJECTION_MODE": "1" if new_injection_mode else "0",
        },
    )

    if new_injection_mode:
        assert "setting envs using new injection mode" in stderr
    else:
        assert "injection configs match!" in stderr

    # Assert datadog crash tracking was configured
    assert "dd_crash_uploader_pid" in stderr
    assert "dd_oome_notifier_pid" in stderr
    assert "dd_crash_uploader.sh" in stdout
    assert "dd_oome_notifier.sh" in stdout


@pytest.mark.parametrize(
    "library_dockerfile",
    [injector_oci_java_migration("22.04")],
    ids=parse_docker_base_image,
)
@pytest.mark.parametrize(
    "new_injection_mode",
    [True, False],
    ids=["new_injection_mode", "old_injection_mode"],
)
def test_java_oci_migration(
    build_library_image, library_dockerfile, new_injection_mode
):
    stdout, stderr = build_library_image.run(
        [
            "bash",
            "-c",
            "java -verbose:class || true",
        ],
        env={
            "DD_APM_INSTRUMENTATION_DEBUG": "true",
            "DD_NEW_INJECTION_MODE": "1" if new_injection_mode else "0",
        },
    )

    if new_injection_mode:
        assert "setting envs using new injection mode" in stderr
    else:
        assert "injection configs match!" in stderr

    # Assert datadog classes are loaded
    assert "datadog.trace" in stdout


@pytest.mark.parametrize(
    "library_dockerfile", [ubuntu_java_image("22.04")], ids=parse_docker_base_image
)
@pytest.mark.parametrize(
    "new_injection_mode",
    [True, False],
    ids=["new_injection_mode", "old_injection_mode"],
)
def test_mvn_configuration_default(
    build_library_image, library_dockerfile, new_injection_mode
):
    stdout, stderr = build_library_image.run(
        [
            "bash",
            "-c",
            "mvn --version",
        ],
        env={
            "DD_APM_INSTRUMENTATION_DEBUG": "true",
            "DD_NEW_INJECTION_MODE": "1" if new_injection_mode else "0",
        },
    )

    if new_injection_mode:
        assert "setting envs using new injection mode" in stderr
    else:
        assert "injection configs match!" in stderr

    assert (
        re.search(
            r"Picked up JAVA_TOOL_OPTIONS: -javaagent:/opt/datadog-packages/datadog-apm-library-java/\d+(\.\d+){2}/dd-java-agent\.jar -XX:\+IgnoreUnrecognizedVMOptions -XX:OnError=\"/tmp/datadog/java/dd_crash_uploader\.sh %p\" -XX:ErrorFile=/tmp/datadog/java/hs_err_pid_%p\.log -XX:OnOutOfMemoryError=\"/tmp/datadog/java/dd_oome_notifier\.sh %p\"\n",
            stderr,
        )
        is not None
    )


# JVM Version Detection Tests
# These tests verify that we can detect Java version across different JVM vendors and versions


def jvm_version_detection_image(base_image):
    return f"""
FROM {base_image}
"""


# Test parameters: (image, expected_version_pattern, install_requirements)
# Expected version patterns use regex to match version strings
JVM_TEST_IMAGES = [
    # Eclipse Temurin (OpenJDK) - HotSpot JVM
    ("eclipse-temurin:8-jdk", r"1\.8.*"),
    ("eclipse-temurin:11-jdk", r"11\.\d+\.\d+.*"),
    ("eclipse-temurin:17-jdk", r"17\.\d+\.\d+.*"),
    ("eclipse-temurin:21-jdk", r"21\.\d+\.\d+.*"),
    ("eclipse-temurin:25-jdk", r"25\.\d+\.\d+.*"),
    # Amazon Corretto (OpenJDK) - HotSpot JVM
    ("amazoncorretto:8", r"1\.8.*"),
    ("amazoncorretto:11", r"11\.\d+\.\d+.*"),
    ("amazoncorretto:17", r"17\.\d+\.\d+.*"),
    ("amazoncorretto:21", r"21\.\d+\.\d+.*"),
    ("amazoncorretto:25", r"25\.\d+\.\d+.*"),
    # Azul Zulu (OpenJDK) - HotSpot JVM
    ("azul/zulu-openjdk:8", r"1\.8.*"),
    ("azul/zulu-openjdk:11", r"11\.\d+\.\d+.*"),
    ("azul/zulu-openjdk:17", r"17\.\d+\.\d+.*"),
    ("azul/zulu-openjdk:21", r"21\.\d+\.\d+.*"),
    ("azul/zulu-openjdk:25", r"25\.\d+\.\d+.*"),
    # BellSoft Liberica (OpenJDK, Alpine base) - HotSpot JVM
    ("bellsoft/liberica-openjdk-alpine:8", r"1\.8.*"),
    ("bellsoft/liberica-openjdk-alpine:11", r"11\.\d+\.\d+.*"),
    ("bellsoft/liberica-openjdk-alpine:17", r"17\.\d+\.\d+.*"),
    ("bellsoft/liberica-openjdk-alpine:21", r"21\.\d+\.\d+.*"),
    ("bellsoft/liberica-openjdk-alpine:25", r"25\.\d+\.\d+.*"),
    # Microsoft Build of OpenJDK - HotSpot JVM
    ("mcr.microsoft.com/openjdk/jdk:11-ubuntu", r"11\.\d+\.\d+.*"),
    ("mcr.microsoft.com/openjdk/jdk:17-ubuntu", r"17\.\d+\.\d+.*"),
    ("mcr.microsoft.com/openjdk/jdk:21-ubuntu", r"21\.\d+\.\d+.*"),
    ("mcr.microsoft.com/openjdk/jdk:25-ubuntu", r"25\.\d+\.\d+.*"),
    # GraalVM Community Edition - Graal JIT
    ("ghcr.io/graalvm/jdk-community:21", r"21\.\d+\.\d+.*"),
    ("ghcr.io/graalvm/jdk-community:25", r"25\.\d+\.\d+.*"),
    # IBM Semeru Runtime (OpenJ9 JVM)
    ("ibm-semeru-runtimes:open-8-jdk", r"1\.8.*"),
    ("ibm-semeru-runtimes:open-11-jdk", r"11\.\d+\.\d+.*"),
    ("ibm-semeru-runtimes:open-17-jdk", r"17\.\d+\.\d+.*"),
    ("ibm-semeru-runtimes:open-21-jdk", r"21\.\d+\.\d+.*"),
    # IBM Java (legacy J9)
    ("ibmjava:8", r"1\.8.*"),
    ("ibmjava:8-sdk", r"1\.8.*"),
    # Azul Platform Prime (formerly Zing - C4 GC)
    ("azul/prime:8", r"1\.8.*"),
    ("azul/prime:11", r"11\.\d+\.\d+.*"),
    ("azul/prime:17", r"17\.\d+\.\d+.*"),
    ("azul/prime:21", r"21\.\d+\.\d+.*"),
    # SAP Machine
    ("sapmachine:11", r"11\.\d+\.\d+.*"),
    ("sapmachine:17", r"17\.\d+\.\d+.*"),
    ("sapmachine:21", r"21\.\d+\.\d+.*"),
]


def get_jvm_test_images():
    """Returns JVM test images, filtering out ones that should be skipped on arm64"""
    images = JVM_TEST_IMAGES

    # Skip specific distros on arm64
    if platform.machine() in ("aarch64", "arm64"):
        skip_on_arm64_distros = ["ibmjava:8", "sapmachine:11"]
        images = [
            img
            for img in images
            if not any(distro in img[0] for distro in skip_on_arm64_distros)
        ]

    return images


@pytest.mark.parametrize(
    "library_dockerfile,expected_version_pattern",
    [(jvm_version_detection_image(img[0]), img[1]) for img in get_jvm_test_images()],
    ids=[img[0] for img in get_jvm_test_images()],
)
def test_jvm_version_detection(
    build_library_image, library_dockerfile, expected_version_pattern
):
    """
    Test that we can correctly detect the JVM version across different vendors and versions.

    This test verifies that the version detection logic in src/lang/jvm/lang.c correctly
    identifies the JVM version by:
    1. Finding the version string in the .rodata section of the java binary
    2. Parsing the version string according to JEP 322 format (or legacy JDK 8 format)
    3. Reporting the detected version through DD_APM_INSTRUMENTATION_DEBUG logs
    """

    # Run java -version to trigger version detection
    stdout, stderr = build_library_image.run(
        [
            "sh",
            "-c",
            "LD_PRELOAD=/opt/datadog/apm/inject/launcher.preload.so java -version || true",
        ],
        env={
            "DD_APM_INSTRUMENTATION_DEBUG": "true",
            "DD_NEW_INJECTION_MODE": "1",
        },
    )

    combined_output = stdout + "\n" + stderr

    # Check that we detected a Java version matching the expected pattern
    version_pattern = re.compile(
        f"detected language version: '{expected_version_pattern}'"
    )
    assert version_pattern.search(combined_output), (
        f"Expected to find version matching pattern 'detected language version: '{expected_version_pattern}''"
        f"in output.\nStdout:\n{stdout}\n\nStderr:\n{stderr}"
    )
