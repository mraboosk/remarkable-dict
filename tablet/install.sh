#!/bin/sh
# Run on the tablet from the unpacked release folder (see README). Touches only /home/root.
set -eu
cd "$(dirname "$0")"
V=$(grep -o 'REMARKABLE_RELEASE_VERSION=.*' /usr/share/remarkable/update.conf | cut -d= -f2)
[ -d "patches/$V" ] || { echo "No patches for OS $V yet (have: $(ls patches))."; exit 1; }
[ -f /home/root/xovi/xovi.so ] || { echo "Install xovi first: https://github.com/asivery/rm-xovi-extensions"; exit 1; }
mkdir -p /home/root/rmdict /home/root/xovi/scripts/post-start /home/root/xovi/scripts/post-stock /home/root/.local/share/fonts
cp rmdict /home/root/rmdict/rmdict && chmod 755 /home/root/rmdict/rmdict
cp post-start.sh /home/root/xovi/scripts/post-start/rmdict.sh
cp post-stock.sh /home/root/xovi/scripts/post-stock/rmdict.sh
chmod 755 /home/root/xovi/scripts/post-start/rmdict.sh /home/root/xovi/scripts/post-stock/rmdict.sh
cp patches/"$V"/*.qmd /home/root/xovi/exthome/qt-resource-rebuilder/
cp fonts/* /home/root/.local/share/fonts/ && fc-cache -f >/dev/null 2>&1 || true
echo "Installed. Run xovi/rebuild_hashtable once after OS updates, then xovi/start."
