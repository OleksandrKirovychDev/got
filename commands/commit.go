package commands

import (
	"fmt"
	"os"
	"time"

	"github.com/OleksandrKirovychDev/got/object"
	"github.com/OleksandrKirovychDev/got/ref"
	"github.com/OleksandrKirovychDev/got/store"
)

func Commit(args []string) (string, error) {
	msg := ""

	for i, arg := range args {
		if arg == "-m" && i+1 < len(args) {
			msg = args[i+1]
		}
	}

	if msg == "" {
		return "", fmt.Errorf("usage: got commit -m <message>")
	}

	treeHash, err := WriteTree()

	if err != nil {
		return "", fmt.Errorf("commit: %w", err)
	}

	parentHash, err := ref.GetHead(GotDir)

	if err != nil {
		return "", fmt.Errorf("commit: %w", err)
	}

	author := os.Getenv("GOT_AUTHOR")

	if author == "" {
		author = "anonymous"
	}

	commit := &object.Commit{
		TreeHash:   treeHash,
		ParentHash: parentHash,
		Author:     author,
		Timestamp:  time.Now().Unix(),
		Message:    msg,
	}

	commitHash := object.Hash(commit)

	if err := store.Write(ObjectsDir, commitHash, object.Envelope(commit)); err != nil {
		return "", fmt.Errorf("commit: %w", err)
	}

	if err := ref.SetHead(GotDir, commitHash); err != nil {
		return "", fmt.Errorf("commit: %w", err)
	}

	return commitHash, nil
}
