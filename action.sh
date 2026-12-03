#!/usr/bin/env bash
# The Action's work: measure the realm on the PR head and on its base,
# then post one comment with the diff (updated in place on every push).
# Needs RUNNER_TEMP with costcard and gno inside, and REALM. BASE_SHA and PR are empty outside pull requests.
set -euo pipefail

cc="$RUNNER_TEMP/costcard"
root="$RUNNER_TEMP/gno"
out="$RUNNER_TEMP/costcard-out"
mkdir -p "$out"
scenario="$(realpath "${SCENARIO:-$REALM/costcard.toml}")"

"$cc" run -root "$root" -scenario "$scenario" -json "$out/head.json" "$REALM" > "$out/head.md"

body="$out/comment.md"
echo '<!-- costcard -->' > "$body"
base_ok=""
if [ -n "${BASE_SHA:-}" ]; then
  git cat-file -e "$BASE_SHA^{commit}" 2>/dev/null || git fetch -q --depth 1 origin "$BASE_SHA"
  git worktree add -q --detach "$out/base" "$BASE_SHA"
  # The head's scenario runs on both sides, so the two cards compare the same calls.
  if [ -f "$out/base/$REALM/gnomod.toml" ] &&
     "$cc" run -root "$root" -scenario "$scenario" -json "$out/base.json" "$out/base/$REALM" > /dev/null 2> "$out/base.err"; then
    base_ok=1
  fi
fi

if [ -n "$base_ok" ]; then
  "$cc" diff "$out/base.json" "$out/head.json" >> "$body"
  printf '\n<details><summary>Full cost card</summary>\n\n' >> "$body"
  cat "$out/head.md" >> "$body"
  printf '\n</details>\n' >> "$body"
else
  cat "$out/head.md" >> "$body"
  if [ -s "$out/base.err" ] 2>/dev/null; then
    printf '\nThe base branch could not run this scenario: `%s`\n' "$(tail -1 "$out/base.err")" >> "$body"
  fi
fi

[ -z "${GITHUB_STEP_SUMMARY:-}" ] || cat "$body" >> "$GITHUB_STEP_SUMMARY"

if [ -n "${PR:-}" ]; then
  api="repos/$GITHUB_REPOSITORY/issues"
  id="$(gh api "$api/$PR/comments" --paginate --jq '.[] | select(.body | startswith("<!-- costcard -->")) | .id' | tail -1)"
  if [ -n "$id" ]; then
    gh api -X PATCH "$api/comments/$id" -F body=@"$body" > /dev/null
  else
    gh api "$api/$PR/comments" -F body=@"$body" > /dev/null
  fi
fi
