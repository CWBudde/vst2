//go:build !plugin
// +build !plugin

package vst2

import "testing"

func TestOpenMissingModule(t *testing.T) {
	for i := 0; i < 10; i++ {
		if _, err := Open("/missing/plugin.so"); err == nil {
			t.Fatal("expected a loader error")
		}
	}
}
