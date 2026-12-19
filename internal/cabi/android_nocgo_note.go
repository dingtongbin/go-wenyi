// SPDX-License-Identifier: Apache-2.0

//go:build android && !cgo

package cabi

// purego v0.11.3 implements Dlopen on Android through cgo (dlfcn_android.go ->
// internal/cgo using libdl). With CGO_ENABLED=0 the purego package itself does
// not compile on GOOS=android (undefined: cgo.Dlopen/Dlsym/Dlclose). Build
// Android targets with CGO_ENABLED=1 and an Android NDK clang as CC; desktop
// targets keep the CGO_ENABLED=0 purego path.
