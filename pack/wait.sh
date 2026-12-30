#!/bin/sh
# Waits until this release is out and has been tried: sh pack/wait.sh, in a job of the workflow "release".
# The jobs that send the files to the other places are approved together with the signing. They may send only after the job "out", which runs
# when the public files were installed on every system. If anything failed before it, GitHub skips it, and nothing is sent.
# The job that signs the note on the version waits for "files" in the same way: sh pack/wait.sh files
set -eu
n=0 for=${1:-out}
while :; do
  # A result that is left from an earlier try counts only if it is good.
  at=$(gh api "repos/$GITHUB_REPOSITORY/actions/runs/$GITHUB_RUN_ID/jobs?filter=latest&per_page=100" \
    --jq ".jobs[] | select(.name == \"$for\" and .status == \"completed\" and (.conclusion == \"success\" or .run_attempt == $GITHUB_RUN_ATTEMPT)) | .conclusion") || at=
  case $at in
    success) echo "The job \"$for\" is done."; echo "go=1" >> "$GITHUB_OUTPUT"; exit 0 ;;
    ?*)
      if [ -z "${REAL:-}" ]; then echo "Only tried out. Nothing is sent."; exit 0; fi
      echo "::error::Nothing was sent, since something before this failed. Run the failed jobs again."; exit 1 ;;
  esac
  n=$((n + 1))
  if [ "$n" -gt "${TRIES:-600}" ]; then echo "::error::Nothing was sent: it was not ready after 5 hours."; exit 1; fi
  sleep "${PAUSE:-30}"
done
