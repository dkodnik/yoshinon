// SPDX-License-Identifier: MIT
package textbox

import (
	"os"
	"path/filepath"
	"testing"

	"yoshinon/internal/testutil"
)

func TestCoverageRemaining(t *testing.T) {
	setGlobals()
	t.Cleanup(setGlobals)

	if p := testutil.WithoutTerminal(func() { (model{}).View() }); p == nil {
		t.Error("View did not panic without a terminal")
	}
	path := filepath.Join(t.TempDir(), "content.txt")
	if err := os.WriteFile(path, []byte("hello\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if p := testutil.WithoutTerminal(func() {
		RunTextbox(Textbox_config{File: path, Height: 10, Width: 50})
	}); p == nil {
		t.Error("RunTextbox did not panic without a terminal")
	}
}
