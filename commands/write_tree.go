package commands

import (
	"io/fs"
	"os"
	"path/filepath"

	"github.com/OleksandrKirovychDev/got/object"
	"github.com/OleksandrKirovychDev/got/store"
	"github.com/OleksandrKirovychDev/got/workspace"
)

func WriteTree() (string, error) {
	entries := []object.TreeEntry{}
	rootDir := "."

	ignore, err := workspace.LoadIgnore(rootDir)

	if err != nil {
		return "", err
	}

	err = filepath.WalkDir(rootDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if path == GotDir {
			return fs.SkipDir
		}

		if path != rootDir && ignore.Match(path) {
			if d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}

		if d.IsDir() {
			return nil
		}

		data, err := os.ReadFile(path)

		if err != nil {
			return err
		}

		blob := &object.Blob{Data: data}
		hash := object.Hash(blob)

		err = store.Write(ObjectsDir, hash, object.Envelope(blob))
		if err != nil {
			return err
		}

		entries = append(entries, object.TreeEntry{Hash: hash, Name: path, Mode: "100644"})

		return nil
	})

	if err != nil {
		return "", err
	}

	tree := &object.Tree{Entries: entries}
	treeHash := object.Hash(tree)

	err = store.Write(ObjectsDir, treeHash, object.Envelope(tree))

	if err != nil {
		return "", err
	}

	return treeHash, nil
}
