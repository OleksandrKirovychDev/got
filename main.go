package main

import (
	"fmt"
	"os"

	"github.com/OleksandrKirovychDev/got/commands"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("usage: got <command> [args]")
		os.Exit(1)
	}

	command := os.Args[1]
	switch command {
	case "init":
		err := commands.InitRepo()
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
	case "hash-object":
		hash, err := commands.HashObject(os.Args)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
		fmt.Println(hash)
	case "cat-object":
		result, err := commands.CatObject(os.Args)

		if err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
		fmt.Println(result)
	case "write-tree":
		treeHash, err := commands.WriteTree()
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
		fmt.Println(treeHash)
	case "cat-tree":
		result, err := commands.CatTree(os.Args)

		if err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
		fmt.Print(result)
	case "commit":
		hash, err := commands.Commit(os.Args)

		if err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("committed as: %s\n", hash)
	case "log":
		result, err := commands.Log()

		if err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
		fmt.Print(result)
	case "checkout":
		result, err := commands.Checkout(os.Args)

		if err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
		fmt.Println(result)
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n", command)
		os.Exit(1)
	}
}
