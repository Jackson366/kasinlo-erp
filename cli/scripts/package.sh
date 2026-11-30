#!/usr/bin/env bash
# Run from cli/. The destination must be a fresh directory.
set -euo pipefail
version=$1
commit=$2
dest=$3
mkdir "$dest"
for target in windows_amd64 darwin_arm64 darwin_amd64 linux_amd64 linux_arm64; do
  name=kas
  [[ $target != windows_* ]] || name=kas.exe
  mkdir "$dest/$target"
  GOOS=${target%_*} GOARCH=${target#*_} CGO_ENABLED=0 go build -trimpath -buildvcs=false \
    -ldflags "-s -w -X kasinlo-cli/internal/command.Version=$version -X kasinlo-cli/internal/command.Commit=$commit" \
    -o "$dest/$target/$name" ./cmd/kas
  touch -t 200001010000 "$dest/$target/$name"
  archive="kas_${version}_${target}"
  if [[ $target == windows_* ]]; then
    (cd "$dest/$target" && TZ=UTC zip -Xq "../$archive.zip" "$name")
  else
    tar --owner=0 --group=0 --mtime=@946684800 -czf "$dest/$archive.tar.gz" -C "$dest/$target" "$name"
  fi
done
(cd "$dest" && sha256sum *.tar.gz *.zip > SHA256SUMS)
