package commands

import (
	"fmt"
	"os"
)

func InitRepo() error {
	dirs := []string{GotDir, ObjectsDir, RefsDir}

	for _, dir := range dirs {
		if err := os.Mkdir(dir, 0755); err != nil && !os.IsExist(err) {
			return fmt.Errorf("error creating %s: %v", dir, err)
		}
	}
	return nil
}
