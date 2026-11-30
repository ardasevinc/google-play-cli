#!/usr/bin/env bash
set -euo pipefail

version=${1:?usage: scripts/release-macos.sh VERSION OUTPUT_DIRECTORY}
output_dir=${2:?usage: scripts/release-macos.sh VERSION OUTPUT_DIRECTORY}
if [[ ! $version =~ ^[0-9]+\.[0-9]+\.[0-9]+-arda\.[0-9]+$ ]]; then
  printf 'Expected a fork version like 2.6.2-arda.1\n' >&2
  exit 2
fi

cd "$(git rev-parse --show-toplevel)"
if [[ -n $(git status --porcelain) ]]; then
  printf 'Build from a clean committed checkout.\n' >&2
  exit 2
fi
if [[ $(uname -s) != Darwin ]]; then
  printf 'Build and sign the macOS release on a Mac with Xcode.\n' >&2
  exit 2
fi

commit=$(git rev-parse HEAD)
build_date=$(date -u '+%Y-%m-%dT%H:%M:%SZ')
identity='Developer ID Application: ARDA SEVINC (J3S8HNBXSU)'
identifier='com.ardasevinc.gplay'
requirement='identifier "com.ardasevinc.gplay" and anchor apple generic and certificate leaf[subject.OU] = "J3S8HNBXSU"'
mkdir -p "$output_dir"
output_dir=$(cd "$output_dir" && pwd)
if [[ -e "$output_dir/checksums.txt" ]]; then
  printf 'Already packaged in %s\n' "$output_dir" >&2
  exit 2
fi

for arch in arm64 amd64; do
  binary_dir="$output_dir/$arch"
  mkdir -p "$binary_dir"
  binary="$binary_dir/gplay"
  CGO_ENABLED=1 GOOS=darwin GOARCH="$arch" go build -trimpath \
    -ldflags "-s -w -X main.version=$version -X main.commit=$commit -X main.date=$build_date" \
    -o "$binary" ./cmd/gplay
  codesign --force --sign "$identity" --identifier "$identifier" --timestamp --options runtime "$binary"
  codesign --verify --strict -R="$requirement" "$binary"
  COPYFILE_DISABLE=1 tar -C "$binary_dir" -czf "$output_dir/gplay_${version}_darwin_${arch}.tar.gz" gplay
done

(
  cd "$output_dir"
  shasum -a 256 "gplay_${version}_darwin_arm64.tar.gz" "gplay_${version}_darwin_amd64.tar.gz" > checksums.txt
)
