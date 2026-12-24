//go:build !ios && !android

package app

import (
	"os"
	"path/filepath"
	"testing"
)

func TestConcurrentEditorsCannotOverwriteEachOther(t *testing.T) {
	a := &App{}
	path := filepath.Join(t.TempDir(), "shared.md")
	if err := os.WriteFile(path, []byte("base"), 0600); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 2)
	for _, text := range []string{"first", "second"} {
		go func() { done <- a.SaveFileIfUnchanged(path, text, "base") }()
	}
	first, second := <-done, <-done
	if (first == nil) == (second == nil) {
		t.Fatalf("expected exactly one successful save: %v %v", first, second)
	}
	content, err := a.ReadFile(path)
	if err != nil || (content != "first" && content != "second") {
		t.Fatalf("unexpected content %q, %v", content, err)
	}
	if err := a.SaveFileIfUnchanged(path, content, "base"); err != nil {
		t.Fatal(err)
	}
	cancelled := confirmUnsavedSessions([]EditorSessionState{{IsEditing: true, HasUnsaved: true, CurrentPath: path, OriginalContent: "base", Content: "stale"}},
		func(string, string) string { return "Save" }, a.SaveFileIfUnchanged, func(string, string) {})
	if !cancelled {
		t.Fatal("quit must stop when a save conflicts")
	}
	if after, _ := a.ReadFile(path); after != content {
		t.Fatal("quit overwrote another editor")
	}
}

func TestSavePreservesTargetAndMode(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "target.md")
	link := filepath.Join(dir, "link.md")
	if err := os.WriteFile(path, []byte("before"), 0600); err != nil {
		t.Fatal(err)
	}
	before, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("target.md", link); err != nil {
		t.Skip(err)
	}
	if err := writeDocumentFile(link, []byte("after"), 0644); err != nil {
		t.Fatal(err)
	}
	after, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if os.SameFile(before, after) || after.Mode().Perm() != before.Mode().Perm() {
		t.Fatal("expected replacement with original permissions")
	}
	if _, err := os.Readlink(link); err != nil {
		t.Fatal(err)
	}
	if body, err := os.ReadFile(path); err != nil || string(body) != "after" {
		t.Fatalf("content %q, %v", body, err)
	}
	if files, err := os.ReadDir(dir); err != nil || len(files) != 2 {
		t.Fatal("unexpected staging file")
	}
}

func TestTranslationDoesNotOverwriteAnInterveningSave(t *testing.T) {
	a := &App{}
	path := filepath.Join(t.TempDir(), "guide-ko.md")
	target := TranslatedDocumentTarget{Path: path, FileName: filepath.Base(path)}
	if err := a.SaveFile(path, "manually edited"); err != nil {
		t.Fatal(err)
	}
	if err := a.saveTranslation(target, "translation", ""); err == nil {
		t.Fatal("overwrote newly created file")
	}
	target.Exists = true
	if err := a.saveTranslation(target, "translation", "before"); err == nil {
		t.Fatal("overwrote newer edits")
	}
	if body, err := a.ReadFile(path); err != nil || body != "manually edited" {
		t.Fatalf("%q %v", body, err)
	}
}
