package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

var builtins = map[string]bool{
	"exit": true,
	"echo": true,
	"type": true,
}

// findExecutable searches each directory in PATH for an executable file
// named `name`. It returns the full path and true if found.

func findExecutable(name string) (string, bool) {
	for _, dir := range filepath.SplitList(os.Getenv("PATH")) {
		fullPath := filepath.Join(dir, name)

		info, err := os.Stat(fullPath)
		if err != nil {
			continue // file doesn't exist (or can't be read): try next dir
		}

		if info.Mode().IsRegular() && info.Mode().Perm()&0111 != 0 {
			return fullPath, true // exists and has an execute bit set
		}
		// exists but not executable: fall through to next dir
	}
	return "", false
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("$ ")
		if !scanner.Scan() {
			fmt.Println() // EOF (Ctrl+D): move to a fresh line before exiting
			return
		}

		parts := strings.Fields(scanner.Text()) // split on whitespace
		if len(parts) == 0 {
			continue // empty line: just show the prompt again
		}
		command := parts[0]
		args := parts[1:]

		if !builtins[command] {
			fmt.Printf("%s: command not found\n", command)
		}

		switch command {
		case "exit":
			os.Exit(0)
		case "echo":
			fmt.Println(strings.Join(args, " "))
		case "type":
			for _, name := range args {
				if builtins[name] {
					fmt.Printf("%s is a shell builtin\n", name)
				} else if path, ok := findExecutable(name); ok {
					fmt.Printf("%s is %s\n", name, path)
				} else {
					fmt.Printf("%s: not found\n", name)
				}
			}
		}

		if err := scanner.Err(); err != nil {
			fmt.Println("Error reading input: ", err)
		}
	}

}
