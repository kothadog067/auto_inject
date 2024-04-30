DATADOG_INSTALLER_UBUNTU = """
RUN apt-get install -y curl
RUN DD_REPO_URL=datad0g.com DD_AGENT_DIST_CHANNEL=beta DD_NO_AGENT_INSTALL=true bash -c "$(curl -L https://s3.amazonaws.com/dd-agent/scripts/install_script_agent7.sh)"
RUN apt-get install -y datadog-installer
# temporary hack, this uses the wrong installer, until latest installer OCI is released
"""
DEBIAN_ADD_DATADOG_REPOSITORY = 'DD_INSTALL_ONLY=true DD_NO_AGENT_INSTALL=true bash -c "$(curl -L https://s3.amazonaws.com/dd-agent/scripts/install_script_agent7.sh)"'
