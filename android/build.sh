#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
ANDROID_DIR="$ROOT_DIR/android"
BUILD_DIR="$ANDROID_DIR/build"
DIST_DIR="$ROOT_DIR/dist"

# Auto-detect Android SDK (local cache OR standard ANDROID_HOME / GitHub Actions)
SDK_DIR="${ANDROID_SDK_CACHE:-$HOME/.cache/android-sdk}"
ANDROID_JAR=""
BT=""

if [[ -f "$SDK_DIR/android.jar" && -x "$SDK_DIR/build-tools/aapt2" ]]; then
  ANDROID_JAR="$SDK_DIR/android.jar"
  BT="$SDK_DIR/build-tools"
elif [[ -n "${ANDROID_HOME:-}" ]]; then
  ANDROID_JAR="$(ls -1 "$ANDROID_HOME"/platforms/android-*/android.jar 2>/dev/null | sort -V | tail -n 1 || true)"
  BT="$(ls -1d "$ANDROID_HOME"/build-tools/* 2>/dev/null | sort -V | tail -n 1 || true)"
fi

if [[ -z "$ANDROID_JAR" || ! -f "$ANDROID_JAR" || -z "$BT" || ! -x "$BT/aapt2" ]]; then
  echo "Android SDK build-tools introuvables (vérifiez ANDROID_HOME ou ~/.cache/android-sdk)" >&2
  exit 1
fi

AAPT2="$BT/aapt2"
D8="$BT/d8"
ZIPALIGN="$BT/zipalign"
APKSIGNER="$BT/apksigner"
KEYSTORE="${EMASYNC_KEYSTORE:-$HOME/.android/emasync-debug.jks}"

echo "==> [1/6] Build Svelte frontend"
(cd "$ROOT_DIR/frontend" && npm run build >/dev/null)

echo "==> [2/6] Cross-compile Go backend (linux/arm64)"
rm -rf "$BUILD_DIR"
mkdir -p "$BUILD_DIR/res" "$BUILD_DIR/classes" "$BUILD_DIR/dex" "$BUILD_DIR/stage/lib/arm64-v8a" "$DIST_DIR"

(cd "$ROOT_DIR" && CGO_ENABLED=0 GOOS=linux GOARCH=arm64 \
  go build -trimpath -ldflags="-s -w" -o "$BUILD_DIR/stage/lib/arm64-v8a/libemasync_server.so" ./cmd/emasync)

echo "==> [3/6] Compile Android resources (aapt2)"
"$AAPT2" compile --dir "$ANDROID_DIR/res" -o "$BUILD_DIR/res.zip"
"$AAPT2" link \
  -I "$ANDROID_JAR" \
  --manifest "$ANDROID_DIR/AndroidManifest.xml" \
  --java "$BUILD_DIR/gen" \
  --auto-add-overlay \
  -o "$BUILD_DIR/unaligned.apk" \
  "$BUILD_DIR/res.zip"

echo "==> [4/6] Compile Java & DEX (javac + d8)"
find "$ANDROID_DIR/src" "$BUILD_DIR/gen" -name "*.java" > "$BUILD_DIR/sources.txt"
javac --release 11 -classpath "$ANDROID_JAR" -d "$BUILD_DIR/classes" @"$BUILD_DIR/sources.txt"
"$D8" --min-api 26 --lib "$ANDROID_JAR" --output "$BUILD_DIR/dex" $(find "$BUILD_DIR/classes" -name "*.class")

echo "==> [5/6] Package APK with embedded Go server"
cp "$BUILD_DIR/dex/classes.dex" "$BUILD_DIR/stage/classes.dex"
(cd "$BUILD_DIR/stage" && zip -q -0 "$BUILD_DIR/unaligned.apk" classes.dex lib/arm64-v8a/libemasync_server.so)

"$ZIPALIGN" -f -p 4 "$BUILD_DIR/unaligned.apk" "$BUILD_DIR/aligned.apk"

echo "==> [6/6] Sign APK"
if [[ ! -f "$KEYSTORE" ]]; then
  mkdir -p "$(dirname "$KEYSTORE")"
  keytool -genkeypair -v -keystore "$KEYSTORE" -storepass emasync123 -keypass emasync123 \
    -alias emasync -keyalg RSA -keysize 2048 -validity 10000 \
    -dname "CN=EmaSync, OU=IMT Mines Ales, O=EmaSync, L=Ales, ST=Occitanie, C=FR" >/dev/null 2>&1
fi

"$APKSIGNER" sign \
  --ks "$KEYSTORE" \
  --ks-pass pass:emasync123 \
  --key-pass pass:emasync123 \
  --ks-key-alias emasync \
  --out "$DIST_DIR/EmaSync.apk" \
  "$BUILD_DIR/aligned.apk"

ls -lh "$DIST_DIR/EmaSync.apk"

if [[ "${1:-}" == "--install" ]]; then
  echo "==> Installation sur le téléphone ADB..."
  adb install -r "$DIST_DIR/EmaSync.apk"
  adb shell am start -n fr.minesales.emasync/.MainActivity
fi
