#!/bin/bash
# PreToolUse guard: the instructor writes tests, the learner writes solutions.
# Blocks Edit/Write/MultiEdit on git-tracked, non-test .go files under phase-*/.
# Allowed: _test.go files, new/untracked files (fresh scaffolds), anything outside phase-*/.
input=$(cat)
file=$(printf '%s' "$input" | jq -r '.tool_input.file_path // empty')
[ -z "$file" ] && exit 0

root=$(printf '%s' "$input" | jq -r '.cwd // empty')
root=$(git -C "${CLAUDE_PROJECT_DIR:-$root}" rev-parse --show-toplevel 2>/dev/null) || exit 0
rel=${file#"$root"/}

case "$rel" in
  phase-*/*_test.go) exit 0 ;;
  phase-*/*.go) ;;
  *) exit 0 ;;
esac

if git -C "$root" ls-files --error-unmatch -- "$rel" >/dev/null 2>&1; then
  echo "Blocked: $rel is the learner's solution file. The instructor writes tests, not solutions (see CLAUDE.md). Give a hint instead. If planted scaffold code truly needs a fix, tell the learner exactly what to change." >&2
  exit 2
fi
exit 0
