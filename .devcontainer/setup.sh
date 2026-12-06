#!/usr/bin/env bash
# Installs the tools of the dev container from mise.toml, mise.lock and
# .devcontainer/package-lock.json. It runs after the container was created,
# see devcontainer.json, and can be run again at any time. A second run
# downloads nothing while the tools are installed, so it works offline.
set -euo pipefail

cd "$(dirname "$0")/.."

mise trust --quiet mise.toml

if ! mise install --locked; then
    echo "setup: the tools of mise.toml are not installed, see the error above. The first start needs network access." >&2
    exit 1
fi

# npm ci removes node_modules and installs it again, so it runs only when the
# lockfile or the platform changed since the last successful run.
stamp=".devcontainer/node_modules/.setup-stamp"
want="$(sha256sum .devcontainer/package-lock.json | cut -d' ' -f1) $(uname -s) $(uname -m)"
if [ ! -x .devcontainer/node_modules/.bin/bw ] || [ "$(cat "$stamp" 2>/dev/null || true)" != "$want" ]; then
    if ! mise run setup; then
        echo "setup: bw and OpenSpec are not installed, see the error above. The first start needs network access." >&2
        exit 1
    fi
    echo "$want" > "$stamp"
fi

# A mise shim finds its version only from a mise.toml above the working
# directory and from MISE_DATA_DIR, and bw-takeout passes neither to bw. The
# tests run it in temporary directories with a minimal environment. So the
# tools are also linked here, as real binaries, in a directory that goes on
# the PATH of the container ahead of the shims.
data="${MISE_DATA_DIR:-$HOME/.local/share/mise}"
bin="$(dirname "$data")/bin"
mkdir -p "$bin"
for tool in go gofmt node npm npx age age-keygen; do
    ln -sf "$(mise which "$tool")" "$bin/$tool"
done

# Check the result the way the tests meet it: another directory, no mise,
# nothing in the environment but the PATH.
modules="$PWD/.devcontainer/node_modules/.bin"
scratch="$(mktemp -d)"
trap 'rm -rf "$scratch"' EXIT
(
    cd /
    for cmd in "go version" "node --version" "age --version" "bw --version" "openspec --version"; do
        env -i HOME="$scratch" PATH="$bin:$modules:/usr/bin:/bin" $cmd
    done
)
