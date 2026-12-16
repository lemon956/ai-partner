#!/bin/sh
set -eu
root=$(CDPATH= cd -- "$(dirname -- "$0")/../.." && pwd)
out="$root/connectors/macos/build/PartnerCalendar.app/Contents"
mkdir -p "$out/MacOS"
cp "$root/connectors/macos/Info.plist" "$out/Info.plist"
xcrun swiftc -O -framework EventKit -framework Foundation \
 "$root/connectors/macos/PartnerCalendarNative.swift" \
 "$root/connectors/macos/main.swift" -o "$out/MacOS/partner-calendar-helper"
codesign --force --sign - "$out/.."
printf '%s\n' "Built: $out/MacOS/partner-calendar-helper"
