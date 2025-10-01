import re

DATADOG_INSTALLER_UBUNTU = """
RUN apt-get update
RUN apt-get install -y curl
RUN DD_APM_INSTRUMENTATION_ENABLED=host DD_INSTALLER=true DD_NO_AGENT_INSTALL=true bash -c "$(curl -L https://s3.amazonaws.com/dd-agent/scripts/install_script_agent7.sh)"
RUN ln -s /opt/datadog-packages/tmp/installer /usr/bin/datadog-installer
"""

DATADOG_INSTALLER_FEDORA = """
RUN yum update -y
RUN yum install -y curl
RUN DD_APM_INSTRUMENTATION_ENABLED=host DD_INSTALLER=true DD_NO_AGENT_INSTALL=true bash -c "$(curl -L https://s3.amazonaws.com/dd-agent/scripts/install_script_agent7.sh)"
RUN ln -s /opt/datadog-packages/tmp/installer /usr/bin/datadog-installer
"""

DOTNET_PRINT_ENV_BUILD = """
FROM mcr.microsoft.com/dotnet/sdk:8.0 AS dotnet-printenv-build
WORKDIR /app

RUN echo 'using System; using System.Collections;' > Program.cs && \
    echo 'class Program { static void Main() {' >> Program.cs && \
    echo '    foreach (DictionaryEntry de in Environment.GetEnvironmentVariables())' >> Program.cs && \
    echo '        Console.WriteLine($"{de.Key}={de.Value}");' >> Program.cs && \
    echo '}}' >> Program.cs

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
    FROM {image}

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
