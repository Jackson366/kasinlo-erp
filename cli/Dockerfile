FROM alpine:3.23
ARG TARGETARCH
RUN apk add --no-cache ca-certificates && mkdir /var/lib/kas && chown 65532:65532 /var/lib/kas
COPY linux_${TARGETARCH}/kas /usr/local/bin/kas
ENV KAS_CONFIG_DIR=/var/lib/kas
USER 65532:65532
ENTRYPOINT ["/usr/local/bin/kas"]
