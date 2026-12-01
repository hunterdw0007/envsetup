# 0004. Automated update PRs

**Status:** accepted, 2026-12-01. Recorded from code comments.

## Context

Three bots open PRs that keep envsetup current:

- `bump-versions` updates the pinned tools in `installers/versions.txt` every Monday.
- `drop-eol-distros` drops distro releases past their security support on the 2nd of each month.
- Dependabot updates the GitHub Actions that the workflows use every week.

`bump-versions.sh` and `drop-eol-distros.sh` write the change.
`bump-pr.sh` opens or updates the PR for both.

## Decisions

### 1. Lookups happen only here

- Lookups of the newest release live only in `bump-versions.sh`, never in `lib/`.
- Installs use the pins, not the newest version on that day.
- github.com redirects `releases/latest` to the tag.
  So the script needs no GitHub API and has no rate limit.
- Each tool has one `pin_<name>` function, which prints `<version> <key>=<sha256>...`.
- Each key is the platform that the installer asks `envsetup::pin` for.
- AWS tags releases on GitHub, but publishes no GitHub releases.
  The install checks AWS's signature instead, so only the version is pinned.
- uv's tags have no "v".
- yq's checksums file lists many hashes for each file.
  `checksums_hashes_order` gives their order.
- A failed lookup stops the script before the file changes.

### 2. The PR shows what changed

- Each script prints its changes as a Markdown list.
- `bump-pr.sh` puts the list in the commit and in the PR.
- The same version with new hashes means that a project replaced a release's files.
  A person finds out why before the merge.

### 3. One PR for each bot, and no needless pushes

- Each bot keeps one branch and one PR, and updates them.
- A push of the same change would only run CI again, so the script skips it.
- Each week the branch gets a new commit on top of `main`, so it never falls behind.
  That push replaces anything that someone pushed to the branch by hand.
- People push doc fixes to the `drop-eol-distros` branch.
  So that bot compares its list of changes (`BUMP_COMPARE=list`), not the file.
  The bot's last commit holds the old list.
  So a change to the file on `main` does not erase people's fixes.

### 4. The bots push with RELEASE_TOKEN

- A push or PR made with `GITHUB_TOKEN` starts no workflows, so the PR would get no CI.
- So the PR step uses `RELEASE_TOKEN`.
  It needs write access to Contents, Pull requests and Actions.
- The workflows' own permission is `contents: read`.
- `.git/config` holds no token while the lookups run.
  Only the last step gets a token.
- The git config goes through the environment, and hooks are off, as in the release flow.
- After a bump, `bump-pr.sh` starts the distros workflow on the PR's branch.
  That run installs the work profile's tools from the new pins.

### 5. Distro releases leave on a fixed rule

- README.md ("Supported systems") states the rule.
- endoflife.date gives each release's end of security support.
- Each image in `tests/distros/run.sh` needs a row in the script's table.
  The row names the image, the product, the cycle, the field and the name in docs.
- The field's meaning differs for each product.
  So each row names the column title on the product's page.
- A rolling distro has no end date, so its product is "-".
- A missing row, a changed API or a changed `run.sh` stops the script on purpose.
  The workflow's `issues: write` job then opens an issue, so someone sees it.
  That job runs no repo code.
- A person fixes each doc that the list names, on the PR's branch.
- `CHANGELOG.md` keeps its history.
  The script's table and the test's fixed data name releases on purpose.

### 6. The tests use fixed data

- `tests/eol.sh` runs a copy of the script in a temporary repo with a small `run.sh`.
- A folder of JSON files stands in for the API, through `file://` URLs.
  So the test uses no network.
- In the fake data, Debian's `eol` is later than its support.
  So a check catches a script that reads the wrong field.
- `bump-pr.sh` pushes to a local test remote, and a fake gh does nothing.

### 7. Script settings

`bump-pr.sh <changes.md>` takes the list that the other script printed.
The workflows set these variables:

| Variable | Meaning | Default |
| --- | --- | --- |
| `BUMP_BRANCH` | The PR's branch | `bump-versions` |
| `BUMP_FILE` | The file that the PR changes | `installers/versions.txt` |
| `BUMP_TITLE` | The PR's title and the commit's first line | |
| `BUMP_BODY` | A file with the PR's description | the script's own text |
| `BUMP_COMPARE` | `list` compares the list of changes, not the file | |
| `PUSH_TOKEN`, `GH_TOKEN` | Tokens for the push and the PR; never `GITHUB_TOKEN` | |

`drop-eol-distros.sh` reads these variables, and needs curl, jq and git:

| Variable | Meaning | Default |
| --- | --- | --- |
| `EOL_TODAY` | The date to compare with, as `YYYY-MM-DD` | today, in UTC |
| `EOL_API` | The endoflife.date API | `https://endoflife.date/api` |

`bump-versions.sh` needs curl and git.
