########
# BASE #
########
ARG DEBIAN_VERSION="trixie"
ARG GO_VERSION="1.27"
ARG NODE_VERSION="26"
ARG ALPINE_VERSION="3.25@sha256:deacde40308b959536d03736c06b3d40e090189155a25fe244ec5c606cf9dc2e"
FROM --platform=$BUILDPLATFORM golang:${GO_VERSION}-${DEBIAN_VERSION} AS go_builder
FROM --platform=$BUILDPLATFORM node:${NODE_VERSION}-${DEBIAN_VERSION} AS base

COPY --from=go_builder /usr/local/go/ /usr/local/go/
ENV PATH="/usr/local/go/bin:${PATH}"

COPY . /build/
WORKDIR /build/
RUN make web

ARG BUILD_VERSION="development"
ARG TARGETOS
ARG TARGETARCH
RUN GOOS=${TARGETOS} GOARCH=${TARGETARCH} make BUILD_VERSION=${BUILD_VERSION} common-build \
  && chmod 755 /build/argus \
  && chmod 755 /build/healthcheck


#########
# ARGUS #
#########
FROM alpine:${ALPINE_VERSION}
LABEL maintainer="The Argus Authors <developers@release-argus.io>"
RUN \
  apk update && \
  apk add --no-cache \
    ca-certificates \
    curl \
    musl-dev \
    su-exec && \
  rm -rf \
    /tmp/* \
    /var/cache/*

COPY entrypoint.sh /entrypoint.sh
COPY --from=base /build/argus              /usr/bin/argus
COPY --from=base /build/healthcheck        /healthcheck
COPY --from=base /build/config.yml.example /app/config.yml
COPY --from=base /build/LICENSE            /LICENSE

RUN \
  addgroup -g 911 -S argus && \
  adduser -u 911 -S -D -h /app -s /bin/false argus -G argus && \
  mkdir -p \
    /app \
    /app/data && \
  chown -R argus:argus /app
WORKDIR /app

EXPOSE     8080
VOLUME     [ "/app/data" ]
ENTRYPOINT [ "/entrypoint.sh" ]
