#!/usr/bin/env bash
# 最新の v* タグ以降のコミット（Conventional Commits）から次のバージョンを決めて出力する.
# リリース不要（feat / fix / perf / 破壊的変更がない）なら何も出力しない.
set -euo pipefail

last=$(git describe --tags --abbrev=0 --match 'v[0-9]*' 2>/dev/null || echo v0.0.0)
if [ "$last" = v0.0.0 ]; then
	range=HEAD
else
	range="$last..HEAD"
fi

# マージコミットの "Merge pull request ..." は判定に使わない.
log=$(git log --no-merges --format='%s%n%b' "$range")

type_re='^[a-z]+(\([^)]*\))?'
if grep -qE "${type_re}!:" <<<"$log" || grep -qE '^BREAKING[ -]CHANGE:' <<<"$log"; then
	bump=major
elif grep -qE '^feat(\([^)]*\))?:' <<<"$log"; then
	bump=minor
elif grep -qE '^(fix|perf)(\([^)]*\))?:' <<<"$log"; then
	bump=patch
else
	exit 0
fi

IFS=. read -r major minor patch <<<"${last#v}"
case $bump in
major) echo "v$((major + 1)).0.0" ;;
minor) echo "v$major.$((minor + 1)).0" ;;
patch) echo "v$major.$minor.$((patch + 1))" ;;
esac
