FROM datadog/agent:7

# copy in the preload lib, java tracer, node tracer, built by the shell script
RUN mkdir -p /tmp/ddog

ADD ddog/ /tmp/ddog/

# copy in the ld.so.preload file
COPY ld.so.preload /etc/ld.so.preload

# specify environment variables
ENV DD_APM_RECEIVER_SOCKET /tmp/ddog/apm.socket

# launch dd-agent
CMD ["/bin/entrypoint.sh"]
