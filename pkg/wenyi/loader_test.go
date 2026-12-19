// SPDX-License-Identifier: Apache-2.0

package wenyi

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestColorHelpers(t *testing.T) {
	if got := RGB(1, 2, 3); got != (Color{1, 2, 3, 255}) {
		t.Fatalf("RGB = %+v", got)
	}
	if got := RGBA(1, 2, 3, 4); got != (Color{1, 2, 3, 4}) {
		t.Fatalf("RGBA = %+v", got)
	}
	if got := HexColor("#112233"); got != (Color{0x11, 0x22, 0x33, 0xff}) {
		t.Fatalf("HexColor #112233 = %+v", got)
	}
	if got := HexColor("#aBcDeF01"); got != (Color{0xab, 0xcd, 0xef, 0x01}) {
		t.Fatalf("HexColor #aBcDeF01 = %+v", got)
	}
	for _, invalid := range []string{"", "#12345", "#1234567", "112233", "#gggggg", "#11223344x", " #112233"} {
		if got := HexColor(invalid); got != (Color{}) {
			t.Errorf("HexColor(%q) = %+v, want zero", invalid, got)
		}
	}
	if got := RGB(1, 2, 3).WithAlpha(9); got != (Color{1, 2, 3, 9}) {
		t.Fatalf("WithAlpha = %+v", got)
	}
	if got := RGBA(0x0a, 0xbc, 0xde, 0x01).String(); got != "#0abcde01" {
		t.Fatalf("String = %q", got)
	}
}

func TestResolveLibraryPathOrder(t *testing.T) {
	libName := libraryFileName()

	t.Run("override", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, libName)
		if err := os.WriteFile(path, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
		got, err := ResolveLibraryPath(path)
		if err != nil {
			t.Fatalf("ResolveLibraryPath: %v", err)
		}
		want, _ := filepath.Abs(path)
		if got != want {
			t.Fatalf("got %q, want %q", got, want)
		}
		if _, err := ResolveLibraryPath(filepath.Join(dir, "missing.dll")); err == nil {
			t.Fatal("expected missing explicit path error")
		}
	})

	t.Run("env WENYI_LIBRARY", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "custom.dll")
		if err := os.WriteFile(path, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
		t.Setenv("WENYI_LIBRARY", path)
		t.Setenv("WENYI_ROOT", filepath.Join(dir, "ignored"))
		got, err := ResolveLibraryPath("")
		if err != nil {
			t.Fatalf("ResolveLibraryPath: %v", err)
		}
		want, _ := filepath.Abs(path)
		if got != want {
			t.Fatalf("got %q, want %q", got, want)
		}
		t.Setenv("WENYI_LIBRARY", filepath.Join(dir, "missing.dll"))
		if _, err := ResolveLibraryPath(""); err == nil {
			t.Fatal("expected missing WENYI_LIBRARY error")
		}
	})

	t.Run("WENYI_ROOT", func(t *testing.T) {
		root := t.TempDir()
		shared := filepath.Join(root, "build", "shared")
		if err := os.MkdirAll(shared, 0o755); err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(shared, libName)
		if err := os.WriteFile(path, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
		t.Setenv("WENYI_LIBRARY", "")
		t.Setenv("WENYI_ROOT", root)
		got, err := ResolveLibraryPath("")
		if err != nil {
			t.Fatalf("ResolveLibraryPath: %v", err)
		}
		want, _ := filepath.Abs(path)
		if got != want {
			t.Fatalf("got %q, want %q", got, want)
		}
	})

	t.Run("local bin", func(t *testing.T) {
		dir := t.TempDir()
		bin := filepath.Join(dir, "bin")
		if err := os.MkdirAll(bin, 0o755); err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(bin, libName)
		if err := os.WriteFile(path, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
		t.Setenv("WENYI_LIBRARY", "")
		t.Setenv("WENYI_ROOT", "")
		t.Chdir(dir)
		got, err := ResolveLibraryPath("")
		if err != nil {
			t.Fatalf("ResolveLibraryPath: %v", err)
		}
		want, _ := filepath.Abs(path)
		if got != want {
			t.Fatalf("got %q, want %q", got, want)
		}
	})

	t.Run("development fallback", func(t *testing.T) {
		base := t.TempDir()
		work := filepath.Join(base, "go-wenyi")
		shared := filepath.Join(base, "wenyi", "build", "shared")
		if err := os.MkdirAll(work, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.MkdirAll(shared, 0o755); err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(shared, libName)
		if err := os.WriteFile(path, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
		t.Setenv("WENYI_LIBRARY", "")
		t.Setenv("WENYI_ROOT", "")
		t.Chdir(work)
		got, err := ResolveLibraryPath("")
		if err != nil {
			t.Fatalf("ResolveLibraryPath: %v", err)
		}
		want, _ := filepath.Abs(path)
		if got != want {
			t.Fatalf("got %q, want %q", got, want)
		}
	})
}

func TestLibraryLoadVersionAndABI(t *testing.T) {
	if err := Load(""); err != nil {
		if err := Load(os.Getenv("WENYI_LIBRARY")); err != nil {
			t.Fatalf("Load library: %v (tried WENYI_LIBRARY=%q)", err, os.Getenv("WENYI_LIBRARY"))
		}
	}
	if LoadedLibraryPath() == "" || !filepath.IsAbs(LoadedLibraryPath()) {
		t.Fatalf("LoadedLibraryPath = %q", LoadedLibraryPath())
	}
	major, minor, patch, err := Version()
	if err != nil {
		t.Fatalf("Version: %v", err)
	}
	if major != 0 || minor != 1 || patch != 0 {
		t.Fatalf("version = %d.%d.%d, want 0.1.0", major, minor, patch)
	}
	info, err := QueryABIInfo()
	if err != nil {
		t.Fatalf("QueryABIInfo: %v", err)
	}
	if info.Major != 0 || info.Minor != 1 || info.Revision != 0 || info.Version != (0<<16|1<<8|0) {
		t.Fatalf("ABI info = %+v", info)
	}
	if info.FeatureLevel != 1 {
		t.Fatalf("ABI feature level = %d, want 1", info.FeatureLevel)
	}
	if len(info.BuildID) == 0 || len(info.LockHash) == 0 {
		t.Fatalf("ABI identity strings missing: %+v", info)
	}
	if err := Load("definitely-missing-libwenyi.dll"); err == nil {
		t.Fatal("expected Load with missing explicit path to fail")
	} else if !strings.Contains(err.Error(), "missing") {
		t.Logf("missing path error: %v", err)
	}
}

func TestNoCgoSources(t *testing.T) {
	// The binding must build without cgo: reject any import "C" in module Go files.
	root, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	err = filepath.WalkDir(root, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			name := entry.Name()
			if name == ".git" || name == "artifacts" || name == "bin" {
				return filepath.SkipDir
			}
			// A nested go.mod marks a separate module (for example the Android
			// JNI host harness in examples/androidapp) that is not part of the
			// binding module's no-cgo proof.
			if path != root {
				if _, statErr := os.Stat(filepath.Join(path, "go.mod")); statErr == nil {
					return filepath.SkipDir
				}
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") {
			return nil
		}
		data, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		text := string(data)
		for _, line := range strings.Split(text, "\n") {
			trimmed := strings.TrimSpace(line)
			if trimmed == `import "C"` || trimmed == "import \"C\"" {
				t.Errorf("%s imports C", path)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk: %v", err)
	}
}

func TestStatusNames(t *testing.T) {
	if StatusOK.Name() != "WY_OK" || StatusInvalidHandle.Name() != "WY_ERR_INVALID_HANDLE" {
		t.Fatalf("unexpected status names: %q %q", StatusOK.Name(), StatusInvalidHandle.Name())
	}
	if got := Status(-999).Name(); !strings.Contains(got, "-999") {
		t.Fatalf("unknown status name = %q", got)
	}
}
