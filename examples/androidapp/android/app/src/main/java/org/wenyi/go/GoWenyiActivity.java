// SPDX-FileCopyrightText: 2026 dingtongbin
// SPDX-License-Identifier: Apache-2.0
package org.wenyi.go;

import org.libsdl.app.SDLActivity;

/**
 * Minimal Android host for the go-wenyi binding.
 *
 * SDLActivity owns the SurfaceView, touch/pen/key/IME dispatch and lifecycle
 * JNI hooks. getLibraries loads libSDL3.so followed by the Go c-shared library
 * libwengigo.so (built from examples/androidapp); main() runs on SDLActivity's
 * native main thread and calls the Go JNI export, which enters package wenyi
 * and drives libwenyi.so through the public C ABI. libwenyi.so is resolved by
 * the Go binding from the APK native library directory; no Go-side platform
 * runtime exists.
 */
public class GoWenyiActivity extends SDLActivity {
    @Override
    protected String[] getLibraries() {
        return new String[] { "SDL3", "wengigo" };
    }

    @Override
    protected void main() {
        nativeRun();
    }

    private native void nativeRun();
}
