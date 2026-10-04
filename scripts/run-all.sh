#!/usr/bin/env bash
# Runs every lesson's program, in order, with example arguments - see
# `make run-all` in the Makefile and docs/LEARNING-PATH.md.
#
# Skipped on purpose (they need you in the loop or something external):
#   16_http_server_client  - a server that runs until Ctrl+C
#   20_prometheus_exporter - a server that runs until Ctrl+C
#   21_aws_sdk_s3          - needs AWS credentials or a local emulator
# Run those by hand, following their README's "Executar" section.
#
# Written for bash 3.2 (macOS's default /bin/bash) as well as newer bash.

set -u

cd "$(dirname "$0")/../lessons" || exit 1

failed=0
for dir in [0-9][0-9]_*/; do
  dir="${dir%/}"
  case "$dir" in
    14_cli_tool) args=(-env stg -replicas 2 web api) ;;
    15_files_config) args=(15_files_config/testdata/app.yaml) ;;
    16_http_server_client | 20_prometheus_exporter | 21_aws_sdk_s3)
      echo "=== $dir (skipped - see scripts/run-all.sh)"
      echo
      continue
      ;;
    17_exec_commands) args=(-- go version) ;;
    19_concurrent_health_checker) args=(-file 19_concurrent_health_checker/testdata/endpoints.txt) ;;
    *) args=() ;;
  esac
  echo "=== go run ./$dir ${args[*]:-}"
  if ! go run "./$dir" ${args[@]+"${args[@]}"}; then
    echo "!!! $dir exited with an error" >&2
    failed=$((failed + 1))
  fi
  echo
done

if [ "$failed" -gt 0 ]; then
  echo "$failed lesson(s) failed." >&2
  exit 1
fi
echo "Every lesson ran successfully."
