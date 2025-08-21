package python

import (
	"os"
	"path/filepath"
)

const (
	PythonCacheDir = "/Users/admin/Library/Caches/llgo/python/python-build-standalone-3.12.11"
)

// SetupEnvironment sets up the Python environment variables for the cached Python environment
func SetupEnvironment() {
	pythonDir := filepath.Join(PythonCacheDir, "python")
	pythonLibDir := filepath.Join(pythonDir, "lib")
	
	// Set DYLD_LIBRARY_PATH to force use of cached Python library
	os.Setenv("DYLD_LIBRARY_PATH", pythonLibDir)
	
	// Set PYTHONHOME to force use of cached Python environment
	os.Setenv("PYTHONHOME", pythonDir)
}

// AutoSetup is called automatically when Python packages are loaded
func AutoSetup() {
	SetupEnvironment()
} 