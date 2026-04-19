package commands

import (
	"fmt"

	"github.com/OleksandrKirovychDev/got/ref"
	"github.com/OleksandrKirovychDev/got/workspace"
)

func Checkout(args []string) (string, error) {
	if len(args) < 3 {
		return "", fmt.Errorf("usage: got checkout <commit-hash>")
	}

	hash := args[2]

	commit, err := readCommit(hash)

	if err != nil {
		return "", fmt.Errorf("checkout: %w", err)
	}

	if err := workspace.RestoreTree(".", ObjectsDir, commit.TreeHash); err != nil {
		return "", fmt.Errorf("checkout: %w", err)
	}

	if err := ref.SetHead(GotDir, hash); err != nil {
		return "", fmt.Errorf("checkout: %w", err)
	}

	short := hash

	if len(short) > 12 {
		short = short[:12]
	}

	return fmt.Sprintf("HEAD now at %s", short), nil
}
