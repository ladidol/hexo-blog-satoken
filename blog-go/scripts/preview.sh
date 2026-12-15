#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
if [[ $# -gt 1 || ( $# -eq 1 && "$1" != --rebuild ) ]]; then
    echo "Usage: scripts/preview.sh [--rebuild]" >&2
    exit 2
fi
output=${BLOG_PREVIEW_DIR:-.local-frontends}
if [[ $# -gt 0 || ! -f "$output/blog/dist/index.html" || ! -f "$output/admin/dist/index.html" ]]; then
    python3 scripts/prepare-frontends.py --output "$output" --build
else
    python3 scripts/prepare-frontends.py --output "$output" --skip-install
fi
mkdir -p bin
CGO_ENABLED=1 go build -o bin/blog-preview ./cmd/blog
if [[ "$(uname -s)" == Darwin ]]; then
    codesign --force --sign - bin/blog-preview
    codesign --verify bin/blog-preview
fi
exec bin/blog-preview -preview "$output"
