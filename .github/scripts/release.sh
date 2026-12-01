#!/usr/bin/env bash
#
#
set -euo pipefail

cd "$(git rev-parse --show-toplevel)"
base=${GITHUB_SHA:?the commit CI checked out}
repo=${GITHUB_REPOSITORY:?owner/repo, as GitHub Actions sets it}
server=${GITHUB_SERVER_URL:-https://github.com}

envsetup::release_tag() {
	local tag=
	read -r tag < <(git tag --contains HEAD --list 'v[0-9]*' --sort=v:refname) || true
	echo "$tag"
}

envsetup::notes() {
	local line inside=0 notes=
	while IFS= read -r line; do
		if [[ "$line" == "## "* ]]; then
			if ((inside)); then break; fi
			if [[ "$line" == "## $1 "* || "$line" == "## $1" ]]; then inside=1; fi
		elif ((inside)); then
			notes+=$line$'\n'
		fi
	done < <(git show "$1:CHANGELOG.md")
	while [[ "$notes" == $'\n'* ]]; do notes=${notes#$'\n'}; done
	while [[ "$notes" == *$'\n\n' ]]; do notes=${notes%$'\n'}; done
	printf '%s' "$notes"
}

assets=(envsetup-linux-amd64 envsetup-linux-arm64 SHA256SUMS)

envsetup::build() {
	local arch src=$2/src
	mkdir "$src"
	git archive "$1" | tar -x -C "$src"
	for arch in amd64 arm64; do
		(cd "$src" && env -u PUSH_TOKEN -u GH_TOKEN CGO_ENABLED=0 GOOS=linux GOARCH="$arch" \
			go build -trimpath -ldflags "-X main.version=$1" -o "$2/envsetup-linux-$arch" ./cmd/envsetup)
	done
	(cd "$2" && sha256sum envsetup-linux-amd64 envsetup-linux-arm64 >SHA256SUMS)
}

envsetup::bump() {
	local rc=0 tag
	tag=$(envsetup::release_tag)
	if [[ -n "$tag" ]]; then
		echo "$tag already includes this commit."
		return 0
	fi
	export GIT_AUTHOR_NAME='github-actions[bot]' GIT_COMMITTER_NAME='github-actions[bot]'
	export GIT_AUTHOR_EMAIL='41898282+github-actions[bot]@users.noreply.github.com'
	export GIT_COMMITTER_EMAIL=$GIT_AUTHOR_EMAIL
	cz bump --yes --git-output-to-stderr || rc=$?
	if ((rc == 21)); then
		echo "No commit since the last release needs a new version. Nothing to release."
	elif ((rc != 0)); then
		return "$rc"
	fi
}

envsetup::publish() {
	local tag prev name have missing=()
	tag=$(envsetup::release_tag)
	if [[ -z "$tag" ]]; then
		echo "Nothing to release."
		return 0
	fi
	dist=$(mktemp -d)
	trap 'rm -rf "$dist"' EXIT
	if [[ "$(git rev-parse HEAD)" != "$base" ]]; then
		envsetup::build "$tag" "$dist"
		export GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=core.hooksPath GIT_CONFIG_VALUE_0=/dev/null
		if [[ -n "${PUSH_TOKEN:-}" ]]; then
			export GIT_CONFIG_COUNT=2 GIT_CONFIG_KEY_1="http.$server/.extraheader"
			GIT_CONFIG_VALUE_1="AUTHORIZATION: basic $(printf 'x-access-token:%s' "$PUSH_TOKEN" | base64 -w0)"
			export GIT_CONFIG_VALUE_1
		fi
		if ! git push --atomic origin HEAD:refs/heads/main "refs/tags/$tag"; then
			git fetch -q origin main
			if [[ "$(git rev-parse FETCH_HEAD)" != "$base" ]]; then
				echo "::warning::main got a new commit while this ran, so $tag was not pushed. The next commit on main that passes CI also releases these commits."
				return 0
			fi
			return 1
		fi
		echo "Pushed $tag."
	fi

	if have=$(gh release view "$tag" --repo "$repo" --json assets --jq '.assets[].name' 2>/dev/null); then
		for name in "${assets[@]}"; do
			[[ $'\n'"$have"$'\n' == *$'\n'"$name"$'\n'* ]] || missing+=("$dist/$name")
		done
		if ((${#missing[@]} == 0)); then
			echo "$tag is already released."
			return 0
		fi
		[[ -f "$dist/SHA256SUMS" ]] || envsetup::build "$tag" "$dist"
		gh release upload "$tag" --repo "$repo" "${missing[@]}"
		echo "Uploaded ${#missing[@]} missing file(s) to $tag."
		return 0
	fi
	[[ -f "$dist/SHA256SUMS" ]] || envsetup::build "$tag" "$dist"
	body=$dist/notes
	{
		envsetup::notes "$tag"
		cat <<NOTES

### Install this version

\`\`\`sh
curl -fsSL https://raw.githubusercontent.com/$repo/main/install.sh | ENVSETUP_VERSION=$tag bash
\`\`\`

This command also switches a machine with another release to $tag. Leave out \`ENVSETUP_VERSION\` to get the newest release.
NOTES
		if prev=$(git describe --tags --abbrev=0 --match 'v[0-9]*' "$tag^" 2>/dev/null); then
			printf '\n**Full diff**: %s/%s/compare/%s...%s\n' "$server" "$repo" "$prev" "$tag"
		fi
	} >"$body"
	gh release create "$tag" "${assets[@]/#/$dist/}" --repo "$repo" --verify-tag --title "$tag" --notes-file "$body"
}

case ${1:-} in
bump) envsetup::bump ;;
publish) envsetup::publish ;;
*)
	echo "Usage: $0 bump|publish" >&2
	exit 2
	;;
esac
