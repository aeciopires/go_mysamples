#!/usr/bin/env bash
# Checks that your operating system is supported and that every tool this
# repository needs is installed - see REQUIREMENTS.md, especially section 1
# (supported operating systems) and section 3 (required software), which
# this script's checks and version numbers are kept in sync with.
#
# Run it with `make check` (see the Makefile) or directly:
#   bash scripts/check-deps.sh
#
# Written for bash 3.2 (macOS's default /bin/bash) as well as newer bash -
# no associative arrays, no `${var,,}`, no `sort -V` (a GNU-only flag the
# default BSD `sort` on macOS does not have) - see ver_ge() below instead.
# It never installs anything.

set -u

FAIL_COUNT=0
WARN_COUNT=0

# --- output helpers ----------------------------------------------------

if [ -t 1 ]; then
  C_OK="\033[32m"
  C_WARN="\033[33m"
  C_FAIL="\033[31m"
  C_RESET="\033[0m"
else
  C_OK=""
  C_WARN=""
  C_FAIL=""
  C_RESET=""
fi

section() {
  echo ""
  echo "== $1 =="
}

ok() {
  printf "  ${C_OK}[ OK ]${C_RESET} %s\n" "$1"
}

warn() {
  printf "  ${C_WARN}[WARN]${C_RESET} %s\n" "$1"
  WARN_COUNT=$((WARN_COUNT + 1))
}

fail() {
  printf "  ${C_FAIL}[FAIL]${C_RESET} %s\n" "$1"
  FAIL_COUNT=$((FAIL_COUNT + 1))
}

# ver_ge HAVE WANT - true (exit 0) if version HAVE >= WANT, comparing
# dot-separated numeric fields (so "1.9" < "1.10", unlike a plain string
# compare).
ver_ge() {
  awk -v have="$1" -v want="$2" '
    BEGIN {
      n1 = split(have, h, ".")
      n2 = split(want, w, ".")
      max = (n1 > n2 ? n1 : n2)
      for (i = 1; i <= max; i++) {
        hv = (i <= n1) ? h[i] + 0 : 0
        wv = (i <= n2) ? w[i] + 0 : 0
        if (hv > wv) { exit 0 }
        if (hv < wv) { exit 1 }
      }
      exit 0
    }'
}

# first_version TEXT - extracts the first "N.N" or "N.N.N" substring.
first_version() {
  echo "$1" | grep -oE '[0-9]+\.[0-9]+(\.[0-9]+)?' | head -n 1
}

REQUIREMENTS_HINT="See REQUIREMENTS.md, section 3, for what this is for and the install command for your OS."

# --- operating system ----------------------------------------------------

check_os() {
  section "Operating system (REQUIREMENTS.md section 1)"

  os="$(uname -s)"
  arch="$(uname -m)"

  case "$os" in
    Linux)
      distro="unknown"
      distro_ver="unknown"
      if [ -r /etc/os-release ]; then
        # shellcheck disable=SC1091  # a standard system file, not part of this repo
        distro="$(. /etc/os-release && echo "$ID")"
        # shellcheck disable=SC1091
        distro_ver="$(. /etc/os-release && echo "$VERSION_ID")"
      fi
      if grep -qi microsoft /proc/version 2>/dev/null; then
        wsl=" (WSL2)"
      else
        wsl=""
      fi
      if [ "$distro" != "ubuntu" ]; then
        warn "Detected Linux distro '$distro' ($arch)$wsl - this repository is tested on Ubuntu 22.04/24.04/26.04 (amd64). Other distros may still work; see REQUIREMENTS.md section 1."
      elif [ "$arch" != "x86_64" ]; then
        warn "Detected Ubuntu $distro_ver on '$arch'$wsl - this repository is tested on amd64 (x86_64); see REQUIREMENTS.md section 1."
      else
        case "$distro_ver" in
          22.04 | 24.04 | 26.04)
            ok "Ubuntu $distro_ver ($arch)$wsl - supported"
            ;;
          *)
            warn "Ubuntu $distro_ver ($arch)$wsl detected - this repository is tested on 22.04/24.04/26.04; see REQUIREMENTS.md section 1."
            ;;
        esac
      fi
      ;;
    Darwin)
      macos_ver="$(sw_vers -productVersion 2>/dev/null || echo "")"
      if [ "$arch" != "arm64" ] && [ "$arch" != "x86_64" ]; then
        warn "macOS on unexpected architecture '$arch' - see REQUIREMENTS.md section 1."
      elif [ -z "$macos_ver" ]; then
        warn "macOS ($arch) detected, but the version could not be determined."
      elif ver_ge "$macos_ver" "13.0"; then
        ok "macOS $macos_ver ($arch) - supported"
      else
        fail "macOS $macos_ver ($arch) detected - Go 1.27 requires macOS 13 Ventura or later; see REQUIREMENTS.md section 1."
      fi
      ;;
    *)
      fail "Operating system '$os' is not directly supported. Windows users: install WSL2 with an Ubuntu distro and re-run this check inside it - see REQUIREMENTS.md section 1."
      ;;
  esac
}

# --- required software ----------------------------------------------------

check_go() {
  if ! command -v go >/dev/null 2>&1; then
    fail "go not found - run 'mise install' from this repository's root (REQUIREMENTS.md section 3.3). $REQUIREMENTS_HINT"
    return
  fi
  have="$(first_version "$(go version 2>&1)")"
  if [ -z "$have" ]; then
    warn "go found, but its version could not be parsed."
  elif ver_ge "$have" "1.27"; then
    ok "Go $have (1.27 pinned in mise.toml and the go.mod files)"
  else
    fail "Go $have found, but the lessons need Go 1.27+ (go.mod) - run 'mise install' (REQUIREMENTS.md section 3.3)."
  fi
}

# A plain "is it on PATH?" check: required tools fail, others warn.
check_command() {
  name="$1"; level="$2"; why="$3"
  if command -v "$name" >/dev/null 2>&1; then
    have="$(first_version "$("$name" --version 2>&1 | head -n 1)")"
    ok "$name${have:+ $have} found"
  elif [ "$level" = "required" ]; then
    fail "$name not found ($why). $REQUIREMENTS_HINT"
  else
    warn "$name not found ($level - $why; see REQUIREMENTS.md section 3)."
  fi
}

check_mise() {
  if ! command -v mise >/dev/null 2>&1; then
    warn "mise not found (recommended - installs the pinned Go, golangci-lint and Node.js; without it, install them yourself). See REQUIREMENTS.md section 3.3."
    return
  fi
  ok "mise found"
}

check_golangci_lint() {
  if ! command -v golangci-lint >/dev/null 2>&1; then
    warn "golangci-lint not found (recommended - 'make lint'); run 'mise install' (REQUIREMENTS.md section 3.3)."
    return
  fi
  have="$(first_version "$(golangci-lint --version 2>&1)")"
  if [ -n "$have" ] && ver_ge "$have" "2.0"; then
    ok "golangci-lint $have (v2 config format)"
  else
    warn "golangci-lint${have:+ $have} found, but the .golangci.yml files use the v2 format - run 'mise install'."
  fi
}

check_c_compiler() {
  if [ "$(uname -s)" = "Darwin" ]; then
    ok "C compiler not needed for 'go test -race' on macOS"
    return
  fi
  if command -v gcc >/dev/null 2>&1 || command -v cc >/dev/null 2>&1; then
    ok "C compiler found ('go test -race' / 'make race' will work)"
  else
    warn "No C compiler (gcc/cc) found - 'make race' (go test -race) needs one on Linux: sudo apt-get install -y build-essential (REQUIREMENTS.md section 3.1)."
  fi
}

check_docker() {
  if ! command -v docker >/dev/null 2>&1; then
    warn "docker not found (optional - lesson 21 runs the floci AWS emulator and lesson 22 builds an image)."
    return
  fi
  have="$(first_version "$(docker --version 2>&1)")"
  if docker info >/dev/null 2>&1; then
    ok "Docker${have:+ $have} (daemon reachable)"
  else
    warn "docker${have:+ $have} found, but its daemon isn't reachable - start Docker Desktop/Colima, or the docker service."
  fi
}

# --- main ----------------------------------------------------

check_os

section "Required software (REQUIREMENTS.md section 3)"
check_go
check_command git required "clones the repository"
check_command make required "runs the Makefile shortcuts"
check_command curl required "used in the HTTP lessons"

section "Recommended software"
check_mise
check_golangci_lint
check_c_compiler

section "Optional software"
check_docker
check_command node optional "renders the Mermaid diagrams with 'make diagrams'"
check_command aws optional "inspects what lesson 21 created"
check_command jq optional "filters JSON in lessons 18 and 21"

echo ""
echo "======================================================================"
if [ "$FAIL_COUNT" -gt 0 ]; then
  printf "${C_FAIL}%s missing/unsupported required item(s), %s warning(s).${C_RESET}\n" "$FAIL_COUNT" "$WARN_COUNT"
  echo ""
  echo "See REQUIREMENTS.md for what each [FAIL] item is for and the install"
  echo "command for your operating system:"
  echo "  - Ubuntu (and WSL2): REQUIREMENTS.md section 3.1"
  echo "  - macOS:             REQUIREMENTS.md section 3.2"
  echo "======================================================================"
  exit 1
else
  printf "${C_OK}All required software found and your operating system is supported${C_RESET} (%s warning(s) - see REQUIREMENTS.md for anything marked [WARN]).\n" "$WARN_COUNT"
  echo "======================================================================"
  exit 0
fi
