package store

import (
	"fmt"
	"os"
	"path/filepath"
)

func Write(rootPath, hash string, data []byte) error {
	if len(hash) < 3 {
        return fmt.Errorf("invalid hash: %s", hash)
    }

	dir := filepath.Join(rootPath, hash[:2])

	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	filename := filepath.Join(dir, hash[2:])

	return os.WriteFile(filename, data, 0644)
}

func Read(rootPath, hash string) ([]byte, error) {
	if len(hash) < 3 {
        return nil, fmt.Errorf("invalid hash: %s", hash)
    }
	
	dir := filepath.Join(rootPath, hash[:2])
	filename := filepath.Join(dir, hash[2:])

	return os.ReadFile(filename)
}

