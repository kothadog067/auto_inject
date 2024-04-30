# FROM debian:bookworm-20240110-slim
FROM debian:bullseye-20240110

RUN apt update
RUN apt install -y --no-install-recommends \
    binutils \
    rpm \
    jq \
    rubygems \
    default-jdk \
    curl \
    awscli \
    ruby-full \
    golang \
    build-essential \
    ca-certificates \
    python3-pip \
    unzip

RUN gem install fpm

# Configure Datadog repo
RUN DD_INSTALL_ONLY=true DD_NO_AGENT_INSTALL=true bash -c "$(curl -L https://s3.amazonaws.com/dd-agent/scripts/install_script_agent7.sh)"
RUN apt install -y --no-install-recommends \
    datadog-apm-library-python \
    datadog-apm-library-ruby \
    datadog-apm-library-js \
    datadog-apm-library-java \
    datadog-apm-library-dotnet
