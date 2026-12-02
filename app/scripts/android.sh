#!/usr/bin/env bash
# 打安卓开发版 APK(H5 打进包里),有连着的手机 / 模拟器就顺手装上打开。
#   npm run android                                   # 接口地址默认取电脑的局域网 IP:739(手机和电脑同一个 Wi-Fi)
#   WIKI_API_BASE=http://10.0.2.2:739 npm run android  # 安卓模拟器访问电脑用 10.0.2.2
# 后端要先起来(根目录 make backend),它监听 0.0.0.0:739。
set -euo pipefail
cd "$(dirname "$0")/.."

# Android Gradle 插件要 JDK 21+;系统默认的不够新就用 Homebrew 的
java_ok() { "$1/bin/java" -version 2>&1 | head -1 | grep -qE '"(2[1-9]|[3-9][0-9])'; }
if [ -z "${JAVA_HOME:-}" ] || ! java_ok "$JAVA_HOME"; then
  for j in openjdk@21 openjdk@23 openjdk; do
    h="/opt/homebrew/opt/$j/libexec/openjdk.jdk/Contents/Home"
    if [ -x "$h/bin/java" ] && java_ok "$h"; then export JAVA_HOME="$h"; break; fi
  done
fi
java_ok "${JAVA_HOME:-/nonexistent}" || { echo "需要 JDK 21 以上:brew install openjdk@21"; exit 1; }
export ANDROID_HOME="${ANDROID_HOME:-$HOME/Library/Android/sdk}"

if [ -z "${WIKI_API_BASE:-}" ]; then
  ip=$(ipconfig getifaddr en0 2>/dev/null || ipconfig getifaddr en1 2>/dev/null || echo 127.0.0.1)
  export WIKI_API_BASE="http://$ip:739"
fi
echo "接口地址:$WIKI_API_BASE"

rm -rf native/www
WIKI_NATIVE=1 npx taro build --type h5
[ -d android ] || npx cap add android
npx cap sync android
(cd android && ./gradlew assembleDebug --console=plain -q)
apk=android/app/build/outputs/apk/debug/app-debug.apk
echo "APK:$apk"

if command -v adb >/dev/null && adb get-state >/dev/null 2>&1; then
  adb install -r "$apk"
  adb shell am start -n com.flylib.englishwiki/.MainActivity >/dev/null
  echo "已装好并打开"
else
  echo "没有连着的手机:USB 连上并打开 USB 调试,或者把上面的 APK 发到手机上装"
fi
