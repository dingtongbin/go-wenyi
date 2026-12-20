// SPDX-License-Identifier: Apache-2.0

//go:build windows

package wenyi

import (
	"errors"
	"testing"
)

func TestOpenWithDefaultAppRejectsEmptyAndNulPaths(t *testing.T) {
	err := OpenWithDefaultApp("")
	if err == nil {
		t.Fatal("empty path should fail")
	}
	var structured *Error
	if !errors.As(err, &structured) || structured.Status != StatusInvalidArgument {
		t.Fatalf("empty path error = %#v", err)
	}
	err = OpenWithDefaultApp(string([]byte{'a', 0, 'b'}))
	if err == nil {
		t.Fatal("NUL path should fail")
	}
	if !errors.As(err, &structured) || structured.Status != StatusInvalidArgument {
		t.Fatalf("NUL path error = %#v", err)
	}
}
