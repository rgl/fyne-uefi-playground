# syntax=docker.io/docker/dockerfile:1.24
# shellcheck shell=bash

# see https://github.com/usbarmory/tamago-go/releases
ARG TAMAGO_GO_VERSION="1.24.3"

# see https://github.com/devcontainers/images/blob/main/src/base-debian/manifest.json
# see https://github.com/devcontainers/images/tree/main/src/base-debian/history
FROM mcr.microsoft.com/devcontainers/base:2.1.9-trixie

WORKDIR /build

ARG TAMAGO_GO_VERSION
RUN bash <<"RUN_EOF"
set -euxo pipefail
apt-get update
apt-get install -y --no-install-recommends \
  binutils \
  ca-certificates \
  git \
  make \
  wget
RUN_EOF
RUN bash <<"RUN_EOF"
set -euxo pipefail
wget -qO- "https://github.com/usbarmory/tamago-go/releases/download/tamago-go${TAMAGO_GO_VERSION}/tamago-go${TAMAGO_GO_VERSION}.linux-amd64.tar.gz" \
  | tar xz -C /opt --strip-components=2
RUN_EOF
ENV TAMAGO="/opt/tamago-go/bin/go"

RUN <<'EOF'
#!/usr/bin/bash
set -euxo pipefail
# ensure /etc/profile is called at the top of the file, when running in a
# login shell.
sed -i '0,/esac/s/esac/&\n\nsource \/etc\/profile/' /home/vscode/.bashrc
EOF
COPY .devcontainer/inputrc /etc/inputrc
COPY .devcontainer/login.sh /etc/profile.d/login.sh
