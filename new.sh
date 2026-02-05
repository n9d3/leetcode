#!/usr/bin/env bash
set -euo pipefail

if [[ $# -lt 2 ]]; then
  echo "Usage: $0 <id> <slug>"
  echo "Example: $0 1 two-sum"
  exit 1
fi

ID_RAW="$1"
SLUG="$2"

# normalize id => 4 digits
ID_PADDED="$(printf "%04d" "$ID_RAW")"
DIR="problems/${ID_PADDED}-${SLUG}"
PKG="p${ID_PADDED}"

# sanity checks
if [[ "$SLUG" =~ [A-Z] ]]; then
  echo "Error: slug should be lowercase (kebab-case)."
  exit 1
fi
if [[ "$SLUG" =~ [^a-z0-9-] ]]; then
  echo "Error: slug should contain only [a-z0-9-]."
  exit 1
fi
if [[ -d "$DIR" ]]; then
  echo "Error: directory already exists: $DIR"
  exit 1
fi

mkdir -p "$DIR/variants"

# README.md
cat > "$DIR/README.md" <<EOF
# LeetCode ${ID_RAW} - ${SLUG}

Difficulty: Unknown

## 解題思路
-

## 複雜度
- Time: O(?)
- Space: O(?)

## 邊界案例
-
EOF

# variants/README.md
cat > "$DIR/variants/README.md" <<EOF
# Variants / Follow-ups

-
EOF

# solution.go
cat > "$DIR/solution.go" <<EOF
package ${PKG}

// TODO: implement
func solve() {}
EOF

# solution_test.go
cat > "$DIR/solution_test.go" <<EOF
package ${PKG}

import "testing"

func TestSolve(t *testing.T) {
	t.Run("todo", func(t *testing.T) {
		t.Skip("TODO: add test cases")
	})
}
EOF

echo "✅ Created:"
echo "  $DIR"
echo "  package: $PKG"
