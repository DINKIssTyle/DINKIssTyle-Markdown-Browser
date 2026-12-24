package app

import (
	"fmt"
	"log"
	"os"
)

// SaveFile saves the content to a file
func (a *App) SaveFile(path string, content string) error {
	a.documentWriteMu.Lock()
	defer a.documentWriteMu.Unlock()
	return a.saveDocument(path, content)
}

// SaveFileIfUnchanged serializes comparisons and writes across tabs and quit prompts.
func (a *App) SaveFileIfUnchanged(path, content, original string) error {
	a.documentWriteMu.Lock()
	defer a.documentWriteMu.Unlock()
	current, err := a.ReadFile(path)
	if err != nil {
		return err
	}
	if current == content {
		return nil
	}
	if current != original {
		return fmt.Errorf("Document changed on disk. Use Save As to keep your edits: %s", path)
	}
	return a.saveDocument(path, content)
}

func (a *App) saveDocument(path, content string) error {
	resolved := resolvePersistedDocumentPath(path)
	if err := writeDocumentFile(resolved, []byte(content), 0644); err != nil {
		return err
	}
	log.Printf("document: saved path=%s", resolved)
	return nil
}

// A translation may finish long after the user approved its destination.
func (a *App) saveTranslation(target TranslatedDocumentTarget, content, original string) error {
	if target.Exists {
		return a.SaveFileIfUnchanged(target.Path, content, original)
	}
	a.documentWriteMu.Lock()
	defer a.documentWriteMu.Unlock()
	if _, err := os.Lstat(target.Path); err == nil {
		return fmt.Errorf("%s was created while translating", target.FileName)
	} else if !os.IsNotExist(err) {
		return err
	}
	return a.saveDocument(target.Path, content)
}
