#!/usr/bin/env bash
set -euo pipefail

# fix_problems.sh
# - Rename old folders like: problems/0001_Two_Sum -> problems/0001-two-sum
# - Add README.md if missing
#
# Usage:
#   bash fix_problems.sh          # apply changes
#   bash fix_problems.sh --dry    # preview only

DRY=0
if [[ "${1:-}" == "--dry" ]]; then
  DRY=1
fi

PROBLEMS_DIR="problems"

if [[ ! -d "$PROBLEMS_DIR" ]]; then
  echo "Error: '$PROBLEMS_DIR' directory not found in current path."
  exit 1
fi

# choose mv command: prefer git mv when inside a git repo
MV_CMD="mv"
if command -v git >/dev/null 2>&1; then
  if git rev-parse --is-inside-work-tree >/dev/null 2>&1; then
    MV_CMD="git mv"
  fi
fi

slugify() {
  # input: "Two_Sum" or "Two Sum" or "two__sum"
  # output: "two-sum"
  local s="$1"
  # lowercase
  s="$(echo "$s" | tr '[:upper:]' '[:lower:]')"
  # underscores/spaces -> hyphen
  s="$(echo "$s" | sed -E 's/[ _]+/-/g')"
  # remove invalid chars (keep a-z0-9-)
  s="$(echo "$s" | sed -E 's/[^a-z0-9-]+/-/g')"
  # collapse multiple hyphens
  s="$(echo "$s" | sed -E 's/-+/-/g')"
  # trim hyphens
  s="$(echo "$s" | sed -E 's/^-+//; s/-+$//')"
  echo "$s"
}

make_readme_if_missing() {
  local dir="$1"
  local id_raw="$2"
  local slug="$3"
  local readme="$dir/README.md"

  if [[ -f "$readme" ]]; then
    return 0
  fi

  local title="${slug//-/ }"
  # make a nicer title (Title Case-ish) - simple: uppercase first letter of each word
  # macOS bash has limited features; use awk
  title="$(echo "$title" | awk '{
    for (i=1;i<=NF;i++){
      $i=toupper(substr($i,1,1)) substr($i,2)
    }
    print
  }')"

  local content
  content="# LeetCode ${id_raw} - ${slug}

Difficulty: Unknown

## 解題思路
-

## 複雜度
- Time: O(?)
- Space: O(?)

## 邊界案例
-
"

  if [[ $DRY -eq 1 ]]; then
    echo "DRY: create $readme"
  else
    printf "%s" "$content" > "$readme"
  fi
}

echo "Using move command: $MV_CMD"
echo "Dry run: $DRY"
echo

# iterate directories under problems
while IFS= read -r -d '' path; do
  base="$(basename "$path")"

  # match: 4 digits + "_" + rest OR 4 digits + "-" + rest (we only want old underscore style)
  if [[ ! "$base" =~ ^([0-9]{4})_(.+)$ ]]; then
    continue
  fi

  id="${BASH_REMATCH[1]}"
  rest="${BASH_REMATCH[2]}"

  slug="$(slugify "$rest")"
  if [[ -z "$slug" ]]; then
    echo "Skip (cannot slugify): $path"
    continue
  fi

  newbase="${id}-${slug}"
  newpath="${PROBLEMS_DIR}/${newbase}"

  if [[ "$path" == "$newpath" ]]; then
    # already ok
    make_readme_if_missing "$path" "$((10#$id))" "$slug"
    continue
  fi

  if [[ -e "$newpath" ]]; then
    echo "Skip (target exists): $path -> $newpath"
    # still try to add README to existing target
    make_readme_if_missing "$newpath" "$((10#$id))" "$slug"
    continue
  fi

  echo "Rename: $path -> $newpath"
  if [[ $DRY -eq 0 ]]; then
    # shellcheck disable=SC2086
    $MV_CMD "$path" "$newpath"
  fi

  # id_raw without leading zeros for display
  make_readme_if_missing "$newpath" "$((10#$id))" "$slug"

done < <(find "$PROBLEMS_DIR" -mindepth 1 -maxdepth 1 -type d -print0)

echo
echo "Done."
echo "Tip: run with --dry to preview, and run 'git status' to review changes."