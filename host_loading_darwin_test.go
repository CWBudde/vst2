//go:build !plugin

package vst2

import (
	"path/filepath"
	"testing"
)

// TAL-NoiseMaker is Intel-only. Exercise failed bundle loading on both CPUs.
func TestInvalidBundle(t *testing.T) {
	dir := t.TempDir()
	for _, path := range []string{"", "bad\x00.vst", dir, filepath.Join(dir, "missing–effect.vst")} {
		if m, err := Open(path); err == nil {
			m.Close()
			t.Fatalf("opened invalid path %q", path)
		}
	}
}
