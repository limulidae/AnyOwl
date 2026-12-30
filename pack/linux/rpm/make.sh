#!/bin/sh
# Makes the packages for Fedora, Red Hat, openSUSE and their relatives out of what build.sh made: dist/anyowl-linux-x86_64.rpm and
# -aarch64.rpm. It needs rpmbuild, rpmsign and createrepo_c (Ubuntu: rpm, createrepo-c).
#   sh pack/linux/rpm/make.sh 0.1.0
# With the secret SIGNING_KEY the packages are signed, and it makes the lists that these systems read, in lists/repodata. They need a folder,
# which a release on GitHub does not have, so a release puts them into pack/linux/rpm/repodata (pack/texts.sh). A package that a person
# installs once brings that address and the key. So AnyOwl gets its updates together with the system.
# The address is another one only in the test.
set -eu
version=$1 from=${2:-https://github.com/limulidae/AnyOwl}
lists=$from/raw/main/pack/linux/rpm
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
go build -o "$tmp/sign" ./pack/sign
if [ -n "${SIGNING_KEY:-}" ]; then "$tmp/sign" apt-key > "$tmp/key"; else echo "SIGNING_KEY is missing: the packages bring no updates."; fi
key=/etc/pki/rpm-gpg/RPM-GPG-KEY-anyowl
# How rpmsign is told to use another program than gpg: from RPM 6 on in one way, before it in another.
case "$(rpm --eval '%{__gpg_sign_cmd}')" in
  *'%{2}'*) signer="__gpg_sign_cmd() $tmp/sign file %{2} %{1}" ;;
  *) signer="__gpg_sign_cmd $tmp/sign sign file %{__signature_filename} %{?__plaintext_filename}" ;;
esac

for arch in amd64 arm64; do
  [ -f "dist/anyowl-linux-$arch.tar.gz" ] || continue
  case $arch in amd64) cpu=x86_64 ;; arm64) cpu=aarch64 ;; esac
  at="$tmp/$arch"
  sh pack/linux/tree.sh "$version" "$arch" "$at"
  mkdir -p "$at/usr/share/licenses/anyowl" && cp LICENSE "$at/usr/share/licenses/anyowl/"
  if [ -f "$tmp/key" ]; then
    mkdir -p "$at/etc/pki/rpm-gpg" "$at/etc/yum.repos.d" "$at/etc/zypp/repos.d"
    cp "$tmp/key" "$at$key"
    # Fedora and Red Hat read the first one, openSUSE the second one. None is named as a file that people change: it would stay when AnyOwl is
    # removed, without its key. If GitHub cannot be reached, the other updates go on.
    printf '[anyowl]\nname=AnyOwl\nbaseurl=%s\nenabled=1\ngpgcheck=1\ngpgkey=file://%s\nskip_if_unavailable=1\n' "$lists" "$key" > "$at/etc/yum.repos.d/anyowl.repo"
    printf '[anyowl]\nname=AnyOwl\nbaseurl=%s\ntype=rpm-md\nenabled=1\nautorefresh=1\ngpgcheck=1\ngpgkey=file://%s\n' "$lists" "$key" > "$at/etc/zypp/repos.d/anyowl.repo"
  fi
  find "$at" -type f ! -path "$at/usr/bin/*" -exec chmod 644 {} +
  find "$at" -type d -exec chmod 755 {} +
  cat > "$tmp/spec" <<END
Name: anyowl
Version: $(echo "$version" | tr - '~')
Release: 1
Summary: Lets any app use the AI you already have
License: Apache-2.0
URL: https://github.com/limulidae/AnyOwl
AutoReqProv: no
Recommends: ca-certificates, xdg-utils
%description
AnyOwl connects your apps to your own AI: a Claude or ChatGPT plan, an API key, or a model on this computer. You decide what each app may do.
%files
%license /usr/share/licenses/anyowl/LICENSE
%dir /usr/share/licenses/anyowl
/usr/bin/anyowl
/usr/share/applications/anyowl.desktop
/usr/share/icons/hicolor/256x256/apps/anyowl.png
/usr/share/metainfo/io.github.limulidae.AnyOwl.metainfo.xml
END
  # The folders of the other family are gone again when the package is.
  if [ -f "$tmp/key" ]; then printf '%s\n' "$key" "%dir /etc/yum.repos.d" /etc/yum.repos.d/anyowl.repo "%dir /etc/zypp" "%dir /etc/zypp/repos.d" /etc/zypp/repos.d/anyowl.repo >> "$tmp/spec"; fi
  rpmbuild -bb --quiet --target "$cpu-linux" --buildroot "$at" --noclean --define "_topdir $tmp/top" --define "_rpmdir $tmp" --define '_build_name_fmt made.rpm' \
    --define '_binary_payload w6.xzdio' --define '__os_install_post %{nil}' --define 'debug_package %{nil}' --define '_build_id_links none' --define '_rpmformat 4' \
    --define '_source_filedigest_algorithm 8' --define '_binary_filedigest_algorithm 8' "$tmp/spec"
  mv "$tmp/made.rpm" "dist/anyowl-linux-$cpu.rpm"
  if [ -f "$tmp/key" ]; then
    # The program gpg would keep the key in a folder of its own.
    rpmsign --define '_gpg_name AnyOwl' --define '_openpgp_sign gpg' --define "$signer" --addsign "dist/anyowl-linux-$cpu.rpm" >/dev/null
  fi
done

if [ -f "$tmp/key" ]; then
  rm -rf lists && mkdir -p "$tmp/all" lists && cp dist/*.rpm "$tmp/all/"
  # From the folder of the lists to the release. openSUSE knows no other way to say that a package lies elsewhere.
  createrepo_c --quiet --no-database --compatibility --location-prefix "../../../../../releases/download/v$version/" --outputdir lists "$tmp/all"
  "$tmp/sign" file lists/repodata/repomd.xml.asc lists/repodata/repomd.xml
  cp "$tmp/key" lists/repodata/repomd.xml.key
fi
cd dist && rm -f SHA256SUMS && sums=$(sha256sum *) && echo "$sums" > SHA256SUMS
ls -l
