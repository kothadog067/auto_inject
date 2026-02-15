import os
import re

DD_REGISTRY = "registry.ddbuild.io/images/mirror"


def get_registry():
    return os.environ.get("DD_TEST_REGISTRY", DD_REGISTRY)


def get_ghcr_registry():
    return os.environ.get("DD_TEST_REGISTRY_GHCR", DD_REGISTRY)


def get_microsoft_registry():
    return os.environ.get("DD_TEST_REGISTRY_MICROSOFT", DD_REGISTRY)


DATADOG_INSTALLER_UBUNTU = """
RUN apt-get update
RUN apt-get install -y curl
# DD_APM_INSTRUMENTATION_LIBRARIES='none' is a trick to install no library, it's done later in tests
RUN DD_APM_INSTRUMENTATION_ENABLED=host DD_APM_INSTRUMENTATION_LIBRARIES='none' DD_NO_AGENT_INSTALL=true bash -c "$(curl -L https://s3.amazonaws.com/dd-agent/scripts/install_script_agent7.sh)"
RUN ln -s /opt/datadog-packages/run/datadog-installer-ssi /usr/bin/datadog-installer
RUN datadog-installer remove datadog-apm-inject # We don't want to install the injector, it's done later in tests
"""

DATADOG_INSTALLER_FEDORA = """
RUN yum update -y
RUN yum install -y curl
# DD_APM_INSTRUMENTATION_LIBRARIES='none' is a trick to install no library, it's done later in tests
RUN DD_APM_INSTRUMENTATION_ENABLED=host DD_APM_INSTRUMENTATION_LIBRARIES='none' DD_NO_AGENT_INSTALL=true bash -c "$(curl -L https://s3.amazonaws.com/dd-agent/scripts/install_script_agent7.sh)"
RUN ln -s /opt/datadog-packages/run/datadog-installer-ssi /usr/bin/datadog-installer
RUN datadog-installer remove datadog-apm-inject # We don't want to install the injector, it's done later in tests
"""

DOTNET_PRINT_ENV_BUILD = f"""
FROM {get_microsoft_registry()}/dotnet/sdk:8.0 AS dotnet-printenv-build
WORKDIR /app

RUN echo 'using System; using System.Collections;' > Program.cs && \
    echo 'class Program {{ static void Main() {{' >> Program.cs && \
    echo '    foreach (DictionaryEntry de in Environment.GetEnvironmentVariables())' >> Program.cs && \
    echo '        Console.WriteLine($"{{de.Key}}={{de.Value}}");' >> Program.cs && \
    echo '}}}}' >> Program.cs

RUN dotnet new console -o /app/project && \
    mv Program.cs /app/project/Program.cs
RUN cd /app/project && dotnet publish -c Release -r linux-`uname -m | sed 's/x86_64/x64/g' | sed 's/amd64/x64/g' | sed 's/aarch64/arm64/g'` --self-contained true -p:PublishSingleFile=true -p:InvariantGlobalization=true -o /app/bin
"""

DOTNET_PRINT_ENV_COPY = """
COPY --from=dotnet-printenv-build /app/bin/project /usr/local/bin/dotnet-printenv
RUN chmod +x /usr/local/bin/dotnet-printenv
"""

RUBY_PRINT_ENV = """
RUN apt-get update
RUN apt-get install -y ruby
RUN echo 'ENV.each { |k, v| puts "#{k}=#{v}" }'> /usr/local/bin/ruby-printenv
"""


def language_test_image(image, lang, memfd_filename="/memfd:dd_language_detected"):
    language_package = oci_package_language(f"apm-library-{lang}-package", "latest")
    return f"""
    FROM {get_registry()}/{image}

    {DATADOG_INSTALLER_UBUNTU}
    {language_package}

    ENV MEMFD_FILENAME "{memfd_filename}"

    WORKDIR /test_case
    COPY ./test/scripts/memfd_check.* .

    {additional_language_setup(lang)}
    """


def additional_language_setup(lang):
    if lang == "java":
        return """
        RUN javac memfd_check.java
        """

    return ""


def oci_package_language(package: str, tag: str):
    if re.fullmatch(r"\d+(\.\d+){2}", tag):
        tag += "-1"
    return f"""
RUN datadog-installer install oci://install.datadoghq/{package}:{tag}
"""


def parse_docker_base_image(dockerfile):
    return dockerfile.strip().split("\n")[0].split(" ")[1]


def extract_message(line: str):
    """
    Extract the message portion of a datadog_preload_hook log line.
    Everything before the final ']' after the pid is ignored.
    """
    # Split only at the first occurrence of "]:"
    if "]:" in line:
        return line.split("]:", 1)[1].strip()
    return line.strip()


def log_contains_message(log_text: str, pid: int, message_substr: str) -> bool:
    """
    Return True if any message for the given PID contains message_substr.
    """
    pid_pattern = f"datadog_preload_hook[{pid}]:"

    for line in log_text.splitlines():
        if pid_pattern not in line:
            continue

        msg = extract_message(line)
        if message_substr in msg:
            return True

    return False
