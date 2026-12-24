#!/usr/bin/env bash
# Build the desktop and mobile apps sequentially. Wails shares bin/ and frontend/.
set -uo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")" || exit 1
export PATH="$HOME/go/bin:/usr/local/go/bin:/opt/homebrew/bin:$PATH"

usage() {
    cat <<'HELP'
Usage: ./build-all.sh [--dry-run] [macos windows linux ios android ...]

With no targets, build all five platforms on macOS. iOS includes iPadOS.
Each target can also be run separately. Logs go to dist/logs/.

  MACOS_ARCH            universal (default), arm64, amd64
  WINDOWS_ARCH          amd64 (default), arm64, 386
  WINDOWS_INSTALL_SCOPE machine (default), user
  LINUX_ARCH            amd64 (default), arm64
  IOS_MODE              simulator (default), device, ipa
  ANDROID_FORMAT        apk (default), aab
  ANDROID_ARCH          universal (default), arm64, amd64

Windows NSIS installers require makensis (amd64 and arm64; skipped for 386).
Linux cross-builds require Docker with BuildKit. Apple builds require Xcode 26 or newer.
For signing options see build-iOS.sh --help and build-Android.sh --help.
HELP
}

dry_run=false
targets=()
for arg in "$@"; do
    case "$arg" in
        -h|--help) usage; exit 0 ;;
        --dry-run) dry_run=true ;;
        macos|windows|linux|ios|android) targets+=("$arg") ;;
        *) echo "Unknown argument: $arg" >&2; usage >&2; exit 2 ;;
    esac
done
if [ "${#targets[@]}" -eq 0 ]; then
    targets=(macos windows linux ios android)
fi

app="DKST Markdown Browser"
version=$(sed -nE 's/^[[:space:]]*var[[:space:]]+AppVersion[[:space:]]*=[[:space:]]*"([^"]+)".*/\1/p' internal/app/config.go)
[[ "$version" =~ ^[0-9]+\.[0-9]+\.[0-9]+[A-Za-z0-9.+-]*$ ]] || { echo "Invalid AppVersion" >&2; exit 1; }
MACOS_ARCH=${MACOS_ARCH:-universal}
WINDOWS_ARCH=${WINDOWS_ARCH:-amd64}
WINDOWS_INSTALL_SCOPE=${WINDOWS_INSTALL_SCOPE:-machine}
LINUX_ARCH=${LINUX_ARCH:-amd64}
IOS_MODE=${IOS_MODE:-simulator}
ANDROID_FORMAT=${ANDROID_FORMAT:-apk}
ANDROID_ARCH=${ANDROID_ARCH:-universal}

validate() {
    local key=$1 value=$2
    shift 2
    local choice
    for choice in "$@"; do
        [ "$value" != "$choice" ] || return 0
    done
    echo "Invalid $key: $value (expected one of: $*)" >&2
    exit 2
}
validate MACOS_ARCH "$MACOS_ARCH" universal arm64 amd64
validate WINDOWS_ARCH "$WINDOWS_ARCH" amd64 arm64 386
validate WINDOWS_INSTALL_SCOPE "$WINDOWS_INSTALL_SCOPE" machine user
validate LINUX_ARCH "$LINUX_ARCH" amd64 arm64
validate IOS_MODE "$IOS_MODE" simulator device ipa
validate ANDROID_FORMAT "$ANDROID_FORMAT" apk aab
validate ANDROID_ARCH "$ANDROID_ARCH" universal arm64 amd64

build_windows() {
    if [ -n "$extra_output" ]; then
        command -v makensis >/dev/null || {
            echo "Windows NSIS installer requires makensis. Install NSIS (e.g. brew install nsis) and retry." >&2
            return 1
        }
        rm -f "bin/$app-$WINDOWS_ARCH-installer.exe"
        wails3 task windows:create:nsis:installer \
            "ARCH=$WINDOWS_ARCH" \
            CGO_ENABLED=0 \
            "INSTALL_SCOPE=$WINDOWS_INSTALL_SCOPE" \
            "VERSION=$version"
    else
        wails3 task windows:build "ARCH=$WINDOWS_ARCH" CGO_ENABLED=0 "VERSION=$version"
        echo "Skipping NSIS installer: Wails NSIS supports amd64 and arm64 only."
    fi
    grep -Fq 'Remember window size and position' frontend/dist/index.html || {
        echo "Windows frontend bundle is missing the window state setting." >&2
        return 1
    }
    cp "bin/$app.exe" "$output"
    if [ -n "$extra_output" ]; then
        cp "bin/$app-$WINDOWS_ARCH-installer.exe" "$extra_output"
    fi
}

build_linux() {
    if [ "$(uname -s)" = Linux ]; then
        bash ./build-Linux.sh "$LINUX_ARCH"
        return
    fi
    command -v docker >/dev/null && docker info >/dev/null || {
        echo "Linux requires Docker. Start Docker and retry ./build-all.sh linux" >&2
        return 1
    }
    wails3 task common:build:frontend
    # Use target-native GCC in the container, including amd64 on Apple Silicon.
    # Only send the Go sources and embedded assets to the Docker daemon.
    COPYFILE_DISABLE=1 tar -cf - build/docker/Dockerfile.linux go.mod go.sum main.go internal \
        frontend/dist build/appicon.png build/appicon_winlin.png build/markdown-doc.png |
        docker build --platform "linux/$LINUX_ARCH" -f build/docker/Dockerfile.linux \
            --output "type=local,dest=$logs/linux-output" -
    mv "$logs/linux-output/browser" "$output"
    cp build/appicon_winlin.png "dist/linux/$app.png"
}

echo "$app $version"
if ! "$dry_run"; then
    mkdir -p dist/logs || exit 1
    logs=$(mktemp -d "dist/logs/$(date +%Y%m%d-%H%M%S)-XXXXXX") || exit 1
    echo "Logs: $logs"
fi
trap 'exit 130' INT
trap 'exit 143' TERM
failed=0
summary=()
for target in "${targets[@]}"; do
    extra_output=""
    case "$target" in
        macos)
            command_line=(bash ./build-macOS.sh "$MACOS_ARCH")
            output="dist/macos/$app.app" ;;
        windows)
            command_line=(build_windows)
            output="dist/windows/$app-$version-windows-$WINDOWS_ARCH.exe"
            if [ "$WINDOWS_ARCH" = amd64 ] || [ "$WINDOWS_ARCH" = arm64 ]; then
                extra_output="dist/windows/$app-$version-windows-$WINDOWS_ARCH-installer.exe"
            fi ;;
        linux)
            command_line=(build_linux)
            output="dist/linux/$app-$version-linux-$LINUX_ARCH" ;;
        ios)
            command_line=(bash ./build-iOS.sh "$IOS_MODE")
            output="dist/ios/$app-$version-ios-$IOS_MODE.app"
            if [ "$IOS_MODE" = ipa ]; then output="dist/ios/$app-$version-ios.ipa"; fi ;;
        android)
            command_line=(bash ./build-Android.sh "$ANDROID_FORMAT" "$ANDROID_ARCH")
            output="dist/android/$app-$version-android-$ANDROID_ARCH.$ANDROID_FORMAT" ;;
    esac
    if [ -n "$extra_output" ]; then
        printf '\n[%s] %s -> %s, %s\n' "$target" "${command_line[*]}" "$output" "$extra_output"
    else
        printf '\n[%s] %s -> %s\n' "$target" "${command_line[*]}" "$output"
    fi
    if "$dry_run"; then continue; fi

    # Keep errexit inside the pipeline so a failed target cannot package a stale binary.
    (
        set -e
        mkdir -p "dist/$target"
        "${command_line[@]}"
        case "$output" in
            *.app) test -s "$output/Contents/Info.plist" || test -s "$output/Info.plist" ;;
            *) test -s "$output" ;;
        esac || { echo "Missing build artifact: $output" >&2; exit 1; }
        if [ -n "$extra_output" ]; then
            test -s "$extra_output" || { echo "Missing build artifact: $extra_output" >&2; exit 1; }
        fi
    ) 2>&1 | tee "$logs/$target.log"
    result=$?
    if [ "$result" -eq 0 ]; then
        if [ -n "$extra_output" ]; then
            summary+=("OK     $target   $output, $extra_output")
        else
            summary+=("OK     $target   $output")
        fi
    else
        failed=1
        summary+=("FAILED $target   $logs/$target.log")
    fi
done

if ! "$dry_run"; then
    printf '\nBuild summary\n'
    printf '%s\n' "${summary[@]}"
fi
exit "$failed"
