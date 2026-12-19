// SPDX-License-Identifier: Apache-2.0

package main

// main is required for -buildmode=c-shared; the Android host invokes the
// exported JNI entry from SDLActivity's native main thread instead.
func main() {}
