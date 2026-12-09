#!/usr/bin/env bash

set -euo pipefail

snapshot=$(mktemp -d)
trap 'rm -rf -- "$snapshot"' EXIT

# Copy working files without Git metadata so generation cannot change the checkout.
git ls-files --cached --others --exclude-standard -z |
  while IFS= read -r -d '' file; do
    if [[ -f $file || -L $file ]]; then
      mkdir -p "$snapshot/$(dirname -- "$file")"
      cp -pP -- "$file" "$snapshot/$file"
    fi
  done

# Git hooks can supply an alternate index or other checkout-specific paths.
git_env=$(git rev-parse --local-env-vars)
while IFS= read -r name; do
  unset "$name"
done <<<"$git_env"

cd "$snapshot"
git init --quiet --template=
git add --force --all
before=$(git write-tree)

just generate

git add --all
changed=$(git diff --cached --name-status "$before" -- '*.go' '*.yaml' '*.yml' '*.json')
if [[ -n $changed ]]; then
  printf >&2 'Generated files differ from the working tree:\n%s\n' "$changed"
  exit 1
fi

echo 'Generated files match the working tree.'
