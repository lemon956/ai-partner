#!/bin/sh
set -eu
root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
# 使用临时用户目录和独立的会话总线，避免测试修改真实桌面日历。
fixture_dir=$(mktemp -d /tmp/partner-gnome.XXXXXX)
trap 'rm -rf -- "$fixture_dir"' EXIT
mkdir -p "$fixture_dir/config" "$fixture_dir/data" "$fixture_dir/cache" "$fixture_dir/runtime"
chmod 700 "$fixture_dir/runtime"
export PARTNER_GNOME_TEST_ROOT="$fixture_dir"
export XDG_CONFIG_HOME="$fixture_dir/config" XDG_DATA_HOME="$fixture_dir/data" XDG_CACHE_HOME="$fixture_dir/cache" XDG_RUNTIME_DIR="$fixture_dir/runtime" GSETTINGS_BACKEND=memory
timeout 90s dbus-run-session -- /usr/bin/python3 "$root/connectors/gnome/test_isolated.py"
