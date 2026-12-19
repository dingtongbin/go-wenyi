// SPDX-License-Identifier: Apache-2.0

//go:build android

package main

/*
#cgo LDFLAGS: -llog

#include <android/log.h>
#include <stdlib.h>

static void wenyi_go_log_info(const char* msg) {
  __android_log_print(ANDROID_LOG_INFO, "wenyi-go", "%s", msg);
}

static void wenyi_go_log_error(const char* msg) {
  __android_log_print(ANDROID_LOG_ERROR, "wenyi-go", "%s", msg);
}
*/
import "C"

import (
	"unsafe"
)

//export Java_org_wenyi_go_GoWenyiActivity_nativeRun
func Java_org_wenyi_go_GoWenyiActivity_nativeRun(env unsafe.Pointer, instance unsafe.Pointer) {
	runApp()
}

func androidLogInfo(msg string) {
	cs := C.CString(msg)
	defer C.free(unsafe.Pointer(cs))
	C.wenyi_go_log_info(cs)
}

func androidLogError(msg string) {
	cs := C.CString(msg)
	defer C.free(unsafe.Pointer(cs))
	C.wenyi_go_log_error(cs)
}
