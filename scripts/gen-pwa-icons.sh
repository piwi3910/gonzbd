#!/bin/sh
# Regenerates the PWA icons in web/public/icons from the logo (gonzbd-logo-square.png):
# the G mark on the dark app background. The PNGs are checked in; run this only
# when the logo changes. Needs ImageMagick (magick).
set -eu
cd "$(dirname "$0")/.."
out=web/public/icons
bg='#090d14'
mark=$(mktemp -t gonzbd-mark.XXXXXX).png
trap 'rm -f "$mark"' EXIT
# Crop the G above the wordmark and drop the stray specks around it.
magick gonzbd-logo-square.png -crop 760x650+245+182 +repage \
	-channel A -morphology Open Disk:3 +channel "$mark"
mk() { # size percent-of-size-the-mark-spans output
	magick -size "$1x$1" "xc:$bg" \( "$mark" -resize "$(($1 * $2 / 100))x$(($1 * $2 / 100))" \) \
		-gravity center -composite -strip "$out/$3"
}
mkdir -p "$out"
mk 192 62 icon-192.png
mk 512 62 icon-512.png
mk 512 46 icon-maskable-512.png # inside the 80% safe zone of a maskable icon
mk 180 56 apple-touch-icon.png
mk 32 80 favicon-32.png
