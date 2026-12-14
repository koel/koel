#!/usr/bin/env bash
# Builds Koel with its web app into dist/, for Linux and macOS on amd64 and arm64.
set -euo pipefail

cd "$(dirname "$0")/.."

version=$(sed -n 's/^const Version = "\(.*\)"/\1/p' config/version.go)

pnpm install --frozen-lockfile --ignore-scripts
pnpm run build

if [[ ! -s public/build/manifest.json || ! -s public/build/build-id ]]; then
    echo 'The frontend build is missing from public/build.' >&2
    exit 1
fi

rm -rf dist
mkdir dist

listModules() {
    for platform in linux/amd64 linux/arm64 darwin/amd64 darwin/arm64; do
        CGO_ENABLED=0 GOOS=${platform%/*} GOARCH=${platform#*/} go list -deps -f \
            '{{with .Module}}{{if not .Main}}{{with or .Replace .}}{{.Path}} {{.Version}} {{.Dir}}{{end}}{{end}}{{end}}' .
    done | sort -u
}

writeLicenses() {
    local path version directory files goLicense

    goLicense=$(go env GOROOT)/LICENSE
    if [[ ! -f $goLicense ]]; then
        goLicense=$(go env GOROOT)/../LICENSE
    fi

    printf '# Licenses\n\nKoel includes the Go modules and the npm packages below. Each Go module links to its source code.\n'
    printf 'For the npm packages, the source code is at https://www.npmjs.com/package/<name>.\n'
    printf 'projectM is at https://github.com/koel/projectm-wasm, and TagLib at https://github.com/taglib/taglib.\n'
    printf '\n# Go\n\n```\n%s\n```\n' "$(< "$goLicense")"

    listModules | while read -r path version directory; do
        files=$(find "$directory" -maxdepth 1 -type f \( -iname 'licen[cs]e*' -o -iname 'copying*' -o -iname 'notice*' \) | sort)
        if [[ -z $files ]]; then
            echo "$path has no license file." >&2
            return 1
        fi

        printf '\n# %s %s\n\nhttps://pkg.go.dev/%s@%s\n' "$path" "$version" "$path" "$version"
        while read -r file; do
            printf '\n```\n%s\n```\n' "$(< "$file")"
        done <<< "$files"
    done

    printf '\n'
    cat public/build/licenses.md
}

writeLicenses > dist/THIRD-PARTY-LICENSES.md

for platform in linux/amd64 linux/arm64 darwin/amd64 darwin/arm64; do
    name="koel-$version-${platform/\//-}"

    mkdir "dist/$name"
    CGO_ENABLED=0 GOOS=${platform%/*} GOARCH=${platform#*/} \
        go build -trimpath -ldflags '-s -w' -o "dist/$name/koel" .
    cp LICENSE.md MIGRATE.md dist/THIRD-PARTY-LICENSES.md "dist/$name/"

    tar -czf "dist/$name.tar.gz" -C dist "$name"
    rm -r "dist/${name:?}"
    echo "dist/$name.tar.gz"
done

rm dist/THIRD-PARTY-LICENSES.md
