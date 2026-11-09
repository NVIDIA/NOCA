#!/bin/bash
# Launch Chromium with a persistent profile for browser automation.
# Browser binaries are host-provisioned; they are never loaded from the service
# package. On Linux, run nemocua-host-setup.sh before this launcher.

set -euo pipefail

BROWSER_ROOT="${NEMOCUA_BROWSER_ROOT:-$HOME/.nemocua-browsers}"

is_snap_chromium() {
    local candidate=$1
    local resolved

    if [[ "$candidate" == /snap/bin/* || "$candidate" == /var/lib/snapd/snap/bin/* ]]; then
        return 0
    fi

    resolved="$(readlink -f "$candidate" 2>/dev/null || echo "$candidate")"
    if [[ "$resolved" == /snap/* || "$resolved" == /var/lib/snapd/* || "$resolved" == /snap/bin/* ]]; then
        return 0
    fi

    # Ubuntu's /usr/bin/chromium-browser is often a shell wrapper around snap.
    if [ -f "$candidate" ] && grep -aqE '(^|/)(snap|snapd)( |/|$)|/snap/' "$candidate" 2>/dev/null; then
        return 0
    fi

    return 1
}

find_system_chromium() {
    case "$(uname -s)" in
        Darwin)
            for candidate in \
                "/Applications/Chromium.app/Contents/MacOS/Chromium" \
                "$HOME/Applications/Chromium.app/Contents/MacOS/Chromium" \
                "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome" \
                "$HOME/Applications/Google Chrome.app/Contents/MacOS/Google Chrome"; do
                if [ -f "$candidate" ]; then
                    echo "$candidate"
                    return 0
                fi
            done
            ;;
        *)
            for candidate in /usr/bin/google-chrome-stable /usr/bin/google-chrome /usr/bin/chromium-browser /usr/bin/chromium /snap/bin/chromium; do
                if [ -f "$candidate" ]; then
                    echo "$candidate"
                    return 0
                fi
            done
            ;;
    esac
}

install_macos_chromium_package() {
    if ! command -v brew >/dev/null 2>&1; then
        echo "Warning: Homebrew not found; cannot install Chromium on macOS"
        return 1
    fi

    echo "Chromium not found. Attempting Homebrew install..."
    brew install --cask chromium || brew install chromium
}

select_system_chromium() {
    CHROMIUM_EXEC="$(find_system_chromium)"
    if [ -n "$CHROMIUM_EXEC" ]; then
        echo "Using system Chromium: $CHROMIUM_EXEC"
        return 0
    fi

    return 1
}

CHROMIUM_EXEC=""

if [ -n "${BROWSER_EXECUTABLE_PATH:-}" ] && [ -f "$BROWSER_EXECUTABLE_PATH" ]; then
    CHROMIUM_EXEC="$BROWSER_EXECUTABLE_PATH"
    echo "Using BROWSER_EXECUTABLE_PATH: $CHROMIUM_EXEC"
fi

if [ -z "$CHROMIUM_EXEC" ]; then
    select_system_chromium || true
fi

if [ -z "$CHROMIUM_EXEC" ] && [ "$(uname -s)" = "Darwin" ]; then
    install_macos_chromium_package || true
    select_system_chromium || true
fi

if [ -z "$CHROMIUM_EXEC" ] || [ ! -f "$CHROMIUM_EXEC" ]; then
    echo "Error: Could not find Chrome/Chromium"
    echo "Expected a provisioned browser via BROWSER_EXECUTABLE_PATH or system Chromium."
    if [ "$(uname -s)" = "Linux" ]; then
        echo "Run: sudo -E ./nemocua-host-setup.sh"
    else
        echo "Install Chromium or set BROWSER_EXECUTABLE_PATH."
    fi
    exit 1
fi

# Prefer the login session bus. Snap Chromium rejects temporary dbus-launch
# buses because they do not belong to the user's systemd session cgroup.
SYSTEMD_USER_BUS=""
if [ "$(uname -s)" = "Linux" ]; then
    USER_RUNTIME_DIR="${XDG_RUNTIME_DIR:-/run/user/$(id -u)}"
    if [ -S "$USER_RUNTIME_DIR/bus" ]; then
        SYSTEMD_USER_BUS="unix:path=$USER_RUNTIME_DIR/bus"
    fi
fi

if [ -n "$SYSTEMD_USER_BUS" ]; then
    export DBUS_SESSION_BUS_ADDRESS="$SYSTEMD_USER_BUS"
elif [ -z "${DBUS_SESSION_BUS_ADDRESS:-}" ]; then
    if command -v dbus-launch >/dev/null 2>&1; then
        eval "$(dbus-launch --sh-syntax)"
        echo "Started D-Bus session: $DBUS_SESSION_BUS_ADDRESS"
    else
        echo "Warning: dbus-launch not found, Chromium may have issues with keychain"
    fi
fi

PROFILE_DIR="${BROWSER_USER_DATA_DIR:-$BROWSER_ROOT/profile/default}"
if is_snap_chromium "$CHROMIUM_EXEC" && [ "${NEMOCUA_FORCE_BROWSER_USER_DATA_DIR:-}" != "1" ]; then
    PROFILE_DIR="$HOME/snap/chromium/common/nemocua-profile/default"
fi

# Create profile directory if it doesn't exist
mkdir -p "$PROFILE_DIR"

echo "==================================================="
echo "Launching Chromium with Persistent Profile"
echo "==================================================="
echo "Chromium: $CHROMIUM_EXEC"
echo "Profile:  $PROFILE_DIR"
echo ""
echo "Any passwords, cookies, or settings saved in this"
echo "browser will persist across automation sessions."
echo "==================================================="
echo ""

# Launch Chromium with persistent profile and necessary flags
exec "$CHROMIUM_EXEC" \
    --user-data-dir="$PROFILE_DIR" \
    --no-first-run \
    --force-renderer-accessibility=complete \
    --no-sandbox \
    --disable-gpu \
    --disable-dev-shm-usage \
    --disable-features=NetworkServiceSandbox \
    --disable-crash-reporter \
    --password-store=basic \
    --remote-allow-origins=* \
    --enable-clipboard-read \
    --enable-clipboard-write \
    "$@"
