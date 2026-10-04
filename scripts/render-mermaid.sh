#!/usr/bin/env bash
# Extracts every ```mermaid block from the repository's Markdown files
# (except the legacy src/ directory) and renders it with the Mermaid CLI,
# so syntax errors are caught before they reach GitHub. Output (one SVG
# per diagram) goes to .diagrams/, which git ignores.
#
# Run it with `make diagrams` or directly:
#   bash scripts/render-mermaid.sh
#
# Needs Node.js (npx) - installed by `mise install` (mise.toml).
# Reference: https://github.com/mermaid-js/mermaid-cli

set -euo pipefail

cd "$(dirname "$0")/.."

MERMAID_CLI_VERSION="${MERMAID_CLI_VERSION:-12.0.0}"
OUT_DIR=".diagrams"

if ! command -v npx >/dev/null 2>&1; then
  echo "npx not found - install Node.js with 'mise install' (see REQUIREMENTS.md section 3)." >&2
  exit 1
fi

rm -rf "$OUT_DIR"
mkdir -p "$OUT_DIR"

count=0
while IFS= read -r file; do
  base="$(echo "$file" | sed 's|^\./||; s|/|__|g; s|\.md$||')"
  # awk writes block N of the file to $OUT_DIR/<file>-N.mmd
  awk -v out="$OUT_DIR/$base" '
    /^```mermaid[[:space:]]*$/ { n++; inblock = 1; next }
    /^```[[:space:]]*$/ && inblock { inblock = 0; close(f); next }
    inblock { f = out "-" n ".mmd"; print > f }
  ' "$file"
done < <(find . -name '*.md' -not -path './src/*' -not -path './.git/*' -not -path './node_modules/*' -not -path "./$OUT_DIR/*" | sort)

shopt -s nullglob
failed=()
for mmd in "$OUT_DIR"/*.mmd; do
  count=$((count + 1))
  echo "rendering $mmd"
  if ! npx -y -p "@mermaid-js/mermaid-cli@${MERMAID_CLI_VERSION}" mmdc --quiet -i "$mmd" -o "${mmd%.mmd}.svg" >"${mmd%.mmd}.log" 2>&1; then
    echo "  FAILED - see ${mmd%.mmd}.log"
    failed+=("$mmd")
  fi
done

if [ "${#failed[@]}" -gt 0 ]; then
  echo "${#failed[@]} of $count diagram(s) failed:" >&2
  printf "  %s\n" "${failed[@]}" >&2
  exit 1
fi
echo "Rendered $count diagram(s) into $OUT_DIR/."
