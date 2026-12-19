// SPDX-License-Identifier: Apache-2.0

//go:build android

package wenyi

import "os"

// androidNativeLibraryDirs returns directories of shared objects mapped into
// this Android process. The APK native library directory is discovered from
// /proc/self/maps without a JNI bridge.
func androidNativeLibraryDirs() []string {
	data, err := os.ReadFile("/proc/self/maps")
	if err != nil {
		return nil
	}
	return parseMapsLibraryDirs(string(data))
}
