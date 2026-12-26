#!/usr/bin/env bash
# Build yoshinon twice from different directory paths and dates and compare
# the resulting static binaries byte for byte (SHA-256).
set -euo pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

for tool in make tar gzip sha256sum; do
	if ! command -v "$tool" >/dev/null 2>&1; then
		echo "check-reproducible: required tool not found: $tool" >&2
		exit 1
	fi
done

commit="${COMMIT:-}"
if [[ -z "$commit" ]] && command -v git >/dev/null 2>&1; then
	top="$(git -C "$root" rev-parse --show-toplevel 2>/dev/null || true)"
	root_real="$(cd "$root" && pwd -P)"
	if [[ -n "$top" && "$(cd "$top" && pwd -P)" == "$root_real" ]]; then
		commit="$(git -C "$root" rev-parse --short HEAD)"
	fi
fi
if [[ -z "$commit" && -f "$root/version/commit.txt" ]]; then
	commit="$(tr -d '[:space:]' < "$root/version/commit.txt")"
fi
if [[ -z "$commit" || "$commit" == "dev" || "$commit" == "unknown" ]]; then
	# Deterministic fallback for an unstamped, non-git source copy.
	commit="reproducible"
fi

work="$(mktemp -d "${TMPDIR:-/tmp}/yoshinon-repro.XXXXXX")"
cleanup() {
	rm -rf "$work"
}
trap cleanup EXIT HUP INT TERM

copy_source() {
	local dest="$1"
	mkdir -p "$dest"
	tar -cf - \
		--exclude='./.git' \
		--exclude='./yoshinon' \
		--exclude='./dist' \
		--exclude='*.tar.gz' \
		--exclude='./tmpfile' \
		-C "$root" . | tar -xf - -C "$dest"
}

set_mtime() {
	local dir="$1"
	local epoch="$2"
	find "$dir" -exec touch -h -d "@$epoch" {} +
}

build_one() {
	local label="$1"
	local dir="$2"
	local epoch="$3"
	echo "check-reproducible: building $label at $dir (CGO_ENABLED=0, SOURCE_DATE_EPOCH=$epoch)" >&2
	if ! env SOURCE_DATE_EPOCH="$epoch" CGO_ENABLED=0 \
		make -C "$dir" COMMIT="$commit" all >"$work/build-$label.log" 2>&1; then
		cat "$work/build-$label.log" >&2
		exit 1
	fi

	local bin="$dir/yoshinon"
	if command -v go >/dev/null 2>&1; then
		if ! go version -m "$bin" | grep -q 'CGO_ENABLED=0'; then
			echo "check-reproducible: $label binary was not built with CGO_ENABLED=0" >&2
			exit 1
		fi
	fi
	if command -v ldd >/dev/null 2>&1; then
		if ldd "$bin" >/dev/null 2>&1; then
			echo "check-reproducible: $label binary is dynamically linked" >&2
			exit 1
		fi
	fi
	sha256sum "$bin" | cut -d ' ' -f 1
}

first_dir="$work/first"
second_dir="$work/a/longer/second/build-path"
first_epoch=1700000000
second_epoch=1800000000

copy_source "$first_dir"
copy_source "$second_dir"
set_mtime "$first_dir" "$first_epoch"
set_mtime "$second_dir" "$second_epoch"

first_hash="$(build_one first "$first_dir" "$first_epoch")"
second_hash="$(build_one second "$second_dir" "$second_epoch")"

if [[ "$first_hash" != "$second_hash" ]]; then
	echo "check-reproducible: FAILED: builds differ" >&2
	echo "  first  ($first_epoch): $first_hash" >&2
	echo "  second ($second_epoch): $second_hash" >&2
	exit 1
fi

echo "check-reproducible: static builds match: $first_hash (commit $commit, epochs $first_epoch/$second_epoch)"
