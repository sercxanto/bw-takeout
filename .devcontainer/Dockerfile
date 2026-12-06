# Dev container of bw-takeout. The image holds the system packages and the
# mise binary only. Go, Node and age come from mise.toml and mise.lock, and
# bw and OpenSpec from .devcontainer/package-lock.json, when the container
# starts: see setup.sh. The tools live in the volume bw-takeout-tools.
FROM debian:bookworm-slim@sha256:e67eeead736ff7bbe258ef088bff683635c561b1fcfefad0806c1df4ab49ce0e

ARG MISE_VERSION=2026.12.3

RUN apt-get update \
    && DEBIAN_FRONTEND=noninteractive apt-get install -y --no-install-recommends \
        bash \
        build-essential \
        ca-certificates \
        curl \
        git \
        openssh-client \
        python3 \
        tar \
        xz-utils \
    && rm -rf /var/lib/apt/lists/*

# Only the mise binary goes into the image, checked against the SHA-256 of
# the release archive of each architecture. Update both with MISE_VERSION,
# from SHASUMS256.txt of the release.
RUN set -eu; \
    case "$(dpkg --print-architecture)" in \
        amd64) arch=x64; sha=f6efaa3345cd9ea3d757e0e9571139967cd321034fe898307e498ecd2a169e9e ;; \
        arm64) arch=arm64; sha=4f8ae2e922630a8d265a2c010382093558a7978c2fa1cd854187c2cc14fc85ce ;; \
        *) exit 1 ;; \
    esac; \
    archive="mise-v${MISE_VERSION}-linux-${arch}.tar.xz"; \
    curl -fsSL "https://github.com/jdx/mise/releases/download/v${MISE_VERSION}/${archive}" -o "/tmp/${archive}"; \
    printf '%s  %s\n' "$sha" "/tmp/${archive}" | sha256sum -c -; \
    tar -xJf "/tmp/${archive}" -C /usr/local/bin --strip-components=2 mise/bin/mise; \
    rm "/tmp/${archive}"; \
    mise --version

RUN useradd -m -s /bin/bash vscode \
    && install -d -o vscode -g vscode /var/cache/bw-takeout-tools

# The volume bw-takeout-tools is mounted here, so the tools stay when the
# container is rebuilt. Its directory bin holds links to the real binaries,
# made by setup.sh, which work in every directory.
ENV MISE_DATA_DIR=/var/cache/bw-takeout-tools/mise
ENV PATH="/var/cache/bw-takeout-tools/bin:${MISE_DATA_DIR}/shims:${PATH}"
ENV OPENSPEC_TELEMETRY=0

USER vscode
WORKDIR /home/vscode
