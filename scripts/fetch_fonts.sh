#!/bin/sh
# Vazirmatn (SIL Open Font License) draws the Persian line; the tablet ships no Arabic-script font.
set -eu
mkdir -p dist/fonts
base=https://raw.githubusercontent.com/rastikerdar/vazirmatn/master
curl -fsSL "$base/fonts/ttf/Vazirmatn-Regular.ttf" -o dist/fonts/Vazirmatn-Regular.ttf
curl -fsSL "$base/fonts/ttf/Vazirmatn-Bold.ttf" -o dist/fonts/Vazirmatn-Bold.ttf
curl -fsSL "$base/OFL.txt" -o dist/fonts/Vazirmatn-OFL.txt
