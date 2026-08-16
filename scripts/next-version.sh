#!/usr/bin/env bash
set -euo pipefail

latest="$(git tag --list 'v[0-9]*' --sort=-v:refname | head -1)"
if [[ -z "$latest" ]]; then
  echo "v0.1.0"
  exit 0
fi

version="${latest#v}"
IFS=. read -r major minor patch <<<"$version"
message="$(git log -1 --pretty=%B)"

if grep -Eq 'BREAKING CHANGE|^[a-z]+(\([^)]*\))?!:' <<<"$message"; then
  major=$((major + 1)); minor=0; patch=0
elif grep -Eq '^feat(\([^)]*\))?:' <<<"$message"; then
  minor=$((minor + 1)); patch=0
else
  patch=$((patch + 1))
fi

printf 'v%s.%s.%s\n' "$major" "$minor" "$patch"
