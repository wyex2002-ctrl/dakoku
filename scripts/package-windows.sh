#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
version=$(cat reader/VERSION)
[[ "$version" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]] || exit 1
name="Dakoku-v$version"
mkdir -p public
target="$PWD/public/$name.zip"
if [[ -e "$target" ]]; then
  echo "已存在 $name.zip，请更新 reader/VERSION 后再发布。" >&2
  exit 1
fi
node scripts/terminal.cjs
cd reader
tmp=$(mktemp -d)
trap 'rm -f "$tmp/$name.exe" "$tmp/TRIAL.txt" "$tmp/$name.zip"; rmdir "$tmp"' EXIT
GOOS=windows GOARCH=amd64 go build -trimpath -tags terminal -ldflags="-s -w" -o "$tmp/$name.exe" .
sed "s/Dakoku-Trial.exe/$name.exe/g" TRIAL.txt > "$tmp/TRIAL.txt"
zip -j "$tmp/$name.zip" "$tmp/$name.exe" "$tmp/TRIAL.txt"
unzip -t "$tmp/$name.zip"
mv "$tmp/$name.zip" "$target"
cd ..
node scripts/publish-download.cjs
