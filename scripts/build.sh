#!/usr/bin/env bash

set -euo pipefail

print_usage() {
  printf "Usage: build [OPTIONS]

  Build avalanchego

  Options:

    -r  Build with race detector
"
}

race=''
while getopts 'r' flag; do
  case "${flag}" in
    r)
      echo "Building with race detection enabled"
      race='-race'
      ;;
    *) print_usage
      exit 1 ;;
  esac
done

REPO_ROOT=$( cd "$( dirname "${BASH_SOURCE[0]}" )"; cd .. && pwd )
# Configure the build environment
source "${REPO_ROOT}"/scripts/constants.sh
# Determine the git commit hash to use for the build
source "${REPO_ROOT}"/scripts/git_commit.sh

cd "$REPO_ROOT"
export GOWORK="$REPO_ROOT/go.work"
firewood_commit=$(git rev-parse HEAD:firewood9000)
if [[ ! -e firewood9000/.git ]]; then
  git submodule update --init --depth=1 -- firewood9000
fi
if [[ $(git -C firewood9000 rev-parse HEAD) != "$firewood_commit" || -n $(git -C firewood9000 status --porcelain) ]]; then
  echo "Expected a clean Firewood 9000 checkout at $firewood_commit in firewood9000/" >&2
  exit 1
fi

export RUSTUP_TOOLCHAIN=1.100.1
# Keep Cargo intermediates outside the library paths scanned by cgo.
export CARGO_TARGET_DIR="$REPO_ROOT/tmp/firewood9000"
echo "Building Firewood 9000 at $firewood_commit with [$(rustc --version)]..."
cargo build --locked --release --manifest-path firewood9000/Cargo.toml -p firewood-ffi

# Go's build cache does not track the external Rust archive.
lib="$CARGO_TARGET_DIR/release"
archive="$lib/libfirewood_ffi.a"
if command -v sha256sum >/dev/null; then
  digest=$(sha256sum < "$archive")
else
  digest=$(shasum -a 256 < "$archive")
fi
export CGO_CFLAGS="$CGO_CFLAGS -DFIREWOOD_FFI_${digest%% *}"
export CGO_LDFLAGS="-L$lib ${CGO_LDFLAGS:-}"

echo "Building AvalancheGo with [$(go version)]..."
go build ${race} -o "${avalanchego_path}" \
   -ldflags "-X github.com/ava-labs/avalanchego/version.GitCommit=$git_commit -X github.com/ava-labs/avalanchego/version.FirewoodCommit=$firewood_commit $static_ld_flags" \
   "${REPO_ROOT}"/main
if ! LC_ALL=C grep -aFq firewood-9000-v1 "$avalanchego_path"; then
  echo "Firewood 9000 is missing from the node binary" >&2
  exit 1
fi
