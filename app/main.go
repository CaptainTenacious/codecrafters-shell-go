package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

var builtins = map[string]bool{
	"exit": true,
	"echo": true,
	"type": true,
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
				} else {
					fmt.Printf("%s, not found\n", name)
				}
			}
		}

		if err := scanner.Err(); err != nil {
			fmt.Println("Error reading input: ", err)
		}
	}

}
