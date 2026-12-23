package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

func main() {
	action := "encrypt"
	if len(os.Args) > 1 {
		action = os.Args[1]
	}

	var file, key string

	switch action {
	case "encrypt":
		file = "notes.txt"
		if len(os.Args) > 2 {
			file = os.Args[2]
		}
		key = filepath.Join("keys", "bob_public.key")
		fmt.Printf("encrypting %s...\n", file)

	case "decrypt":
		file = "notes.txt.pqc"
		if len(os.Args) > 2 {
			file = os.Args[2]
		}
		key = filepath.Join("keys", "bob_private.key")
		fmt.Printf("decrypting %s...\n", file)

	default:
		fmt.Fprintf(os.Stderr, "Usage: %s {encrypt|decrypt} [file]\n", os.Args[0])
		os.Exit(1)
	}

	
	cmd := exec.Command("go", "run", "./cmd/pqc-bridge", action, file, key)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin

	if err := cmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}