#!/usr/bin/env bash
#------------------------
#
# Objective: run quick checks before a commit or push - see CONTRIBUTING.md.
#
# Install it once per clone (from the repository root):
#   ln -sf "$(pwd)/scripts/pre-commit.sh" .git/hooks/pre-commit
#   ln -sf "$(pwd)/scripts/pre-commit.sh" .git/hooks/pre-push
#
# What it does:
#   1. gofmt -w on lessons/ and tools/ (the legacy src/ is left as is);
#   2. go vet and the short test suite of lessons/ and tools/;
#   3. the Markdown checks (make docs-check).
#
# References:
# https://git-scm.com/book/en/v2/Customizing-Git-Git-Hooks
# https://hackernoon.com/automate-your-workflow-with-git-hooks-fef5d9b2a58c
# https://stackoverflow.com/questions/4774054/reliable-way-for-a-bash-script-to-get-the-full-path-to-itself
#------------------------

# If any command inside the script returns an error, exit with that error
set -e

DEBUG=false

# The hook runs from .git/hooks/ (through the symbolic link) or from
# scripts/; either way, the repository root is what git reports.
cd "$(git rev-parse --show-toplevel)"

if $DEBUG; then
  echo "[DEBUG] Running from $(pwd)"
fi

gofmt -w lessons/ tools/
make --no-print-directory vet test-short docs-check
