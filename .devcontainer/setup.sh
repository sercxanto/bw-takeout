#!/usr/bin/env bash
# Installs the tools of the dev container from mise.toml, mise.lock and
# .devcontainer/package-lock.json. It runs after the container was created,
# see devcontainer.json, and can be run again at any time. A second run
# downloads nothing while the tools are installed, so it works offline.
set -euo pipefail

cd "$(dirname "$0")/.."

mise trust --quiet mise.toml

if ! mise install --locked; then
    echo "setup: the tools of mise.toml are not installed. The first start needs network access." >&2
    exit 1
fi

# npm ci removes node_modules and installs it again, so it runs only when the
# lockfile or the platform changed since the last successful run.
stamp=".devcontainer/node_modules/.setup-stamp"
want="$(sha256sum .devcontainer/package-lock.json | cut -d' ' -f1) $(uname -s) $(uname -m)"
if [ ! -x .devcontainer/node_modules/.bin/bw ] || [ "$(cat "$stamp" 2>/dev/null || true)" != "$want" ]; then
    if ! mise run setup; then
        echo "setup: bw and OpenSpec are not installed. The first start needs network access." >&2
        exit 1
    fi
    echo "$want" > "$stamp"
fi

export PATH="$PWD/.devcontainer/node_modules/.bin:$PATH"
mise exec -- go version
mise exec -- node --version
mise exec -- age --version
bw --version
openspec --version
