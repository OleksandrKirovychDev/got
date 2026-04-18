package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"github.com/OleksandrKirovychDev/got/object"
	"github.com/OleksandrKirovychDev/got/ref"
	"github.com/OleksandrKirovychDev/got/store"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("usage: got <command> [args]")
		os.Exit(1)
	}

	command := os.Args[1]

	switch command {
	case "init":
		initRepo()
	case "hash-object":
		if len(os.Args) < 3 {
			fmt.Fprintln(os.Stderr, "usage: got hash-object <file>")
			os.Exit(1)
		}
		hashObject(os.Args[2])
	case "cat-object":
		if len(os.Args) < 3 {
			fmt.Fprintln(os.Stderr, "usage: got cat-object <hash>")
			os.Exit(1)
		}
		catObject(os.Args[2])
	case "write-tree":
		writeTree()
	case "cat-tree":
		if len(os.Args) < 3 {
			fmt.Fprintln(os.Stderr, "usage: got cat-tree <hash>")
			os.Exit(1)
		}
		catTree(os.Args[2])
	case "commit":
		msg := ""
		for i, arg := range os.Args {
			if arg == "-m" && i + 1 < len(os.Args) {
				msg = os.Args[i + 1]
			}
		}

		if msg == "" {
			fmt.Fprintln(os.Stderr, "usage: got commit -m <message>")
			os.Exit(1)
		}
		commit(msg)
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n", command)
		os.Exit(1)
	}
}

func initRepo() {
	dirs := []string{".got", ".got/objects", ".got/refs"}

	for _, dir := range dirs {
		if err := os.Mkdir(dir, 0755); err != nil && !os.IsExist(err) {
			fmt.Fprintf(os.Stderr, "error creating %s: %v\n", dir, err)
			os.Exit(1)
		}
	}

	fmt.Printf("initialized got repository\n")
}

func hashObject(filePath string) {
	data, err := os.ReadFile(filePath)

	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	blob := &object.Blob{Data: data}
	hash := object.Hash(blob)

	err = store.Write(".got/objects", hash, object.Envelope(blob))

	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	fmt.Println(hash)
}

func catObject(hash string) {
	raw, err := store.Read(".got/objects", hash)

	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	objType, content, err := object.ParseEnvelope(raw)

	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	if objType != "blob" && objType != "commit" {
		fmt.Fprintf(os.Stderr, "error: object %s is not a blob or commit\n", hash)
		os.Exit(1)
	}

	fmt.Printf("type: %s\n%s", objType, content)
}

func writeTree() (string, error) {
	entries := []object.TreeEntry{}
	rootDir := "."

	err := filepath.WalkDir(rootDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if path == ".got" {
			return fs.SkipDir
		}

		if d.IsDir() {
			return nil
		}

		data, err := os.ReadFile(path)

		if err != nil {
			return err
		}

		blob := &object.Blob{Data: data}
		hash := object.Hash(blob)

		err = store.Write(".got/objects", hash, object.Envelope(blob))
		if err != nil {
			return err
		}

		entries = append(entries, object.TreeEntry{Hash: hash, Name: path, Mode: "blob"})

		return nil
	})

	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	tree := &object.Tree{Entries: entries}
	treeHash := object.Hash(tree)

	err = store.Write(".got/objects", treeHash, object.Envelope(tree))

	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	fmt.Println(treeHash)

	return treeHash, nil
}

func catTree(hash string) {
	raw, err := store.Read(".got/objects", hash)

	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	objType, content, err := object.ParseEnvelope(raw)

	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	if objType != "tree" {
		fmt.Fprintf(os.Stderr, "error: object %s is not a tree\n", hash)
		os.Exit(1)
	}

	parsedTree, err := object.ParseTree(content)

	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	for _, e := range parsedTree.Entries {
		fmt.Printf("%s %s %s\n", e.Mode, e.Hash, e.Name)
	}
}

func commit(message string) {
	treeHash, err := writeTree()

	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	parentHash, err := ref.GetHead(".got")

	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	author := os.Getenv("GOT_AUTHOR")

	if author == "" {
		author = "anonymous"
	}
	
	commit := &object.Commit{
		TreeHash: treeHash,
		ParentHash: parentHash,
		Author: author,
		Timestamp: time.Now().Unix(),
		Message: message,
	}

	commitHash := object.Hash(commit)

	if err := store.Write(".got/objects", commitHash, object.Envelope(commit)); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	if err := ref.SetHead(".got", commitHash); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("committed as %s\n", commitHash)
}