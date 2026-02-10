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


def java_23_image():
    return f"""
FROM eclipse-temurin:23-jdk-noble
RUN apt-get update && apt-get install -y curl

{DATADOG_INSTALLER_UBUNTU}
{oci_package_language("apm-library-java-package", "latest")}
# Create a sample java class we can test against
RUN echo 'public class NoNativeAccessTest {{ public static void main(String[] args) {{ System.out.println(\"Hello\"); }} }}' > NoNativeAccessTest.java
RUN javac NoNativeAccessTest.java
"""


def java_25_image_with_native_access():
    return f"""
FROM eclipse-temurin:25-jdk-noble
RUN apt-get update && apt-get install -y curl

{DATADOG_INSTALLER_UBUNTU}
{oci_package_language("apm-library-java-package", "latest")}
# Create a sample java class that calls System.loadLibrary() to trigger native access warnings
RUN echo 'public class NativeAccessTest {{ public static void main(String[] args) {{ System.loadLibrary(\"irrelevant-test-library\"); }} }}' > NativeAccessTest.java
RUN javac NativeAccessTest.java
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
            r"^Picked up JAVA_TOOL_OPTIONS: -javaagent:/opt/datadog-packages/datadog-apm-library-java/\d+(\.\d+){2}/dd-java-agent\.jar -XX:\+IgnoreUnrecognizedVMOptions -XX:OnError=\"/tmp/datadog/java/dd_crash_uploader\.sh %p\" -XX:ErrorFile=/tmp/datadog/java/hs_err_pid_%p\.log -XX:OnOutOfMemoryError=\"/tmp/datadog/java/dd_oome_notifier\.sh %p\"",
            stderr,
            re.MULTILINE,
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


# Native Access Warning Tests
# These tests verify that the Java tracer correctly enables native access and suppresses warnings for relevant Java versions.


@pytest.mark.parametrize(
    "library_dockerfile",
    [java_25_image_with_native_access()],
    ids=parse_docker_base_image,
)
def test_native_warning_without_flag(build_library_image, library_dockerfile):
    """
    Test that Java 25 produces warnings when the `--enable-native-access=ALL-UNNAMED` flag is not present.
    For more details, see: https://inside.java/2025/01/03/evolving-default-integrity/
    This test avoids the normal injection flow (which automatically adds the flag) by setting JAVA_TOOL_OPTIONS manually.
    """
    java_agent_path = build_library_image.run(
        [
            "bash",
            "-c",
            "find /opt/datadog-packages/datadog-apm-library-java -name dd-java-agent.jar | head -1",
        ],
    )[0].strip()

    stdout, stderr = build_library_image.run(
        [
            "bash",
            "-c",
            "java -cp . NativeAccessTest",
        ],
        env={
            "JAVA_TOOL_OPTIONS": f"-javaagent:{java_agent_path} -XX:+IgnoreUnrecognizedVMOptions",
            "DD_APM_INSTRUMENTATION_DEBUG": "true",
        },
    )

    combined_output = stdout + "\n" + stderr
    expected_warning = "WARNING: Restricted methods will be blocked in a future release unless native access is enabled"

    assert expected_warning in combined_output, (
        f"Expected to find warning message '{expected_warning}' in output '{combined_output}', but it was not found."
        f"Stdout: {stdout[:1000]}. "
        f"Stderr: {stderr[:1000]}"
    )


@pytest.mark.parametrize(
    "library_dockerfile",
    [java_25_image_with_native_access()],
    ids=parse_docker_base_image,
)
def test_native_no_warning_with_flag(build_library_image, library_dockerfile):
    """
    Test that Java 25 does not produce warnings when the `--enable-native-access=ALL-UNNAMED` flag is present.
    This test uses the normal injection flow which should automatically add the flag.
    """
    stdout, stderr = build_library_image.run(
        [
            "bash",
            "-c",
            "java -cp . NativeAccessTest",
        ],
        env={
            "DD_APM_INSTRUMENTATION_DEBUG": "true",
        },
    )

    combined_output = stdout + "\n" + stderr
    expected_warning = "WARNING: Restricted methods will be blocked in a future release unless native access is enabled"

    assert expected_warning not in combined_output, (
        f"Expected NOT to find warning message '{expected_warning}' in output '{combined_output}' when flag is present, but it was found. "
        f"Stdout: {stdout[:1000]}. "
        f"Stderr: {stderr[:1000]}"
    )

    java_tool_options_output = stdout + "\n" + stderr
    assert "--enable-native-access=ALL-UNNAMED" in java_tool_options_output, (
        f"Expected to find '--enable-native-access=ALL-UNNAMED' flag set in JAVA_TOOL_OPTIONS output '{java_tool_options_output}', but it was not found. "
        f"Stdout: {stdout[:1000]}. "
        f"Stderr: {stderr[:1000]}"
    )


@pytest.mark.parametrize(
    "library_dockerfile",
    [java_23_image()],
    ids=parse_docker_base_image,
)
@pytest.mark.parametrize(
    "new_injection_mode",
    [True, False],
    ids=["new_injection_mode", "old_injection_mode"],
)
def test_java_23_no_native_access_flag_and_no_warning(
    build_library_image, library_dockerfile, new_injection_mode
):
    """
    Test that Java 23 does not get the `--enable-native-access=ALL-UNNAMED` flag
    and does not have the native access warning. The flag and warning should only
    apply to Java 24+.
    """
    stdout, stderr = build_library_image.run(
        [
            "bash",
            "-c",
            "java -cp . NoNativeAccessTest",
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

    combined_output = stdout + "\n" + stderr

    # Check that the native access flag is not present
    assert "--enable-native-access=ALL-UNNAMED" not in combined_output, (
        f"Expected NOT to find '--enable-native-access=ALL-UNNAMED' flag for Java 23, but it was found. "
        f"Stdout: {stdout[:1000]}. "
        f"Stderr: {stderr[:1000]}"
    )

    # Check that the native access warning is not present
    expected_warning = "WARNING: Restricted methods will be blocked in a future release unless native access is enabled"
    assert expected_warning not in combined_output, (
        f"Expected NOT to find warning message '{expected_warning}' for Java 23, but it was found."
        f"Stdout: {stdout[:1000]}. "
        f"Stderr: {stderr[:1000]}"
    )

    # Check that the javaagent is present
    assert "-javaagent:" in combined_output or "dd-java-agent.jar" in combined_output, (
        f"Expected to find javaagent injection for Java 23, but it was not found. "
        f"Stdout: {stdout[:1000]}. "
        f"Stderr: {stderr[:1000]}"
    )


# Java Version Restriction Tests
# These tests verify that Java version restrictions work correctly by setting DD_JAVA_MAX_VERSION_SUPPORTED=23
# and DD_INJECT_FORCE=1 and by testing with Java 23 (should allow) and Java 25 (should block)


@pytest.mark.parametrize(
    "library_dockerfile",
    [java_23_image()],
    ids=parse_docker_base_image,
)
@pytest.mark.parametrize(
    "new_injection_mode",
    [True, False],
    ids=["new_injection_mode", "old_injection_mode"],
)
def test_java_version_23_allowed_when_max_is_23(
    build_library_image, library_dockerfile, new_injection_mode
):
    """
    Test that Java 23 is allowed when DD_JAVA_MAX_VERSION_SUPPORTED=23.
    This tests the version blocking logic by setting max to 23 and verifying Java 23 is not blocked.
    """
    stdout, stderr = build_library_image.run(
        [
            "bash",
            "-c",
            "java -verbose:class || true",
        ],
        env={
            "DD_APM_INSTRUMENTATION_DEBUG": "true",
            "DD_JAVA_MAX_VERSION_SUPPORTED": "23",
            "DD_NEW_INJECTION_MODE": "1" if new_injection_mode else "0",
        },
    )

    combined_output = stdout + "\n" + stderr

    # Verify classes are loaded (injection succeeded)
    assert "datadog.trace" in stdout, (
        f"Expected to find datadog.trace classes loaded for Java 23 when max=23, but they were not found. "
        f"Stdout: {stdout[:1000]}. "
        f"Stderr: {stderr[:1000]}"
    )

    # Verify no blocking error message appears
    blocking_error = "is greater than maximum supported version"
    assert blocking_error not in combined_output, (
        f"Expected NOT to find blocking error message '{blocking_error}' for Java 23 when max=23, but it was found. "
        f"Stdout: {stdout[:1000]}. "
        f"Stderr: {stderr[:1000]}"
    )


@pytest.mark.parametrize(
    "library_dockerfile",
    [java_25_image_with_native_access()],
    ids=parse_docker_base_image,
)
@pytest.mark.parametrize(
    "new_injection_mode",
    [True, False],
    ids=["new_injection_mode", "old_injection_mode"],
)
def test_java_version_25_blocked_when_max_is_23(
    build_library_image, library_dockerfile, new_injection_mode
):
    """
    Test that Java 25 is blocked when DD_JAVA_MAX_VERSION_SUPPORTED=23.
    This tests the version blocking logic by setting max to 23 and verifying Java 25 is blocked.
    """
    stdout, stderr = build_library_image.run(
        [
            "bash",
            "-c",
            "java -verbose:class || true",
        ],
        env={
            "DD_APM_INSTRUMENTATION_DEBUG": "true",
            "DD_JAVA_MAX_VERSION_SUPPORTED": "23",
            "DD_NEW_INJECTION_MODE": "1" if new_injection_mode else "0",
        },
    )

    combined_output = stdout + "\n" + stderr

    # Verify blocking error message appears
    blocking_error = "is greater than maximum supported version"
    assert blocking_error in combined_output, (
        f"Expected to find blocking error message '{blocking_error}' for Java 25 when max=23, but it was found. "
        f"Stdout: {stdout[:1000]}. "
        f"Stderr: {stderr[:1000]}"
    )

    # Verify classes are NOT loaded (injection blocked)
    assert "datadog.trace" not in stdout, (
        f"Expected datadog.trace classes to NOT be loaded for blocked Java 25 when max=23, but they were found. "
        f"Stdout: {stdout[:1000]}. "
        f"Stderr: {stderr[:1000]}"
    )


@pytest.mark.parametrize(
    "library_dockerfile",
    [java_25_image_with_native_access()],
    ids=parse_docker_base_image,
)
@pytest.mark.parametrize(
    "new_injection_mode",
    [True, False],
    ids=["new_injection_mode", "old_injection_mode"],
)
def test_java_version_25_allowed_with_force_when_max_is_23(
    build_library_image, library_dockerfile, new_injection_mode
):
    """
    Test that Java 25 is allowed when DD_JAVA_MAX_VERSION_SUPPORTED=23 and DD_INJECT_FORCE=1.
    This tests that the force flag overrides version blocking.
    """
    stdout, stderr = build_library_image.run(
        [
            "bash",
            "-c",
            "java -verbose:class || true",
        ],
        env={
            "DD_APM_INSTRUMENTATION_DEBUG": "true",
            "DD_JAVA_MAX_VERSION_SUPPORTED": "23",
            "DD_INJECT_FORCE": "1",
            "DD_NEW_INJECTION_MODE": "1" if new_injection_mode else "0",
        },
    )

    combined_output = stdout + "\n" + stderr

    # Verify datadog classes are loaded (injection succeeded with force flag)
    assert "datadog.trace" in stdout, (
        f"Expected to find datadog.trace classes loaded for Java 25 with DD_INJECT_FORCE=1 when max=23, but they were not found. "
        f"Stdout: {stdout[:1000]}. "
        f"Stderr: {stderr[:1000]}"
    )

    # Verify info message and flag appear about force override
    force_info = "exceeds maximum supported version"
    assert force_info in combined_output, (
        f"Expected to find info message containing '{force_info}' for Java 25 with DD_INJECT_FORCE=1 when max=23, but it was not found. "
        f"Stdout: {stdout[:1000]}. "
        f"Stderr: {stderr[:1000]}"
    )

    assert "DD_INJECT_FORCE" in combined_output, (
        f"Expected to find 'DD_INJECT_FORCE' in output for Java 25 with force enabled when max=23, but it was not found. "
        f"Stdout: {stdout[:1000]}. "
        f"Stderr: {stderr[:1000]}"
    )
