#!/bin/sh
# Installs Devroom on Linux or macOS, for this user only:
#   curl -fsSL https://raw.githubusercontent.com/Manas-Sehgxl/devroom/main/install.sh | sh
# DEVROOM_VERSION=0.1.0 chooses a version, DEVROOM_BIN chooses the folder.
set -eu

main() {
  repo=https://github.com/Manas-Sehgxl/devroom
  bin=${DEVROOM_BIN:-$HOME/.local/bin}
  case $(uname -s) in
    Linux) os=linux ;;
    Darwin) os=darwin ;;
    *) fail "this script is for Linux and macOS. For Windows, get DevroomSetup.exe from $repo/releases" ;;
  esac
  case $(uname -m) in
    x86_64 | amd64) arch=amd64 ;;
    arm64 | aarch64) arch=arm64 ;;
    *) fail "there is no build for $(uname -m). Use: go install github.com/Manas-Sehgxl/devroom/cmd/devroom@latest" ;;
  esac
  from=$repo/releases/latest/download
  [ -z "${DEVROOM_VERSION:-}" ] || from=$repo/releases/download/v${DEVROOM_VERSION#v}
  file=devroom_${os}_${arch}.tar.gz

  tmp=$(mktemp -d)
  trap 'rm -rf "$tmp"' EXIT
  echo "Getting $file"
  curl -fsSL "$from/$file" -o "$tmp/$file" || fail "cannot get $from/$file"
  curl -fsSL "$from/checksums.txt" -o "$tmp/checksums.txt" || fail "cannot get the checksums"
  want=$(awk -v f="$file" '$2 == f || $2 == "*" f { print $1 }' "$tmp/checksums.txt")
  if command -v sha256sum >/dev/null; then got=$(sha256sum "$tmp/$file"); else got=$(shasum -a 256 "$tmp/$file"); fi
  [ -n "$want" ] && [ "$want" = "${got%% *}" ] || fail "the checksum of $file is wrong, so nothing was installed"

  tar -xzf "$tmp/$file" -C "$tmp" devroom
  mkdir -p "$bin"
  # A new file with a rename also works while Devroom runs.
  cp "$tmp/devroom" "$bin/.devroom.new"
  chmod 755 "$bin/.devroom.new"
  mv -f "$bin/.devroom.new" "$bin/devroom"
  echo "Installed $("$bin/devroom" version) in $bin"
  case ":$PATH:" in
    *":$bin:"*) echo "Start it with: devroom" ;;
    *) echo "Add $bin to your PATH, or start it with: $bin/devroom" ;;
  esac
}

fail() {
  echo "devroom: $1" >&2
  exit 1
}

main
