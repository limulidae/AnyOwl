#!/bin/sh
# Makes the file that a person downloads on a Mac: dist/AnyOwl-Mac.zip, with an application for both kinds of processor that installs
# AnyOwl when it is opened. It needs a Mac, and what build.sh made. sh pack/mac/make.sh 0.1.0
#
# With the secrets of an Apple developer account it is signed and checked by Apple, and so are the programs in dist/anyowl-darwin-*.tar.gz:
#   MAC_CERTIFICATE, MAC_CERTIFICATE_PASSWORD             a "Developer ID Application" certificate with its key: a .p12 file in base64
#   MAC_NOTARY_KEY, MAC_NOTARY_KEY_ID, MAC_NOTARY_ISSUER  a team key of App Store Connect
# Without them it says so, and signs with nobody's name. With REHEARSE=1 it signs with a certificate that it makes up, to try all of
# this except Apple's answer.
set -eu
version=${1:-0.0.0-dev}
tmp=$(mktemp -d) chain= before=
clean() {
  if [ -n "$chain" ]; then
    eval "security list-keychains -d user -s $before"
    security delete-keychain "$chain" || true
  fi
  rm -rf "$tmp"
}
trap clean EXIT

# Who signs.
given=0
for v in "${MAC_CERTIFICATE:-}" "${MAC_CERTIFICATE_PASSWORD:-}" "${MAC_NOTARY_KEY:-}" "${MAC_NOTARY_KEY_ID:-}" "${MAC_NOTARY_ISSUER:-}"; do
  [ -z "$v" ] || given=$((given + 1))
done
case $given in
  0) apple= ;;
  5) apple=yes ;;
  *)
    for n in MAC_CERTIFICATE MAC_CERTIFICATE_PASSWORD MAC_NOTARY_KEY MAC_NOTARY_KEY_ID MAC_NOTARY_ISSUER; do
      eval "[ -n \"\${$n:-}\" ]" || echo "Missing: the secret $n" >&2
    done
    exit 1 ;;
esac
# What was pasted on another system may carry the ends of its lines.
bare() { printf %s "$1" | tr -d '\r\n\t '; }
# Who a certificate belongs to stays out of the log: only its kind is said.
kinds() { sed -n 's/^[^"]*"\([^:"]*\).*/  \1/p' | sort -u; }
by=- stamp=--timestamp=none
if [ -n "$apple" ] || [ -n "${REHEARSE:-}" ]; then
  if [ -n "$apple" ]; then
    bare "$MAC_CERTIFICATE" | base64 -D > "$tmp/cert.p12" || { echo "MAC_CERTIFICATE is not a file in base64" >&2; exit 1; }
    word=$(printf %s "$MAC_CERTIFICATE_PASSWORD" | tr -d '\r\n') stamp=--timestamp
  else
    word=rehearsal
    printf '[req]\ndistinguished_name=n\nx509_extensions=e\nprompt=no\n[n]\nCN=Rehearsal, not Apple\n[e]\nkeyUsage=critical,digitalSignature\nextendedKeyUsage=critical,codeSigning\nbasicConstraints=critical,CA:false\n' > "$tmp/req"
    /usr/bin/openssl req -x509 -newkey rsa:2048 -nodes -days 2 -config "$tmp/req" -keyout "$tmp/key" -out "$tmp/cert" 2>/dev/null
    /usr/bin/openssl pkcs12 -export -inkey "$tmp/key" -in "$tmp/cert" -out "$tmp/cert.p12" -passout "pass:$word"
  fi
  chain="$tmp/sign.keychain-db" lock=$(/usr/bin/openssl rand -hex 16)
  before=$(security list-keychains -d user | tr '\n' ' ')
  security create-keychain -p "$lock" "$chain"
  security set-keychain-settings -t 3600 "$chain"
  security unlock-keychain -p "$lock" "$chain"
  security import "$tmp/cert.p12" -k "$chain" -P "$word" -T /usr/bin/codesign >/dev/null || { echo "The certificate does not open with MAC_CERTIFICATE_PASSWORD" >&2; exit 1; }
  # The link between such a certificate and Apple's root. Not every Mac has it, and not every .p12 brings it.
  if curl -fsS --retry 3 --max-time 60 -o "$tmp/link.cer" https://www.apple.com/certificateauthority/DeveloperIDG2CA.cer; then
    security import "$tmp/link.cer" -k "$chain" >/dev/null 2>&1 || echo "Apple's intermediate certificate was not taken, or it is here already."
  else
    echo "Apple's intermediate certificate could not be fetched."
  fi
  security set-key-partition-list -S apple-tool:,apple: -s -k "$lock" "$chain" >/dev/null
  eval "security list-keychains -d user -s \"\$chain\" $before"
  if [ -n "$apple" ]; then
    by=$(security find-identity -v -p codesigning "$chain" | sed -n 's/.*) \([0-9A-F]\{40\}\) "Developer ID Application: .*/\1/p' | head -1)
    if [ -z "$by" ]; then
      echo "MAC_CERTIFICATE holds no valid \"Developer ID Application\" certificate with its key. It holds:" >&2
      { security find-identity "$chain"; security find-certificate -a "$chain" | grep '"alis"' | sed 's/"alis"<blob>=//'; } | kinds >&2
      echo "With a key, for signing: $(security find-identity -p codesigning "$chain" | grep -c '^ *[0-9]*) ' || true), and valid: $(security find-identity -v -p codesigning "$chain" | grep -c '^ *[0-9]*) ' || true)" >&2
      exit 1
    fi
  else
    by=$(security find-identity -p codesigning "$chain" | sed -n 's/.*) \([0-9A-F]\{40\}\) .*/\1/p' | head -1)
  fi
fi

# The application that opens the page. It comes along with the program, because one that is made on the person's Mac is signed by nobody, and
# the Mac would then show the name of whoever signed the program beside what starts at sign-in, and not "AnyOwl".
owl="$tmp/AnyOwl.app"
go run ./pack/looks app "$owl"
plutil -replace CFBundleShortVersionString -string "${version%%-*}" "$owl/Contents/Info.plist"
codesign --force --options runtime $stamp --sign "$by" "$owl"

# The programs for a terminal.
for arch in amd64 arm64; do
  [ -f "dist/anyowl-darwin-$arch.tar.gz" ] || continue
  mkdir "$tmp/$arch"
  tar -xzf "dist/anyowl-darwin-$arch.tar.gz" -C "$tmp/$arch"
  [ "$by" = - ] || codesign --force --options runtime $stamp --identifier dev.anyowl --sign "$by" "$tmp/$arch/anyowl"
  ditto "$owl" "$tmp/$arch/AnyOwl.app"
  COPYFILE_DISABLE=1 tar -czf "dist/anyowl-darwin-$arch.tar.gz" -C "$tmp/$arch" anyowl LICENSE AnyOwl.app
done

app="$tmp/Install AnyOwl.app"
mkdir -p "$app/Contents/MacOS" "$app/Contents/Helpers" "$app/Contents/Resources"
lipo -create "$tmp"/*64/anyowl -output "$app/Contents/MacOS/anyowl"
# What an application starts with is signed as a part of it, and not whole anywhere else. So what stays on the computer lies beside it.
cp "$app/Contents/MacOS/anyowl" "$app/Contents/Helpers/anyowl"
# The oldest macOS that Go makes programs for rises with Go itself. INSTALL.md, install.sh and Homebrew's file name it too.
for arch in x86_64 arm64; do
  oldest=$(otool -arch $arch -l "$app/Contents/MacOS/anyowl" 2>/dev/null | awk '$1 == "minos" { print $2; exit }')
  [ "${oldest:-13.0}" = 13.0 ] || { echo "This needs macOS $oldest, and everything here says 13" >&2; exit 1; }
done
cp internal/boot/owl.icns "$app/Contents/Resources/owl.icns"
cp LICENSE "$app/Contents/Resources/"
cat > "$app/Contents/Info.plist" <<END
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
<key>CFBundleDisplayName</key><string>Install AnyOwl</string>
<key>CFBundleExecutable</key><string>anyowl</string>
<key>CFBundleIconFile</key><string>owl</string>
<key>CFBundleIdentifier</key><string>dev.anyowl.install</string>
<key>CFBundleName</key><string>Install AnyOwl</string>
<key>CFBundlePackageType</key><string>APPL</string>
<key>CFBundleShortVersionString</key><string>${version%%-*}</string>
<key>CFBundleVersion</key><string>${version%%-*}</string>
<key>LSMinimumSystemVersion</key><string>13.0</string>
<key>LSUIElement</key><true/>
</dict></plist>
END
ditto "$owl" "$app/Contents/Helpers/AnyOwl.app"
codesign --force --options runtime $stamp --identifier dev.anyowl --sign "$by" "$app/Contents/Helpers/anyowl"
codesign --force --options runtime $stamp --sign "$by" "$app"
codesign --verify --strict --deep "$app"

if [ -n "$apple" ]; then
  # Apple looks at everything that is downloaded. The application also takes the answer along, for a Mac that is offline.
  mkdir "$tmp/all"
  cp -R "$app" "$tmp"/a??64 "$tmp/all/"
  ditto -c -k "$tmp/all" "$tmp/all.zip"
  printf '%s\n' "$MAC_NOTARY_KEY" | tr -d '\r' > "$tmp/key.p8"
  /usr/bin/openssl pkey -in "$tmp/key.p8" -noout 2>/dev/null || { echo "MAC_NOTARY_KEY is not the whole text of a .p8 file" >&2; exit 1; }
  set -- --key "$tmp/key.p8" --key-id "$(bare "$MAC_NOTARY_KEY_ID")" --issuer "$(bare "$MAC_NOTARY_ISSUER")"
  xcrun notarytool submit "$tmp/all.zip" "$@" --wait --timeout 45m --output-format json > "$tmp/said" || { cat "$tmp/said" >&2; echo "Apple did not take it" >&2; exit 1; }
  id=$(plutil -extract id raw -o - "$tmp/said") said=$(plutil -extract status raw -o - "$tmp/said")
  xcrun notarytool log "$id" "$@" || true
  [ "$said" = Accepted ] || { echo "Apple says: $said" >&2; exit 1; }
  xcrun stapler staple "$app"
  spctl --assess --type execute --verbose=2 "$app" 2>&1 | grep -v ^origin= | tee "$tmp/gate"
  grep -q "source=Notarized Developer ID" "$tmp/gate" || { echo "A Mac would still warn" >&2; exit 1; }
  echo "Signed, and checked by Apple."
elif [ "$by" != - ]; then
  echo "A rehearsal: signed with a certificate that was made up. Apple has not seen it."
else
  echo "${GITHUB_ACTIONS:+::warning::}The secrets of an Apple account are missing (MAC_CERTIFICATE and four more), so nobody signed this. A Mac will warn before it opens it."
fi

ditto -c -k --keepParent "$app" dist/AnyOwl-Mac.zip
(cd dist && rm -f SHA256SUMS && sums=$(shasum -a 256 *) && echo "$sums" > SHA256SUMS)
ls -l dist
