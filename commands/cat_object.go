package commands

import (
	"fmt"

	"github.com/OleksandrKirovychDev/got/object"
	"github.com/OleksandrKirovychDev/got/store"
)

func CatObject(args []string) (string, error) {
	if len(args) < 3 {
		return "", fmt.Errorf("usage: got cat-object <hash>")
	}

	raw, err := store.Read(ObjectsDir, args[2])

	if err != nil {
		return "", fmt.Errorf("cat-object: %w", err)
	}

	objType, content, err := object.ParseEnvelope(raw)
	if err != nil {
		return "", fmt.Errorf("cat-object: %w", err)
	}

	return fmt.Sprintf("type: %s\n%s", objType, content), nil
}
