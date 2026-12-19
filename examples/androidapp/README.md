# go-wenyi Android host harness (probe; emulator + real-device verified)

This directory is a separate Go module (`examples/androidapp`) and a minimal
AGP application shell. It shows one viable way to run a Go `wenyi` application
on Android without moving platform code into Go:

- `examples/androidapp` builds as Go `c-shared` (`libwengigo.so`). Since
  v0.11.3 `purego`'s Android `dlopen` path requires cgo, Android Go builds use
  `CGO_ENABLED=1` with the Android NDK clang as `CC`. The binding package itself
  contains no cgo source; only the JNI export/log helper in this harness module
  imports `C`.
- `GoWenyiActivity extends org.libsdl.app.SDLActivity` loads
  `libSDL3.so` + `libwengigo.so`; `SDLActivity` owns the SurfaceView, input,
  IME and lifecycle JNI hooks, and its native main thread calls the Go JNI
  export. Go then drives `libwenyi.so` through the public `wenyi` package.
- `libwenyi.so` and `libSDL3.so` come from the wenyi core Android builds
  (`cmake --preset android-x86_64` / `android`). They are packaged into the APK
  `jniLibs`; the Go binding discovers the APK native library directory from
  `/proc/self/maps` (no JNI path lookup). The harness ran on the x86_64
  emulator without `WENYI_LIBRARY` or `LibraryPath` set.

Current status: this harness is a capability probe, not a release package. On
2026-12-19 it was also run on a real vivo V2301A (Android 16/SDK 36,
arm64-v8a, 1260x2800, density 560): the APK-loaded `libwenyi.so` rendered via
Vulkan/SPIR-V, the soft keyboard and ASCII input worked, and Home/resume plus
rotation repainted after the core Android surface-loss/repaint fixes. Release
signing/AAB, accessibility, safe-area/cutout insets, full IME composition/
candidate assertions and performance budgets are still not covered.

## Build

Use a JDK 17+ and the pinned NDK `28.2.13676358`. From the repository root,
the script cross-builds the probe and `libwengigo.so` and stages the APK
`jniLibs` from the wenyi core Android builds:

```powershell
powershell -ExecutionPolicy Bypass -File scripts\build-android.ps1 -Arch amd64 -StageJniLibs
# or -Arch all / -Arch arm64; artifacts land in artifacts/android/<x86_64|arm64-v8a>/
```

Manual c-shared build for the x86_64 emulator:

```powershell
$ndk = 'D:\tools\android-sdk\ndk\28.2.13676358\toolchains\llvm\prebuilt\windows-x86_64\bin'
$env:CGO_ENABLED = '1'
$env:GOOS = 'android'
$env:GOARCH = 'amd64' # x86_64 emulator; arm64 devices use GOARCH=arm64 and CC=aarch64-...-clang.cmd
$env:CC = "$ndk\x86_64-linux-android35-clang.cmd"
Push-Location examples/androidapp
go build -buildmode=c-shared -o ../../artifacts/android/x86_64/libwengigo.so .
Pop-Location

$a = 'examples/androidapp/android/app/src/main/jniLibs/x86_64'
New-Item -ItemType Directory -Force $a | Out-Null
Copy-Item artifacts/android/x86_64/libwengigo.so $a
Copy-Item D:\code\wenyi\build\android-x86_64\libwenyi.so $a
Copy-Item D:\code\wenyi\build\android-x86_64\_deps\sdl3\libSDL3.so $a
```

AGP build (from `examples/androidapp/android`):

```powershell
Set-Content local.properties @"
sdk.dir=D:/tools/android-sdk
sdl3.source.dir=D:/code/wenyi/build/android-deps/SDL
"@
$env:JAVA_HOME = 'D:\tools\android\jbr'
$env:ANDROID_HOME = 'D:\tools\android-sdk'
$env:GRADLE_USER_HOME = 'D:\tools\gradle-home'
& 'D:\tools\gradle-home\wrapper\dists\gradle-9.1.0-all\2x09zxy9y9fz2e9j6blrf3xag\gradle-9.1.0\bin\gradle.bat' assembleDebug
```

The debug APK is written to
`examples/androidapp/android/app/build/outputs/apk/debug/app-debug.apk`.
`-Pwenyi.abis=arm64-v8a` or `-Pwenyi.abis=x86_64` restricts the package ABIs
(default both); quote the property if your shell parses `=` specially.

## Emulator run (emulator only)

```powershell
adb install -r examples/androidapp/android/app/build/outputs/apk/debug/app-debug.apk
adb logcat -c
adb shell am start -n org.wenyi.go/.GoWenyiActivity
adb logcat -d -s wenyi-go SDL
```

The log lines report `platform=android backend=... input=... services=...`,
window metrics, tree size, pointer events (touch id/type/pressure), key events
(back is key `27` = Escape), text/IME events and lifecycle window events.
The probe runs for at most 120 seconds and then exits cleanly. Measured on the
x86_64 emulator (`wenyi_api35`, Android 15): `platform=android
backend=software ... software_fallback=true`, metrics `logical=411x914
pixel=1080x2400 scale=2.62`, tap touch events `id=2 type=touch pressure=1.00`,
`input text hello` key/text events with the soft keyboard visible on screen,
rotation `2400x1080` and back, HOME/resume focus/minimized/restored events.
The debug APK with both staged ABIs was `8,607,216` bytes.

### Real-device run (2026-12-19)

```text
vivo V2301A (PD2301), adb 10AD8R04UC00230, Android 16 (SDK 36), arm64-v8a
1260x2800, density 560 (3.50 scale), 104px top cutout
artifacts: android/<abi> builds, arm64-only APK 4,465,609 bytes
core evidence: build/android_evidence/real_device (local ignored)
```

- Harness rendered via `libwenyi.so` resolved from the APK native library
  directory; focused TextInput showed the on-device soft keyboard and accepted
  `adb shell input text hello` / `abc`.
- Home/resume now repaints and keeps the input/IME active; rotation locks
  1260x2800 -> 2800x1260 and back render. This exercised the core fixes for
  SDL3 Android surface-loss swapchain retry (`gpu_renderer.cpp`) and
  restored/exposed repaint requests (`window.cpp`).
- Remaining gaps are unchanged: no release signing/AAB, no accessibility
  bridge, no safe-area/cutout insets in the frozen app ABI, no full
  composition/candidate assertions, no Android CI or performance budgets.
