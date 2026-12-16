#!/bin/sh
set -eux

echo "GIT_URL: $GIT_URL REPO_DIR: $REPO_DIR"

mkdir -p "$REPO_DIR"
cd "$REPO_DIR"
git init
git remote add origin "$GIT_URL"
git config extensions.partialClone origin
git sparse-checkout init --no-cone
git sparse-checkout set '/*' '!/content/'
git fetch --filter=blob:none origin
git checkout -b master --track origin/master

yarn
