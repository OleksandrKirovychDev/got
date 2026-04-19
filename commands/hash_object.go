package commands

import (
	"fmt"
	"os"

	"github.com/OleksandrKirovychDev/got/object"
	"github.com/OleksandrKirovychDev/got/store"
)

func HashObject(args []string) (string, error) {
	if len(args) < 3 {
		return "", fmt.Errorf("usage: got hash-object <file>")
	}

	data, err := os.ReadFile(args[2])

	if err != nil {
		return "", fmt.Errorf("hash-object: %w", err)
	}

	blob := &object.Blob{Data: data}
	hash := object.Hash(blob)

	err = store.Write(ObjectsDir, hash, object.Envelope(blob))

	if err != nil {
		return "", fmt.Errorf("hash-object: %w", err)
	}

	return hash, nil
}
