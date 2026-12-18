#!/bin/sh

set -eu

VERSION="${VERSION:-$(git describe --tags --always --dirty 2>/dev/null || grep 'version\s*=' cmd/root.go | sed -E 's/.*"(.+)"$/\1/')}"
REPO="pet-yazi"
TARGETS="linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64 windows/arm64"

rm -rf ./out ./pkg
mkdir -p ./out ./pkg

for TARGET in $TARGETS; do
    GOOS="${TARGET%/*}"
    GOARCH="${TARGET#*/}"
    EXT=""
    if [ "$GOOS" = "windows" ]; then
        EXT=".exe"
    fi

    PLATFORM_NAME="${REPO}_${VERSION}_${GOOS}_${GOARCH}"
    OUT_DIR="./out/${PLATFORM_NAME}"
    mkdir -p "$OUT_DIR"

    echo "Building ${PLATFORM_NAME}..."
    CGO_ENABLED=0 GOOS="$GOOS" GOARCH="$GOARCH" \
        go build -trimpath -ldflags "-s -w -X github.com/knqyf263/pet/cmd.version=${VERSION}" \
        -o "${OUT_DIR}/${REPO}${EXT}" .

    cp -r ./misc "${OUT_DIR}/"
    (
        cd "$OUT_DIR"
        zip -rq "../../pkg/${PLATFORM_NAME}.zip" ./*
    )
done
