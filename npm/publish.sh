#!/usr/bin/env bash
# Publish the npm packages of a version from npm-packages/, as `npm pack`
# named them (@go-fast-docs/linux-x64 as go-fast-docs-linux-x64-<v>.tgz):
# the platforms' packages first, so that go-fast-docs never
# names a version of one that is not there yet. A version already on npm
# is left as it is, so that a release can be run again. Further arguments
# go to `npm publish` (the checks give --dry-run --tag dev).
#
#     npm/publish.sh 0.7.4 [npm publish flags...]
#
# With NODE_AUTH_TOKEN set it publishes with the token and --provenance
# (a token needs the flag for provenance); without it, by trusted
# publishing, whose provenance is automatic.
set -euo pipefail

v="$1"
shift
flags=(--access public "$@")
if [ -n "${NODE_AUTH_TOKEN:-}" ]; then
  flags+=(--provenance)
fi
for name in @go-fast-docs/linux-x64 @go-fast-docs/linux-arm64 @go-fast-docs/darwin-x64 @go-fast-docs/darwin-arm64 @go-fast-docs/win32-x64 @go-fast-docs/win32-arm64 go-fast-docs; do
  if [ "$(npm view "$name@$v" version 2>/dev/null)" = "$v" ]; then
    echo "$name@$v is on npm already"
    continue
  fi
  file="${name#@}"
  file="${file//\//-}-$v.tgz"
  # "./": npm reads dir/file.tgz as a GitHub repository, user/repo.
  npm publish "${flags[@]}" "./npm-packages/$file"
done
