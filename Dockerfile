FROM alpine:3.25@sha256:deacde40308b959536d03736c06b3d40e090189155a25fe244ec5c606cf9dc2e

ARG TARGETARCH
ARG TARGETVARIANT
ARG VERSION

LABEL org.opencontainers.image.source="https://github.com/powerman/dockerize"

# Alpine publishes fixed packages before it rebuilds the base image.
RUN apk upgrade --no-cache && \
    rm -f /etc/group- /etc/passwd- /etc/shadow- /lib/apk/db/lock /var/log/apk.log

# Copy the appropriate binary
COPY ".cache/dist/dockerize-${VERSION}-linux-${TARGETARCH}${TARGETVARIANT}" /usr/local/bin/dockerize

# Make sure the binary is executable
RUN chmod +x /usr/local/bin/dockerize

ENTRYPOINT ["/usr/local/bin/dockerize"]
CMD ["--help"]
