#!/bin/sh
# 플러그인에 포함할 macOS Apple Silicon 실행 파일과 의존성 고지를 함께 갱신한다.
set -eu
cd "$(dirname "$0")"
out=../../bin
mkdir -p "$out"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
export GOOS=darwin GOARCH=arm64 CGO_ENABLED=0
go build -mod=readonly -buildvcs=false -trimpath -ldflags="-s -w" -o "$tmp/har" .
go list -mod=readonly -deps -f '{{if .Module}}{{if not .Module.Main}}{{.Module.Dir}}{{end}}{{end}}' . > "$tmp/modules"
LC_ALL=C sort -u "$tmp/modules" > "$tmp/sorted"
while IFS= read -r mod; do
    [ -n "$mod" ] || continue
    for file in "$mod"/LICENSE* "$mod"/NOTICE* "$mod"/COPYRIGHT*; do
        [ -f "$file" ] || continue
        printf '\n%s / %s\n' "${mod#*pkg/mod/}" "$(basename "$file")"
        cat "$file"
    done
done < "$tmp/sorted" > "$tmp/THIRD-PARTY-NOTICES.txt"
license="$(go env GOROOT)/LICENSE"
if [ ! -f "$license" ]; then license="$(go env GOROOT)/../LICENSE"; fi
printf '\nGo / LICENSE\n' >>"$tmp/THIRD-PARTY-NOTICES.txt"
cat "$license" >>"$tmp/THIRD-PARTY-NOTICES.txt"
if [ "$(go env GOHOSTOS)/$(go env GOHOSTARCH)" = darwin/arm64 ]; then
    "$tmp/har" --doctor
fi
mv "$tmp/har" "$tmp/THIRD-PARTY-NOTICES.txt" "$out/"
