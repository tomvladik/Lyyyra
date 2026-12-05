FROM mcr.microsoft.com/devcontainers/go:dev-1.26-bookworm@sha256:8dc737582c498e135eb048f865f55ce48254bfb26166e3f47f3b7da107e47f75

ARG GO_VERSION=1.26.11
ARG GO_SHA256_AMD64=9849f4e04ee35303714e34fbc3ac8ab44ea3e448a95aa182f91e3b9b79c710ec
ARG GO_SHA256_ARM64=6c2f29b458b5add0835f18b776f69c8881a6d88428f1484a6da55755e620757e
ARG NODE_VERSION=22.23.5
ARG NODE_SHA256_AMD64=cdeb8670a0c81f51b4dc4ac61919f9b1ad917b304bf8221eb939570663d240f8
ARG NODE_SHA256_ARM64=2babb9eb5264860d540849f4b064a6fbdebcdc323657d9d382ce23d313fd5e09
ARG NPM_VERSION=11.1.0
ARG TYPESCRIPT_VERSION=7.0.2
ARG GOTESTSUM_VERSION=v1.13.0
ARG GOLANGCI_LINT_VERSION=v2.10.1
ARG GOPLS_VERSION=v0.21.0
ARG WAILS_VERSION=v2.17.1
ARG ACT_VERSION=v0.2.94
ARG OPENCODE_VERSION=1.19.6

ENV DEBIAN_FRONTEND=noninteractive \
    NPM_CONFIG_UPDATE_NOTIFIER=false \
    GOTOOLCHAIN=local


RUN set -eux; \
    rm -f /etc/apt/sources.list.d/yarn.list /usr/share/keyrings/yarnkey.gpg 2>/dev/null || true; \
    apt-get update; \
    apt-get install -y --no-install-recommends \
        ca-certificates curl wget gnupg gosu dnsutils iputils-ping mc vim \
        libgtk-3-dev libwebkit2gtk-4.1-dev mingw-w64 nsis sqlite3 libsqlite3-dev xvfb xz-utils; \
    update-ca-certificates; \
    install -m 0755 -d /etc/apt/keyrings; \
    curl -fsSL https://download.docker.com/linux/debian/gpg -o /etc/apt/keyrings/docker.asc; \
    chmod a+r /etc/apt/keyrings/docker.asc; \
    printf 'deb [arch=%s signed-by=/etc/apt/keyrings/docker.asc] https://download.docker.com/linux/debian bookworm stable\n' "$(dpkg --print-architecture)" > /etc/apt/sources.list.d/docker.list; \
    apt-get update; \
    apt-get install -y --no-install-recommends docker-ce-cli docker-compose-plugin; \
    wget -q https://packages.microsoft.com/config/debian/12/packages-microsoft-prod.deb -O /tmp/packages-microsoft-prod.deb; \
    dpkg -i /tmp/packages-microsoft-prod.deb; \
    rm -f /tmp/packages-microsoft-prod.deb; \
    apt-get update; \
    apt-get install -y --no-install-recommends powershell; \
    apt-get clean; \
    rm -rf /var/lib/apt/lists/* /tmp/*

RUN set -eux; \
    arch="$(dpkg --print-architecture)"; \
    case "$arch" in \
        amd64) goarch=amd64; gosum="$GO_SHA256_AMD64" ;; \
        arm64) goarch=arm64; gosum="$GO_SHA256_ARM64" ;; \
        *) echo "unsupported architecture: $arch" >&2; exit 1 ;; \
    esac; \
    curl -fsSLo /tmp/go.tar.gz "https://go.dev/dl/go${GO_VERSION}.linux-${goarch}.tar.gz"; \
    echo "${gosum}  /tmp/go.tar.gz" | sha256sum -c -; \
    rm -rf /usr/local/go; \
    tar -C /usr/local -xzf /tmp/go.tar.gz; \
    rm /tmp/go.tar.gz; \
    go version

RUN set -eux; \
    arch="$(dpkg --print-architecture)"; \
    case "$arch" in \
        amd64) narch=x64; nsum="$NODE_SHA256_AMD64" ;; \
        arm64) narch=arm64; nsum="$NODE_SHA256_ARM64" ;; \
        *) echo "unsupported architecture: $arch" >&2; exit 1 ;; \
    esac; \
    curl -fsSLo /tmp/node.tar.xz "https://nodejs.org/dist/v${NODE_VERSION}/node-v${NODE_VERSION}-linux-${narch}.tar.xz"; \
    echo "${nsum}  /tmp/node.tar.xz" | sha256sum -c -; \
    tar -xJf /tmp/node.tar.xz -C /usr/local --strip-components=1; \
    rm /tmp/node.tar.xz; \
    node --version; \
    npm --version

RUN set -eux; \
    npm install -g npm@${NPM_VERSION} typescript@${TYPESCRIPT_VERSION}

RUN set -eux; \
    gosu vscode go install gotest.tools/gotestsum@${GOTESTSUM_VERSION}; \
    gosu vscode go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@${GOLANGCI_LINT_VERSION}; \
    gosu vscode go install golang.org/x/tools/gopls@${GOPLS_VERSION}; \
    gosu vscode go install github.com/wailsapp/wails/v2/cmd/wails@${WAILS_VERSION}

RUN set -eux; \
    curl -fsSL "https://github.com/nektos/act/releases/download/${ACT_VERSION}/act_Linux_x86_64.tar.gz" -o /tmp/act.tar.gz; \
    tar -xzf /tmp/act.tar.gz -C /usr/local/bin act; \
    chmod +x /usr/local/bin/act; \
    rm -f /tmp/act.tar.gz

RUN set -eux; \
    export HOME=/tmp/opencode-home; \
    mkdir -p "$HOME"; \
    curl -fsSL https://opencode.ai/install | bash -s -- --version ${OPENCODE_VERSION}; \
    install -m 0755 "$HOME/.opencode/bin/opencode" /usr/local/bin/opencode; \
    rm -rf "$HOME"

RUN set -eux; \
    mkdir -p /workspaces/Lyyyra/frontend; \
    chown -R vscode:vscode /workspaces/Lyyyra

RUN set -eux; mkdir -p /etc/lyyyra
COPY lyyyra-history.sh /etc/lyyyra/lyyyra-history.sh
RUN set -eux; \
    mkdir -p /home/vscode/.bash_history_data; \
    printf '%s\n' '. /etc/lyyyra/lyyyra-history.sh' >> /home/vscode/.bashrc; \
    chown vscode:vscode /home/vscode/.bashrc; \
    chown -R vscode:vscode /home/vscode/.bash_history_data

ENV DEBIAN_FRONTEND=
