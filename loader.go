// SPDX-License-Identifier: Apache-2.0

package wenyi

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"unsafe"

	"github.com/dingtongbin/go-wenyi/internal/cabi"
)

// contextPtr is an opaque wy_context* handle.
type contextPtr = unsafe.Pointer

var (
	libMu     sync.Mutex
	libHandle uintptr
	libAPI    *cabi.API
	libPath   string
)

func libraryFileName() string {
	switch runtime.GOOS {
	case "windows":
		return "libwenyi.dll"
	case "darwin":
		return "libwenyi.dylib"
	default:
		return "libwenyi.so"
	}
}

func existingFile(path string) bool {
	if path == "" {
		return false
	}
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

func executableDir() string {
	exe, err := os.Executable()
	if err != nil {
		return ""
	}
	return filepath.Dir(exe)
}

func workingDir() string {
	dir, err := os.Getwd()
	if err != nil {
		return ""
	}
	return dir
}

// ResolveLibraryPath applies the documented library resolution order:
//
//  1. explicit override (AppOptions.LibraryPath or Load argument)
//  2. WENYI_LIBRARY
//  3. WENYI_ROOT/build/shared, local bin/ and executable directory candidates
//  4. development fallback ../wenyi/build/shared
//
// It returns the first existing file. Explicit override and WENYI_LIBRARY are
// used exclusively when set.
func ResolveLibraryPath(override string) (string, error) {
	name := libraryFileName()
	absClean := func(p string) string {
		if p == "" {
			return ""
		}
		if abs, err := filepath.Abs(p); err == nil {
			return abs
		}
		return filepath.Clean(p)
	}
	if override != "" {
		if existingFile(override) {
			return absClean(override), nil
		}
		return "", fmt.Errorf("wenyi library not found at explicit path %q", override)
	}
	if env := os.Getenv("WENYI_LIBRARY"); env != "" {
		if existingFile(env) {
			return absClean(env), nil
		}
		return "", fmt.Errorf("WENYI_LIBRARY points to a missing file: %q", env)
	}

	cwd := workingDir()
	exeDir := executableDir()
	var candidates []string
	add := func(dir string) {
		if dir == "" {
			return
		}
		candidates = append(candidates, filepath.Join(dir, name))
	}
	if root := os.Getenv("WENYI_ROOT"); root != "" {
		add(filepath.Join(root, "build", "shared"))
		add(filepath.Join(root, "build", "shared", "Release"))
		add(filepath.Join(root, "build", "shared", "Debug"))
		add(root)
	}
	if cwd != "" {
		add(filepath.Join(cwd, "bin"))
		add(filepath.Join(cwd, "lib"))
	}
	if exeDir != "" {
		add(filepath.Join(exeDir, "bin"))
		add(filepath.Join(exeDir, "lib"))
		add(exeDir)
	}
	if cwd != "" {
		add(cwd)
	}
	// Development fallback relative to the repository checkout.
	if cwd != "" {
		add(filepath.Join(cwd, "..", "wenyi", "build", "shared"))
		add(filepath.Join(cwd, "..", "..", "wenyi", "build", "shared"))
	}
	if exeDir != "" {
		add(filepath.Join(exeDir, "..", "wenyi", "build", "shared"))
		add(filepath.Join(exeDir, "..", "..", "wenyi", "build", "shared"))
	}

	seen := make(map[string]bool, len(candidates))
	var tried []string
	for _, candidate := range candidates {
		clean := absClean(candidate)
		if clean == "" || seen[clean] {
			continue
		}
		seen[clean] = true
		tried = append(tried, clean)
		if existingFile(clean) {
			return clean, nil
		}
	}
	if len(tried) == 0 {
		return "", fmt.Errorf("wenyi library %s not found; set WENYI_LIBRARY or AppOptions.LibraryPath", name)
	}
	return "", fmt.Errorf("wenyi library %s not found; tried:\n  %s", name, strings.Join(tried, "\n  "))
}

func prependLibraryDirToPath(path string) {
	if runtime.GOOS != "windows" {
		return
	}
	dir := filepath.Dir(path)
	current := os.Getenv("PATH")
	for _, entry := range filepath.SplitList(current) {
		if strings.EqualFold(filepath.Clean(entry), filepath.Clean(dir)) {
			return
		}
	}
	if current == "" {
		_ = os.Setenv("PATH", dir)
	} else {
		_ = os.Setenv("PATH", dir+string(os.PathListSeparator)+current)
	}
}

// Load loads and binds the wenyi shared library. It is idempotent; the first
// successful load determines the process-wide library path. override selects an
// explicit library path, otherwise ResolveLibraryPath is applied.
func Load(override string) error {
	_, err := ensureLoaded(override)
	return err
}

func ensureLoaded(override string) (*cabi.API, error) {
	libMu.Lock()
	defer libMu.Unlock()
	if libAPI != nil {
		if override != "" && !existingFile(override) {
			return nil, fmt.Errorf("wenyi library not found at explicit path %q", override)
		}
		return libAPI, nil
	}
	path, err := ResolveLibraryPath(override)
	if err != nil {
		return nil, err
	}
	prependLibraryDirToPath(path)
	handle, err := cabi.LoadLibrary(path)
	if err != nil {
		return nil, fmt.Errorf("wenyi: load library: %w", err)
	}
	api, err := cabi.Bind(handle)
	if err != nil {
		cabi.FreeLibrary(handle)
		return nil, fmt.Errorf("wenyi: bind public ABI: %w", err)
	}
	libHandle = handle
	libAPI = api
	libPath = path
	return api, nil
}

// getAPI returns the loaded API, loading the library with default resolution
// when needed.
func getAPI() *cabi.API {
	api, _ := ensureLoaded("")
	return api
}

// LoadedLibraryPath returns the path of the loaded native library, or an empty
// string before Load/NewApp.
func LoadedLibraryPath() string {
	libMu.Lock()
	defer libMu.Unlock()
	return libPath
}

// ABIInfo is the identity snapshot reported by wy_abi_query plus wy_version.
type ABIInfo struct {
	Version      uint32
	Major        uint32
	Minor        uint32
	Revision     uint32
	FeatureLevel uint32
	BuildID      string
	LockHash     string
	Capabilities [4]uint64
}

// Version returns the unified wenyi version (0.1.0 for the frozen public ABI).
func Version() (major, minor, patch int, err error) {
	api, err := ensureLoaded("")
	if err != nil {
		return 0, 0, 0, err
	}
	packed := api.Version()
	return int(packed >> 16 & 0xff), int(packed >> 8 & 0xff), int(packed & 0xff), nil
}

// ABIInfo queries the loaded library's ABI identity.
func QueryABIInfo() (ABIInfo, error) {
	api, err := ensureLoaded("")
	if err != nil {
		return ABIInfo{}, err
	}
	raw := cabi.ABIIdentity{StructSize: cabi.SizeofABIIdentity}
	status := api.ABIQuery(&raw)
	if status != cabi.OK {
		return ABIInfo{}, statusError("wy_abi_query", status)
	}
	info := ABIInfo{
		Version:      api.Version(),
		Major:        raw.ABIMajor,
		Minor:        raw.ABIMinor,
		Revision:     raw.ABIRevision,
		FeatureLevel: raw.FeatureLevel,
		Capabilities: raw.Capabilities,
	}
	if raw.BuildID.Len != 0 && raw.BuildID.Data != nil {
		info.BuildID = cStringN(raw.BuildID.Data, raw.BuildID.Len)
	}
	if raw.LockHash.Len != 0 && raw.LockHash.Data != nil {
		info.LockHash = cStringN(raw.LockHash.Data, raw.LockHash.Len)
	}
	return info, nil
}
