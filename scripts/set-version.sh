#!/bin/sh
# Sets the app's version to $1 everywhere it's written: build/config.yml, which the builds read it from, and the
# platforms' own files (the Mac and iOS Info.plists, the Windows manifest, installer, and version info, and the Linux
# package). It changes only the version, never anything else in those files: `wails3 task common:update:build-assets`
# rewrites them whole, which would undo hand edits.
set -eu

new=${1:?usage: scripts/set-version.sh <major.minor.patch>}
case "$new" in
  *[!0-9.]* | .* | *. | *..*) echo "set-version: $new isn't a version like 1.2.3" >&2; exit 1 ;;
esac
[ "$(echo "$new" | tr -cd . | wc -c | tr -d ' ')" = 2 ] || { echo "set-version: $new isn't a version like 1.2.3" >&2; exit 1; }

old=$(sed -n 's/^  version: "\([^"]*\)".*/\1/p' build/config.yml | head -n 1)
[ -n "$old" ] || { echo "set-version: no info.version in build/config.yml" >&2; exit 1; }
if [ "$old" = "$new" ]; then
  echo "Already $new"
  exit 0
fi
o=$(printf '%s' "$old" | sed 's/\./\\./g')

edit() {
  file=$1
  shift
  sed "$@" "$file" >"$file.new" && mv "$file.new" "$file"
}

edit build/config.yml -e "s/^  version: \"$o\"/  version: \"$new\"/"
for f in build/darwin/Info.plist build/darwin/Info.dev.plist build/ios/Info.plist build/ios/Info.dev.plist; do
  edit "$f" -e "s|<string>$o</string>|<string>$new</string>|" -e "s|<string>$o-dev</string>|<string>$new-dev</string>|"
done
edit build/windows/wails.exe.manifest -e "s/version=\"$o\"/version=\"$new\"/"
edit build/windows/info.json -e "s/\"$o\"/\"$new\"/g"
edit build/windows/nsis/wails_tools.nsh -e "s/INFO_PRODUCTVERSION \"$o\"/INFO_PRODUCTVERSION \"$new\"/"
edit build/windows/msix/template.xml -e "s/Version=\"$o\.0\"/Version=\"$new.0\"/"
edit build/windows/msix/app_manifest.xml -e "s/Version=\"$o\.0\"/Version=\"$new.0\"/"
edit build/linux/nfpm/nfpm.yaml -e "s/^version: \"$o\"/version: \"$new\"/"

# Every file now says the new version, and none the old.
left=$(grep -l -e "<string>$o</string>" -e "\"$o\"" -e "version=\"$o\"" -e "Version=\"$o\.0\"" -e "^version: \"$o\"" \
  build/config.yml build/darwin/Info.plist build/darwin/Info.dev.plist build/ios/Info.plist build/ios/Info.dev.plist \
  build/windows/wails.exe.manifest build/windows/info.json build/windows/nsis/wails_tools.nsh \
  build/windows/msix/template.xml build/windows/msix/app_manifest.xml build/linux/nfpm/nfpm.yaml 2>/dev/null || true)
if [ -n "$left" ]; then
  echo "set-version: still $old in: $left" >&2
  exit 1
fi
echo "$old -> $new"
