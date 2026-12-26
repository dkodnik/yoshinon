#!/usr/bin/env bash
# Cross-build static linux/amd64 and linux/arm64 release binaries and write
# SHA256SUMS into OUTDIR (default: dist/).  VERSION, COMMIT and
# SOURCE_DATE_EPOCH can be overridden from the environment.
set -euo pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$root"

for tool in go sha256sum; do
	if ! command -v "$tool" >/dev/null 2>&1; then
		echo "build-release: required tool not found: $tool" >&2
		exit 1
	fi
done

git_commit() {
	if ! command -v git >/dev/null 2>&1; then
		return 1
	fi
	local top root_real
	top="$(git -C "$root" rev-parse --show-toplevel 2>/dev/null || true)"
	root_real="$(cd "$root" && pwd -P)"
	if [[ -z "$top" || "$(cd "$top" && pwd -P)" != "$root_real" ]]; then
		return 1
	fi
	git -C "$root" "$@"
}

version="${VERSION:-}"
if [[ -z "$version" ]]; then
	if tag="$(git_commit describe --tags --exact-match HEAD 2>/dev/null)" && [[ "$tag" == v* ]]; then
		version="${tag#v}"
	fi
fi
if [[ -z "$version" ]]; then
	version="$(sed -n 's/^var Version_code = "\([^"]*\)".*/\1/p' main.go)"
fi
if [[ -z "$version" ]]; then
	echo "build-release: cannot determine VERSION" >&2
	exit 1
fi

commit="${COMMIT:-}"
if [[ -z "$commit" ]]; then
	if ! commit="$(git_commit rev-parse --short HEAD 2>/dev/null)"; then
		commit="$(tr -d '[:space:]' < version/commit.txt 2>/dev/null || true)"
	fi
fi
if [[ -z "$commit" || "$commit" == "dev" || "$commit" == "unknown" ]]; then
	commit="unknown"
fi

epoch="${SOURCE_DATE_EPOCH:-}"
if [[ -z "$epoch" ]]; then
	if ! epoch="$(git_commit log -1 --format=%ct 2>/dev/null)"; then
		epoch="$(tr -d '[:space:]' < version/epoch.txt 2>/dev/null || true)"
	fi
fi
if [[ -z "$epoch" ]]; then
	epoch=0
fi
export SOURCE_DATE_EPOCH="$epoch"

outdir="${OUTDIR:-dist}"
if [[ "$outdir" != /* ]]; then
	outdir="$root/$outdir"
fi
mkdir -p "$outdir"
rm -f "$outdir"/yoshinon-*-linux-amd64 "$outdir"/yoshinon-*-linux-arm64 "$outdir/SHA256SUMS"

names=()
for arch in amd64 arm64; do
	name="yoshinon-${version}-linux-${arch}"
	out="$outdir/$name"
	echo "build-release: building $name (commit $commit, SOURCE_DATE_EPOCH=$epoch)"
	CGO_ENABLED=0 GOOS=linux GOARCH="$arch" go build \
		-trimpath -buildvcs=false \
		-ldflags "-s -w -X main.Version_code=${version} -X main.Commit_id=${commit}" \
		-o "$out" main.go
	info="$(go version -m "$out")"
	for setting in "GOOS=linux" "GOARCH=$arch" "CGO_ENABLED=0"; do
		if ! grep -q "[[:space:]]${setting}\$" <<<"$info"; then
			echo "build-release: $name is missing build setting $setting" >&2
			exit 1
		fi
	done
	names+=("$name")
done

(
	cd "$outdir"
	sha256sum "${names[@]}" > SHA256SUMS
	sha256sum -c SHA256SUMS >/dev/null
)
cat "$outdir/SHA256SUMS"
echo "build-release: artifacts written to $outdir"
