import re

DATADOG_INSTALLER_UBUNTU = """
RUN apt-get update
RUN apt-get install -y curl
RUN DD_INSTALLER=true DD_NO_AGENT_INSTALL=true bash -c "$(curl -L https://s3.amazonaws.com/dd-agent/scripts/install_script_agent7.sh)"
"""

DATADOG_INSTALLER_FEDORA = """
RUN yum update -y
RUN yum install -y curl
RUN DD_INSTALLER=true DD_NO_AGENT_INSTALL=true bash -c "$(curl -L https://s3.amazonaws.com/dd-agent/scripts/install_script_agent7.sh)"
"""


def oci_package_language(package: str, tag: str):
    if re.fullmatch(r"\d+(\.\d+){2}", tag):
        tag += "-1"
    return f"""
RUN /opt/datadog-installer/bin/installer/installer install oci://gcr.io/datadoghq/{package}:{tag}
"""


def parse_docker_base_image(dockerfile):
    return dockerfile.strip().split("\n")[0].split(" ")[1]
