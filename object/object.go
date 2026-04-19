package object

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"
)

type Object interface {
	Type() string
	Serialize() []byte
}

func Envelope(obj Object) []byte {
	data := obj.Serialize()
	header := fmt.Sprintf("%s %d\x00", obj.Type(), len(data))
	return append([]byte(header), data...)
}

func Hash(obj Object) string {
	sum := sha256.Sum256(Envelope(obj))
	return hex.EncodeToString(sum[:])
}

func ParseEnvelope(data []byte) (objType string, content []byte, err error) {
	before, after, ok := bytes.Cut(data, []byte{0})

	if !ok {
		return "", nil, fmt.Errorf("invalid object: no header found")
	}

	header := string(before)
	content = after

	parts := strings.SplitN(header, " ", 2)

	if len(parts) != 2 {
		return "", nil, fmt.Errorf("invalid object header %s", header)
	}

	return parts[0], content, nil
}

func ParseTree(data []byte) (*Tree, error) {
	lines := bytes.Split(data, []byte{'\n'})
	entries := make([]TreeEntry, 0, len(lines))

	for _, line := range lines {
		if len(line) == 0 {
			continue
		}

		parts := bytes.SplitN(line, []byte{0}, 3)

		if len(parts) != 3 {
			return nil, fmt.Errorf("invalid tree entry: %s", line)
		}

		entries = append(entries, TreeEntry{
			Mode: string(parts[0]),
			Hash: string(parts[1]),
			Name: string(parts[2]),
		})
	}

	return &Tree{Entries: entries}, nil
}

func ParseCommit(data []byte) (*Commit, error) {
	headerPart, message, ok := bytes.Cut(data, []byte("\n\n"))

	if !ok {
		return nil, fmt.Errorf("invalid commit: no header/message separator")
	}

	commit := &Commit{Message: string(message)}

	for _, line := range bytes.Split(headerPart, []byte("\n")) {
		if len(line) == 0 {
			continue
		}

		key, value, ok := bytes.Cut(line, []byte{' '})

		if !ok {
			return nil, fmt.Errorf("invalid commit header %s", line)
		}

		switch string(key) {
		case "tree":
			commit.TreeHash = string(value)
		case "parent":
			commit.ParentHash = string(value)
		case "author":
			commit.Author = string(value)
		case "timestamp":
			timestamp, err := strconv.ParseInt(string(value), 10, 64)

			if err != nil {
				return nil, fmt.Errorf("invalid timestamp %s", value)
			}

			commit.Timestamp = timestamp
		default:
			return nil, fmt.Errorf("unknown header %s", key)
		}
	}

	if commit.TreeHash == "" {
		return nil, fmt.Errorf("missing tree")
	}

	return commit, nil
}
