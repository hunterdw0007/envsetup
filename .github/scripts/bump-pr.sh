#!/usr/bin/env bash
#
#
set -euo pipefail

cd "$(git rev-parse --show-toplevel)"
changes=${1:?the list of changes bump-versions.sh printed}
repo=${GITHUB_REPOSITORY:?owner/repo, as GitHub Actions sets it}
server=${GITHUB_SERVER_URL:-https://github.com}
branch=${BUMP_BRANCH:-bump-versions}
file=${BUMP_FILE:-installers/versions.txt}
title=${BUMP_TITLE:-"fix(installers): bump pinned tool versions"}
merge=${BUMP_MERGE:-false}
if grep -qF 'same version, other checksums' "$changes"; then merge=false; fi

if git diff --quiet -- "$file"; then
	echo "$file has no changes."
	exit 0
fi
export GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=core.hooksPath GIT_CONFIG_VALUE_0=/dev/null
if [[ -n "${PUSH_TOKEN:-}" ]]; then
	export GIT_CONFIG_COUNT=2 GIT_CONFIG_KEY_1="http.$server/.extraheader"
	GIT_CONFIG_VALUE_1="AUTHORIZATION: basic $(printf 'x-access-token:%s' "$PUSH_TOKEN" | base64 -w0)"
	export GIT_CONFIG_VALUE_1
fi
same=false
if git fetch -q origin "refs/heads/$branch" 2>/dev/null; then
	if [[ "${BUMP_COMPARE:-}" == list ]]; then
		new_items=$(grep '^- ' "$changes" || true)
		old_items=$(git log -1 --format=%B --author='github-actions\[bot\]' FETCH_HEAD | grep '^- ' || true)
		if [[ -n "$new_items" && "$new_items" == "$old_items" ]]; then same=true; fi
	elif git diff --quiet FETCH_HEAD -- "$file"; then
		same=true
	fi
fi
if "$same"; then
	echo "$branch already has this change to $file."
	exit 0
fi

git add "$file"
git -c user.name='github-actions[bot]' -c user.email='41898282+github-actions[bot]@users.noreply.github.com' \
	commit -q -F - <<EOF
$title

$(<"$changes")
EOF
git push -q --force origin "HEAD:refs/heads/$branch"

body=$(mktemp)
trap 'rm -f "$body"' EXIT
if [[ -n "${BUMP_BODY:-}" ]]; then
	cp "$BUMP_BODY" "$body"
else
	if "$merge"; then
		how="This PR merges itself after CI and the distros run pass. If one of them fails, the PR stays open."
	else
		how="A person must merge this PR. The list below says why."
	fi
	cat >"$body" <<EOF
This is the weekly bump of \`installers/versions.txt\`, from \`.github/scripts/bump-versions.sh\`.
It has the newest release of each tool.
It also has the sha256 that each project publishes for each download.

$how

$(<"$changes")

## Test plan
- [ ] CI passes. The smoke test checks that every pinned name has a line and hashes.
- [ ] The [distros run on \`$branch\`]($server/$repo/actions/workflows/distros.yml?query=branch%3A$branch) installed the work profile's tools from these pins on every distro. The tools are kubectl, helm, gh, terraform and awscli.

No check installs the extras (k9s, lazygit, mise, starship, uv, yq).

The script writes this PR again each week while it is open. It replaces any edits pushed to \`$branch\`.
EOF
fi
if [[ -n "$(gh pr list --repo "$repo" --head "$branch" --state open --json number --jq '.[].number')" ]]; then
	gh pr edit "$branch" --repo "$repo" --body-file "$body"
else
	gh pr create --repo "$repo" --base main --head "$branch" --title "$title" --body-file "$body"
fi
if ! gh workflow run distros.yml --repo "$repo" --ref "$branch" -f merge="$merge"; then
	echo "::warning::Couldn't start the distros workflow on $branch. Check that the token has Actions: write. Then start the workflow by hand."
fi
