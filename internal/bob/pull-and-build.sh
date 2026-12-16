#!/bin/sh
set -eux

echo "REPO_DIR: $REPO_DIR BUILD_DIR: $BUILD_DIR"

cd "$REPO_DIR"
git pull origin master
yarn
hugo --contentDir "$BUILD_DIR/content" \
	--destination "$BUILD_DIR/public" \
	--disableKinds "home,section" \
	--buildFuture
