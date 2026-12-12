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
trap 'rm -f "$tmp/LICENSES.txt" "$tmp/$name.exe" "$tmp/TRIAL.txt" "$tmp/$name.zip"; rmdir "$tmp"' EXIT
{
  cat "$(go env GOROOT)/LICENSE"
  for pkg in react react-dom scheduler lucide-react; do
    printf '\n%s\n' "$pkg"
    cat "../node_modules/$pkg/LICENSE"
  done
  GOOS=windows GOARCH=amd64 go list -deps -tags terminal -f '{{if .Module}}{{if not .Module.Main}}{{.Module.Path}} {{.Module.Version}} {{.Module.Dir}}{{end}}{{end}}' | sort -u |
  while read -r module release dir; do
    printf '\n%s %s\n' "$module" "$release"
    cat "$dir"/LICENSE*
  done
} > "$tmp/LICENSES.txt"
# Keep the notices in the executable for standalone downloads as well.
node -e 'const f=require("fs");f.appendFileSync("terminal.html","<template>"+f.readFileSync(process.argv[1],"utf8").replaceAll("&","&amp;").replaceAll("<","&lt;")+"</template>")' "$tmp/LICENSES.txt"
GOOS=windows GOARCH=amd64 go build -trimpath -tags terminal -ldflags="-s -w" -o "$tmp/$name.exe" .
sed "s/Dakoku-Trial.exe/$name.exe/g" TRIAL.txt > "$tmp/TRIAL.txt"
zip -j "$tmp/$name.zip" "$tmp/$name.exe" "$tmp/TRIAL.txt" "$tmp/LICENSES.txt"
unzip -t "$tmp/$name.zip"
mv "$tmp/$name.zip" "$target"
cd ..
node scripts/publish-download.cjs
