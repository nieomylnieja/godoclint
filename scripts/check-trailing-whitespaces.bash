#!/usr/bin/env bash

set -euo pipefail

if matches=$(git grep --untracked --exclude-standard -nI -E '[[:blank:]]+$' -- ':!*.ico' ':!*.png' ':!*.desc' ':!*.gif'); then
  printf >&2 'Trailing whitespace found:\n%s\n' "$matches"
  exit 1
else
  status=$?
  if ((status != 1)); then
    exit "$status"
  fi
fi
