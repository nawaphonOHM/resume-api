#!/usr/bin/env bash

set -euo pipefail

if grep --recursive --line-number --with-filename --include='*.go' --exclude-dir=.git --extended-regexp --regexp='//nolint:.+' .; then
    echo "Found bypass lint rules." >&2
    exit 1
else
    GREP_STATUS=$?
    if [ "$GREP_STATUS" -ne 1 ]; then
        exit "$GREP_STATUS"
    fi
fi

echo "Not found bypass lint rules."
