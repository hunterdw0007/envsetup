#!/usr/bin/env bash
set -uo pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
T=$(mktemp -d)
trap 'rm -rf "$T"' EXIT
failures=0

check() {
	local desc=$1
	shift
	if "$@"; then
		printf '  ok    %s\n' "$desc"
	else
		printf '  FAIL  %s\n' "$desc"
		failures=$((failures + 1))
	fi
}
has() { grep -qF -- "$2" "$1"; }

mkdir -p "$T/repo/.github/scripts" "$T/repo/lib" "$T/repo/installers" "$T/repo/shell" "$T/bin" "$T/gitbin"
cp "$root"/.github/scripts/bump-{versions,pr}.sh "$T/repo/.github/scripts/"
cp "$root/lib/common.sh" "$T/repo/lib/"
cp "$root/shell/state.sh" "$T/repo/shell/"
pins=$T/repo/installers/versions.txt
echo "awscli 2.43.3" >"$pins"

echo "== The awscli lookup skips previews"
cat >"$T/gitbin/git" <<'EOF'
#!/bin/sh
for tag in 2.0.0dev0 2.44.9 2.44.10 2.45.0-credsd-preview; do
	printf '0123abc\trefs/tags/%s\n' "$tag"
done
EOF
chmod +x "$T/gitbin/git"
PATH=$T/gitbin:$PATH "$T/repo/.github/scripts/bump-versions.sh" >"$T/out" 2>"$T/err"
check "the script succeeds" test $? -eq 0
check "the pin is the newest final release" test "$(<"$pins")" = "awscli 2.44.10"
check "the list names the change" test "$(<"$T/out")" = "- awscli: 2.43.3 → 2.44.10"

echo "== The PR step"
cat >"$T/bin/gh" <<'EOF'
#!/usr/bin/env bash
printf '%s\n' "$*" >>"$GH_LOG"
while (($#)); do
	if [[ "$1" == --body-file ]]; then cp "$2" "$GH_LOG.body"; fi
	shift
done
EOF
chmod +x "$T/bin/gh"
export GH_LOG=$T/gh.log
echo "tool 1.0 linux-amd64=aaa" >"$pins"
git init -q --bare "$T/origin.git"
git -C "$T/repo" init -q
git -C "$T/repo" remote add origin "$T/origin.git"
git -C "$T/repo" add -A
git -C "$T/repo" -c user.name=me -c user.email=me@example.com commit -qm main
base=$(git -C "$T/repo" rev-parse HEAD)

pr() {
	local line=$1 change=$2
	shift 2
	rm -f "$GH_LOG" "$GH_LOG.body"
	git -C "$T/repo" reset -q --hard "$base"
	echo "$line" >"$pins"
	echo "$change" >"$T/changes.md"
	(cd "$T/repo" && env PATH="$T/bin:$PATH" GITHUB_REPOSITORY=me/envsetup "$@" \
		.github/scripts/bump-pr.sh "$T/changes.md") >"$T/pr.log" 2>&1
}
started() { has "$GH_LOG" "workflow run distros.yml --repo me/envsetup --ref bump-versions -f merge=$1"; }

pr "tool 1.1 linux-amd64=bbb" "- tool: 1.0 → 1.1" BUMP_MERGE=true
check "a new version turns the merge on" started true
check "the PR says that it merges itself" has "$GH_LOG.body" "This PR merges itself"

marker=$(grep -o 'same version, other checksums' "$root/.github/scripts/bump-versions.sh")
pr "tool 1.0 linux-amd64=ccc" "- tool: 1.0, **$marker**: check why" BUMP_MERGE=true
check "bump-versions.sh writes the text that stops the merge" test -n "$marker"
check "the same version with new checksums turns the merge off" started false
check "the PR says that a person must merge it" has "$GH_LOG.body" "A person must merge this PR"

pr "tool 1.2 linux-amd64=ddd" "- tool: 1.0 → 1.2"
check "the merge is off without BUMP_MERGE" started false

if ((failures)); then
	echo "$failures check(s) failed."
	exit 1
fi
echo "Every check passed."
