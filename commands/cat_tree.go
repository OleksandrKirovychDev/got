package commands

import (
	"fmt"
	"strings"

	"github.com/OleksandrKirovychDev/got/object"
	"github.com/OleksandrKirovychDev/got/store"
)

func CatTree(args []string) (string, error) {
	if len(args) < 3 {
		return "", fmt.Errorf("usage: got cat-tree <hash>")
	}

	hash := args[2]
	raw, err := store.Read(ObjectsDir, hash)

	if err != nil {
		return "", fmt.Errorf("cat-tree: %w", err)
	}

	objType, content, err := object.ParseEnvelope(raw)

	if err != nil {
		return "", fmt.Errorf("cat-tree: %w", err)
	}

	if objType != "tree" {
		return "", fmt.Errorf("cat-tree: object %s is not a tree", hash)
	}

	parsedTree, err := object.ParseTree(content)

	if err != nil {
		return "", fmt.Errorf("cat-tree: %w", err)
	}

	var result strings.Builder

	for _, e := range parsedTree.Entries {
		fmt.Fprintf(&result, "%s %s %s\n", e.Mode, e.Hash, e.Name)
	}

	return result.String(), nil
}
