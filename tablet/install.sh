#!/bin/sh
# Run on the tablet from the unpacked release folder (see README). Touches only /home/root.
set -eu
cd "$(dirname "$0")"
V=$(grep -o 'REMARKABLE_RELEASE_VERSION=.*' /usr/share/remarkable/update.conf | cut -d= -f2)
[ -d "patches/$V" ] || { echo "No patches for OS $V yet (have: $(ls patches))."; exit 1; }
[ -f /home/root/xovi/xovi.so ] || { echo "Install xovi first: https://github.com/asivery/rm-xovi-extensions"; exit 1; }
[ -n "$(ls dicts 2>/dev/null)" ] || { echo "No dictionary packs in this release."; exit 1; }
R=/home/root/rmdict
mkdir -p $R /home/root/xovi/scripts/post-start /home/root/xovi/scripts/post-stock /home/root/.local/share/fonts
cp rmdict $R/rmdict && chmod 755 $R/rmdict
# Replace the installed packs with this release's (packs you added by hand on the tablet are kept).
mkdir -p $R/dicts
for d in dicts/*/; do
  id=$(basename "$d")
  rm -rf "$R/dicts/$id.new" && cp -r "$d" "$R/dicts/$id.new"
  rm -rf "$R/dicts/$id" && mv "$R/dicts/$id.new" "$R/dicts/$id"
done
cp post-start.sh /home/root/xovi/scripts/post-start/rmdict.sh
cp post-stock.sh /home/root/xovi/scripts/post-stock/rmdict.sh
chmod 755 /home/root/xovi/scripts/post-start/rmdict.sh /home/root/xovi/scripts/post-stock/rmdict.sh
cp patches/"$V"/*.qmd /home/root/xovi/exthome/qt-resource-rebuilder/
if [ -n "$(ls fonts 2>/dev/null)" ]; then cp fonts/* /home/root/.local/share/fonts/ && fc-cache -f >/dev/null 2>&1 || true; fi
echo "Installed packs: $(ls $R/dicts | tr '\n' ' ')"
echo "Run xovi/rebuild_hashtable once after OS updates, then xovi/start."
