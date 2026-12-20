// SPDX-License-Identifier: Apache-2.0

//go:build windows

package wenyi

import (
	"errors"
	"os"
	"testing"
)

func TestChooseFolderValidationAndHeadlessUnsupported(t *testing.T) {
	app, err := NewApp(AppOptions{Width: 320, Height: 200, Headless: true, Renderer: RendererSoftware, LibraryPath: os.Getenv("WENYI_LIBRARY")})
	if err != nil {
		t.Skipf("wenyi library unavailable: %v", err)
	}
	defer app.Close()
	win, err := app.NewWindow(WindowOptions{Title: "choose folder", Width: 320, Height: 200})
	if err != nil {
		t.Fatalf("NewWindow: %v", err)
	}
	path, err := win.ChooseFolder(FolderDialogOptions{})
	if path != "" {
		t.Fatalf("headless ChooseFolder path = %q, want empty", path)
	}
	var structured *Error
	if !errors.As(err, &structured) || structured.Status != StatusUnsupported {
		t.Fatalf("headless ChooseFolder error = %#v, want StatusUnsupported", err)
	}
	if _, err := win.ChooseFolder(FolderDialogOptions{Title: "bad\x00title"}); err == nil {
		t.Fatal("NUL title should fail")
	} else if !errors.As(err, &structured) || structured.Status != StatusInvalidArgument {
		t.Fatalf("NUL title error = %#v, want StatusInvalidArgument", err)
	}
	if _, err := win.ChooseFolder(FolderDialogOptions{DefaultLocation: "bad\x00path"}); err == nil {
		t.Fatal("NUL path should fail")
	} else if !errors.As(err, &structured) || structured.Status != StatusInvalidArgument {
		t.Fatalf("NUL path error = %#v, want StatusInvalidArgument", err)
	}

	// Invalid option strings are rejected with structured invalid-argument
	// errors before any native dialog can open. Use a non-headless check by
	// calling the validation through a closed window handle path first.
	if _, err := (&Window{}).ChooseFolder(FolderDialogOptions{}); err == nil {
		t.Fatal("invalid Window should fail")
	} else if !errors.As(err, &structured) || structured.Status != StatusInvalidHandle {
		t.Fatalf("invalid window error = %#v", err)
	}
}
