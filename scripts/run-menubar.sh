#!/bin/sh
set -eu

project_dir=$(cd "$(dirname "$0")/.." && pwd -P)
app=/Applications/BiliTrans.app
app_binary="$app/Contents/MacOS/BiliTransMenu"
bundle_id=com.local.bili-trans.menubar
lsregister=/System/Library/Frameworks/CoreServices.framework/Frameworks/LaunchServices.framework/Support/lsregister

if [ -e "$app" ] || [ -L "$app" ]; then
    existing_id=$(/usr/bin/plutil -extract CFBundleIdentifier raw -o - "$app/Contents/Info.plist" 2>/dev/null || true)
    if [ "$existing_id" != "$bundle_id" ]; then
        printf 'Cannot replace %s: unexpected bundle identifier.\n' "$app" >&2
        exit 1
    fi
fi

/usr/bin/make -C "$project_dir" install-menu-app APP_DIR=/Applications
"$lsregister" -f "$app"

menu_pids() {
    /bin/ps -xww -o pid=,comm= | while read -r pid executable; do
        case "$executable" in
            "$app_binary"|"$HOME/Applications/BiliTrans.app/Contents/MacOS/BiliTransMenu"|\
            "$project_dir/dist/BiliTrans.app/Contents/MacOS/BiliTransMenu"|\
            "$project_dir/macos/MenuBar/.build/"*/BiliTransMenu)
                printf '%s\n' "$pid"
                ;;
        esac
    done
}

menu_pids | while read -r pid; do
    kill "$pid" 2>/dev/null || ! kill -0 "$pid" 2>/dev/null
done
for tick in 1 2 3 4 5 6 7 8 9 10; do
    [ -z "$(menu_pids)" ] && break
    /bin/sleep 0.2
done
if [ -n "$(menu_pids)" ]; then
    printf 'BiliTransMenu did not exit. Quit it and run this script again.\n' >&2
    exit 1
fi

/usr/bin/open -a "$app"
