#!/bin/sh
set -eux

echo "GIT_URL: $GIT_URL REPO_DIR: $REPO_DIR"

git clone --filter=blob:none --no-checkout "$GIT_URL" "$REPO_DIR"
cd "$REPO_DIR"
git sparse-checkout init --no-cone
git sparse-checkout set '/*' '!/content/'
git checkout
yarn
