import re
import pytest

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
def test_library_injected(build_library_image, library_dockerfile):
    # Java commands without a jar or module fail with an exit code of 1
    logs, _ = build_library_image.run(
        [
            "bash",
            "-c",
            "java -verbose:class || true",
        ]
    )
    # Assert datadog classes are loaded
    assert "datadog.trace" in logs

@pytest.mark.parametrize(
    "library_dockerfile", [ubuntu_java_image("22.04")], ids=parse_docker_base_image
)
def test_application_works_when_injector_files_are_removed(build_library_image, library_dockerfile):
    logs, _ = build_library_image.run(
        [
            "bash",
            "-c",
            """
            find /opt/datadog-packages/datadog-apm-library-java/stable/ | xargs rm -rf
            java -cp . Sample from auto_inject && echo test_clean_exit
            """,
        ]
    )
    # Assert java process exited cleanly
    assert "test_clean_exit" in logs


# @pytest.mark.parametrize(
#     "library_dockerfile", [ubuntu_java_image("22.04")], ids=parse_docker_base_image
# )
# def test_crash_tracking_scripts_created(build_library_image, library_dockerfile):
#     logs, stderr = build_library_image.run(
#         [
#             "bash",
#             "-c",
#             "java -Ddatadog.slf4j.simpleLogger.defaultLogLevel=debug -Ddd.dogstatsd.start-delay=0 -cp . Sample from auto_inject && ls -la /tmp/datadog/java",
#         ]
#     )
#     # Assert datadog crash tracking was configured
#     assert "dd_crash_uploader_pid" in stderr
#     assert "dd_oome_notifier_pid" in stderr
#     assert "dd_crash_uploader.sh" in logs
#     assert "dd_oome_notifier.sh" in logs


# @pytest.mark.parametrize(
#     "library_dockerfile",
#     [injector_oci_java_migration("22.04")],
#     ids=parse_docker_base_image,
# )
# def test_java_oci_migration(build_library_image, library_dockerfile):
#     logs, _ = build_library_image.run(
#         [
#             "bash",
#             "-c",
#             "java -verbose:class || true",
#         ]
#     )
#     # Assert datadog classes are loaded
#     assert "datadog.trace" in logs


# @pytest.mark.parametrize(
#     "library_dockerfile", [ubuntu_java_image("22.04")], ids=parse_docker_base_image
# )
# def test_mvn_configuration_default(build_library_image, library_dockerfile):
#     logs, stderr = build_library_image.run(
#         [
#             "bash",
#             "-c",
#             "mvn --version",
#         ]
#     )
#     assert (
#         re.search(
#             r"^Picked up JAVA_TOOL_OPTIONS: -javaagent:/opt/datadog-packages/datadog-apm-library-java/\d+(\.\d+){2}/dd-java-agent\.jar -XX:\+IgnoreUnrecognizedVMOptions -XX:OnError=\"/tmp/datadog/java/dd_crash_uploader\.sh %p\" -XX:ErrorFile=/tmp/datadog/java/hs_err_pid_%p\.log -XX:OnOutOfMemoryError=\"/tmp/datadog/java/dd_oome_notifier\.sh %p\"\n",
#             stderr,
#         )
#         is not None
#     )
