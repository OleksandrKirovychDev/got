package commands

import (
	"fmt"
	"strings"
	"time"

	"github.com/OleksandrKirovychDev/got/object"
	"github.com/OleksandrKirovychDev/got/ref"
	"github.com/OleksandrKirovychDev/got/store"
)

func Log() (string, error) {
	hash, err := ref.GetHead(GotDir)

	if err != nil {
		return "", fmt.Errorf("log: %w", err)
	}

	if hash == "" {
		return "no commits yet\n", nil
	}

	var out strings.Builder
	first := true

	for hash != "" {
		commit, err := readCommit(hash)

		if err != nil {
			return "", fmt.Errorf("log: %w", err)
		}

		if !first {
			out.WriteByte('\n')
		}
		first = false

		date := time.Unix(commit.Timestamp, 0).Format("2006-01-02 15:04:05")
		fmt.Fprintf(&out, "commit %s\n", hash)
		fmt.Fprintf(&out, "Author: %s\n", commit.Author)
		fmt.Fprintf(&out, "Date:   %s\n", date)
		out.WriteByte('\n')

		for line := range strings.SplitSeq(commit.Message, "\n") {
			fmt.Fprintf(&out, "    %s\n", line)
		}

		hash = commit.ParentHash
	}

	return out.String(), nil
}

func readCommit(hash string) (*object.Commit, error) {
	raw, err := store.Read(ObjectsDir, hash)

	if err != nil {
		return nil, err
	}

	objType, content, err := object.ParseEnvelope(raw)

	if err != nil {
		return nil, err
	}

	if objType != "commit" {
		return nil, fmt.Errorf("object %s is not a commit", hash)
	}

	return object.ParseCommit(content)
}
