# syntax=docker/dockerfile:1
# Minimal multi-arch image built from the released Linux binaries.
# Build context: a directory holding boatfactory-linux-amd64 and boatfactory-linux-arm64.
FROM debian:bookworm-slim
ARG TARGETARCH
ARG VERSION=dev
LABEL org.opencontainers.image.source="https://github.com/zozo123/boat-factory" \
      org.opencontainers.image.url="https://zozo123.github.io/boat-factory/" \
      org.opencontainers.image.title="boatfactory" \
      org.opencontainers.image.description="Boat factory is your low-maintenance, affordable BFF" \
      org.opencontainers.image.version="$VERSION"
# boatfactory calls the system curl for the Boat API and git for the workspace.
RUN apt-get update \
 && apt-get install -y --no-install-recommends ca-certificates curl git \
 && rm -rf /var/lib/apt/lists/*
COPY boatfactory-linux-${TARGETARCH} /usr/local/bin/boatfactory
RUN chmod 0755 /usr/local/bin/boatfactory && boatfactory version
# The container runs as root while a mounted repository belongs to the host user.
# Without this, git refuses to read it ("detected dubious ownership").
RUN git config --system --add safe.directory '*'
WORKDIR /workspace
ENTRYPOINT ["boatfactory"]
CMD ["--help"]
