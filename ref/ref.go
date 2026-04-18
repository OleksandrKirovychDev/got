package ref

import (
	"os"
	"path/filepath"
	"strings"
)


func GetHead(rootPath string) (string, error) {
	dir := filepath.Join(rootPath)
	fileName := filepath.Join(dir, "HEAD")
	val, err := os.ReadFile(fileName)
	
	 if err != nil {
        if os.IsNotExist(err) {
            return "", nil 
        }
        return "", err
    }

	return strings.TrimSpace(string(val)), nil
}

func SetHead(rootPath, hash string) error {
	dir := filepath.Join(rootPath)

	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	filename := filepath.Join(dir, "HEAD")

	return os.WriteFile(filename, []byte(hash), 0644)
}