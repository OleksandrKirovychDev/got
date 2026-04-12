package main

import (
	"fmt"
	"os"

	"github.com/OleksandrKirovychDev/got/object"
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

	fmt.Printf("type: %s\n%s", objType, content)
}