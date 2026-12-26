#!/bin/sh
set -eu
root=$(CDPATH= cd -- "$(dirname -- "$0")/../.." && pwd)
# 将系统权限说明和可执行文件放入应用包，便于系统按应用身份管理日历访问。
out="$root/connectors/macos/build/PartnerCalendar.app/Contents"
mkdir -p "$out/MacOS"
cp "$root/connectors/macos/Info.plist" "$out/Info.plist"
xcrun swiftc -O -framework EventKit -framework Foundation \
 "$root/connectors/macos/PartnerCalendarNative.swift" \
 "$root/connectors/macos/main.swift" -o "$out/MacOS/partner-calendar-helper"
codesign --force --sign - "$out/.."
printf '%s\n' "Built: $out/MacOS/partner-calendar-helper"
