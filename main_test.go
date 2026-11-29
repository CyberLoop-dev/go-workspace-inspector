package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWorkspaceUse(t *testing.T) {
	dir := t.TempDir()
	mod := filepath.Join(dir, "app")
	if err := os.Mkdir(mod, 0755); err != nil { t.Fatal(err) }
	if err := os.WriteFile(filepath.Join(mod, "go.mod"), []byte("module example.com/app\n"), 0644); err != nil { t.Fatal(err) }
	work := filepath.Join(dir, "go.work")
	if err := os.WriteFile(work, []byte("go 1.22\nuse (\n ./app\n)\n"), 0644); err != nil { t.Fatal(err) }
	report, err := parse(work)
	if err != nil { t.Fatal(err) }
	if len(report.Modules) != 1 || !report.Modules[0].HasGoMod { t.Fatalf("unexpected modules: %#v", report.Modules) }
}
