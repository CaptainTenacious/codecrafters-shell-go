package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

var builtins = map[string]bool{
	"exit": true,
	"echo": true,
	"type": true,
	"pwd":  true,
	"cd":   true,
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

func runExternal(path, name string, args []string) {
	cmd := exec.Command(path, args...)
	cmd.Args[0] = name // argv[0] = what the user typed, not the full path

	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	cmd.Run() // waits for the program to finish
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
		case "pwd":
			dir, err := os.Getwd()
			if err != nil {
				fmt.Fprintln(os.Stderr, "pwd:", err)
				continue
			}
			fmt.Println(dir)
		case "cd":
			if len(args) == 0 {
				continue
			}
			target := args[0]
			if target == "~" {
				target = os.Getenv("HOME")
			}
			if err := os.Chdir(target); err != nil {
				fmt.Printf("cd: %s: No such file or directory\n", target)
			}
		default:
			if path, ok := findExecutable(command); ok {
				runExternal(path, command, args)
			} else {
				fmt.Printf("%s: command not found\n", command)
			}
		}

		if err := scanner.Err(); err != nil {
			fmt.Println("Error reading input: ", err)
		}
	}

}
