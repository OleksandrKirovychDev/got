package workspace

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/OleksandrKirovychDev/got/object"
	"github.com/OleksandrKirovychDev/got/store"
)

const ignoreFile = ".gotignore"

type Ignore struct {
	patterns []string
}

func LoadIgnore(rootPath string) (*Ignore, error) {
	data, err := os.ReadFile(filepath.Join(rootPath, ignoreFile))

	if err != nil {
		if os.IsNotExist(err) {
			return &Ignore{}, nil
		}
		return nil, err
	}

	var patterns []string

	for line := range strings.SplitSeq(string(data), "\n") {
		line = strings.TrimSpace(line)

		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		patterns = append(patterns, line)
	}

	return &Ignore{patterns: patterns}, nil
}

func (i *Ignore) Match(relPath string) bool {
	if i == nil || len(i.patterns) == 0 {
		return false
	}

	rel := filepath.ToSlash(relPath)
	base := filepath.Base(rel)

	for _, pat := range i.patterns {
		p := strings.TrimSuffix(pat, "/")

		if p == rel || p == base {
			return true
		}

		if ok, _ := filepath.Match(p, rel); ok {
			return true
		}

		if ok, _ := filepath.Match(p, base); ok {
			return true
		}
	}

	return false
}

func RestoreTree(rootPath, objectsDir, treeHash string) error {
	ignore, err := LoadIgnore(rootPath)

	if err != nil {
		return fmt.Errorf("restore: %w", err)
	}

	tree, err := readTree(objectsDir, treeHash)

	if err != nil {
		return fmt.Errorf("restore: %w", err)
	}

	wanted := make(map[string]object.TreeEntry, len(tree.Entries))

	for _, e := range tree.Entries {
		wanted[filepath.ToSlash(e.Name)] = e
	}

	if err := deleteUntracked(rootPath, wanted, ignore); err != nil {
		return fmt.Errorf("restore: %w", err)
	}

	for _, e := range tree.Entries {
		if err := writeEntry(rootPath, objectsDir, e); err != nil {
			return fmt.Errorf("restore: %w", err)
		}
	}

	return nil
}

func readTree(objectsDir, treeHash string) (*object.Tree, error) {
	raw, err := store.Read(objectsDir, treeHash)

	if err != nil {
		return nil, err
	}

	objType, content, err := object.ParseEnvelope(raw)

	if err != nil {
		return nil, err
	}

	if objType != "tree" {
		return nil, fmt.Errorf("object %s is not a tree", treeHash)
	}

	return object.ParseTree(content)
}

func deleteUntracked(rootPath string, wanted map[string]object.TreeEntry, ignore *Ignore) error {
	return filepath.WalkDir(rootPath, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if path == rootPath {
			return nil
		}

		rel, err := filepath.Rel(rootPath, path)

		if err != nil {
			return err
		}

		relSlash := filepath.ToSlash(rel)

		if relSlash == ".got" {
			return fs.SkipDir
		}

		if ignore.Match(relSlash) {
			if d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}

		if d.IsDir() {
			return nil
		}

		if _, keep := wanted[relSlash]; keep {
			return nil
		}

		return os.Remove(path)
	})
}

func writeEntry(rootPath, objectsDir string, entry object.TreeEntry) error {
	raw, err := store.Read(objectsDir, entry.Hash)

	if err != nil {
		return err
	}

	objType, content, err := object.ParseEnvelope(raw)

	if err != nil {
		return err
	}

	if objType != "blob" {
		return fmt.Errorf("entry %s is not a blob (got %s)", entry.Name, objType)
	}

	target := filepath.Join(rootPath, entry.Name)

	if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
		return err
	}

	return os.WriteFile(target, content, 0644)
}
