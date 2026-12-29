#!/bin/sh
# What a run of the workflow "release" is, from what was chosen there. A release shows its number and what is new in it before the owner
# has approved anything.
set -eu
out=${GITHUB_OUTPUT:-/dev/stdout} said=${GITHUB_STEP_SUMMARY:-/dev/stdout}
no() { echo "::error::$*"; echo "**Not released.** $*" >> "$said"; exit 1; }
case $CHOSEN in
  "Release the next version (public)") real=yes signed=yes ;;
  "Try it out, signed (publishes nothing)") real= signed=yes ;;
  *) real= signed= ;;
esac
if [ -z "$real" ]; then
  printf 'version=0.0.0-rehearsal\nreal=\nsigned=%s\n' "$signed" >> "$out"
  echo "Only tried out. Nothing is published." >> "$said"
  exit 0
fi
[ "$BY" = "$OWNER" ] || no "Only the owner of AnyOwl releases a version."
[ "$GITHUB_REF" = refs/heads/main ] || no "Start a release from the branch main."
if ! sh pack/ready.sh > /tmp/ready; then cat /tmp/ready; no "$(sed -n 's/^NOT  \(.*\)/\1./p' /tmp/ready | tr '\n' ' ')"; fi
version=$(sed -n 's/^ok   //p' /tmp/ready)
printf 'version=%s\nreal=yes\nsigned=yes\n' "$version" >> "$out"
{
  echo "# AnyOwl $version"
  [ "$PUBLISH" = on ] || printf '\n**It is made and signed, and not published:** the variable PUBLISH is not "on".\n'
  echo; sh pack/notes.sh "$version" | sed '/^\*\*Download\*\*$/,$d'
} >> "$said"
