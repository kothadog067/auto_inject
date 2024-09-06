DATADOG_INSTALLER_UBUNTU = """
RUN apt-get install -y curl
RUN DD_INSTALLER=true DD_NO_AGENT_INSTALL=true bash -c "$(curl -L https://s3.amazonaws.com/dd-agent/scripts/install_script_agent7.sh)"
"""
DATADOG_INSTALLER_ALPINE = """
RUN apk --no-cache add curl
RUN DD_INSTALLER=true DD_NO_AGENT_INSTALL=true bash -c "$(curl -L https://s3.amazonaws.com/dd-agent/scripts/install_script_agent7.sh)"
"""
DEBIAN_ADD_DATADOG_REPOSITORY = 'DD_INSTALL_ONLY=true DD_NO_AGENT_INSTALL=true bash -c "$(curl -L https://s3.amazonaws.com/dd-agent/scripts/install_script_agent7.sh)"'


def parse_docker_base_image(dockerfile):
    return dockerfile.strip().split("\n")[0].split(" ")[1]
