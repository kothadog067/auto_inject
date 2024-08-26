FROM node:current
WORKDIR /usr/src/app
COPY apps/nodejs/express/package*.json apps/nodejs/express/index.js ./
RUN npm install
ENV DD_INSTALL_ONLY=true
ENV DD_API_KEY=abc
ENV DD_APM_INSTRUMENTATION_ENABLED=host
ENV DD_APM_INSTRUMENTATION_LIBRARIES=js
USER root
RUN /bin/bash -c "$(curl -L https://s3.amazonaws.com/dd-agent/scripts/install_script_agent7.sh)"
COPY scripts/process /opt/datadog-packages/datadog-apm-inject/stable/inject/process
EXPOSE 8080
CMD ["node", "index.js"]