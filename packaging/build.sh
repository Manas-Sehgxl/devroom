#!/bin/bash
# Builds all the files of a release in out/. Usage: packaging/build.sh 0.1.0
# It needs Go. Without makensis it leaves out the Windows installer.
set -euo pipefail
cd "$(dirname "$0")/.."
export VERSION=${1#v} CGO_ENABLED=0
[[ $VERSION =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]] || { echo "give a version such as 0.1.0" >&2; exit 1; }
winres=github.com/tc-hib/go-winres@v0.3.3
nfpm=github.com/goreleaser/nfpm/v2/cmd/nfpm@v2.48.0
rm -rf out && mkdir -p out/bin

# The icon and the version of devroom.exe.
(cd packaging/windows && go run "$winres" make --in winres.json --arch amd64,arm64 --file-version "$VERSION" --product-version "$VERSION" --out ../../cmd/devroom/rsrc)
trap 'rm -f cmd/devroom/rsrc_windows_*.syso' EXIT

for t in linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64 windows/arm64; do
  os=${t%/*} arch=${t#*/} dir=out/bin/${os}_$arch name=devroom
  [ "$os" = windows ] && name=devroom.exe
  mkdir -p "$dir" && cp README.md LICENSE "$dir"
  GOOS=$os GOARCH=$arch go build -trimpath -ldflags "-s -w -X github.com/Manas-Sehgxl/devroom/internal/config.version=$VERSION" -o "$dir/$name" ./cmd/devroom
  if [ "$os" = windows ]; then (cd "$dir" && zip -q "../../devroom_${os}_$arch.zip" "$name" README.md LICENSE)
  else tar czf "out/devroom_${os}_$arch.tar.gz" -C "$dir" "$name" README.md LICENSE; fi
done
cp out/bin/windows_amd64/devroom.exe out/devroom_windows_amd64.exe

for ARCH in amd64 arm64; do
  export ARCH
  for kind in deb rpm; do go run "$nfpm" package -f packaging/nfpm.yaml -p "$kind" -t "out/devroom_linux_$ARCH.$kind"; done
done

if command -v makensis >/dev/null; then
  makensis -V2 -DVERSION="$VERSION" -DEXE="$PWD/out/bin/windows_amd64/devroom.exe" -DOUT="$PWD/out/DevroomSetup.exe" packaging/windows/devroom.nsi
else
  echo "makensis is not here, so there is no DevroomSetup.exe" >&2
fi
rm -r out/bin
(cd out && sha256sum * > checksums.txt && cat checksums.txt)
