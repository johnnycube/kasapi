#!/usr/bin/env bash
# Draws the icons and the cards for link previews of the hub and the four tools: icons/<tool>/ and
# assets/og/card-<tool>.png. The results are committed; run it again after a change of the mark or the palette.
# Needs ImageMagick 7.
#
# The mark: a zone of four records, the tool's own one in bold and closed with the dot of a full name. The hub is the
# dot alone, the root of the DNS.
set -euo pipefail
cd "$(dirname "$0")"

ground="#17432c" dim="#9ccdae" strong="#f5b5d6"
paper="#fdfefd" band="#e4f1e6" ink="#17241c" quiet="#46594c" accent="#8a1b5e"
tools=(kasapi terraform cert-manager external-dns)
widths=(10 7 9 6)

# mark <tool> <dim color> <strong color>: the shapes, on a field of 16 x 16
mark() {
  if [[ "$1" == hub ]]; then
    printf '<circle cx="8" cy="8" r="3.75" fill="%s"/>' "$3"
    return
  fi
  local y=2 i
  for i in 0 1 2 3; do
    if [[ "${tools[$i]}" == "$1" ]]; then
      printf '<rect x="3" y="%s" width="7" height="3" fill="%s"/><circle cx="12.25" cy="%s.5" r="1.5" fill="%s"/>' "$y" "$3" "$((y + 1))" "$3"
      y=$((y + 5))
    else
      printf '<rect x="3" y="%s" width="%s" height="1" fill="%s"/>' "$y" "${widths[$i]}" "$2"
      y=$((y + 3))
    fi
  done
}

work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT
for tool in hub "${tools[@]}"; do
  out="icons/$tool"
  mkdir -p "$out"
  printf '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16"><rect width="16" height="16" rx="2.5" fill="%s"/>%s</svg>\n' \
    "$ground" "$(mark "$tool" "$dim" "$strong")" >"$out/favicon.svg"
  # A square ground for the systems that cut their own corners.
  sed 's/ rx="2.5"//' "$out/favicon.svg" >"$work/square.svg"
  # From a drawing of 768 pixels, averaged without a filter's halo, so the thin rows stay crisp at 16 pixels.
  raster() { magick -background none -density 3456 "$1" -filter box -resize "$2x$2" -strip "$3"; }
  raster "$work/square.svg" 180 "$out/apple-touch-icon.png"
  raster "$work/square.svg" 192 "$out/android-chrome-192x192.png"
  raster "$work/square.svg" 512 "$out/android-chrome-512x512.png"
  for size in 16 32 48; do raster "$out/favicon.svg" "$size" "$work/$size.png"; done
  magick "$work/16.png" "$work/32.png" "$work/48.png" "$out/favicon.ico"

  # The card: listing paper, the mark and the name on the first band, the address on the last one. The site writes the
  # title of each page into the space between (params.seo.card in hugo.yaml).
  name="$tool" address="allinkl.johanneskueber.com/$tool"
  case "$tool" in
    hub) name="all-inkl tools" address="allinkl.johanneskueber.com" ;;
    terraform) name="Terraform provider for all-inkl.com" ;;
    cert-manager) name="cert-manager webhook for all-inkl.com" ;;
    external-dns) name="external-dns webhook for all-inkl.com" ;;
    kasapi) name="kasapi and kascli for all-inkl.com" ;;
  esac
  printf '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16">%s</svg>' "$(mark "$tool" "$quiet" "$accent")" >"$work/mark.svg"
  magick -background none -density 576 "$work/mark.svg" -resize 58x58 "$work/mark.png"
  bands=()
  for y in 0 180 360 540; do bands+=(-draw "rectangle 0,$y 1200,$((y + 89))"); done
  magick -size 1200x630 "xc:$paper" -fill "$band" "${bands[@]}" \
    "$work/mark.png" -geometry +80+16 -composite \
    -font assets/og/title.ttf -fill "$ink" -pointsize 38 -annotate +160+59 "$name" \
    -fill "$quiet" -pointsize 30 -annotate +80+596 "$address" \
    -strip -colors 64 "PNG8:assets/og/card-$tool.png"
done
