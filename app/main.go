package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

var builtins = map[string]bool{
	"exit": true,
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

		if !builtins[command] {
			fmt.Printf("%s: command not found\n", command)
		}

		switch command {
		case "exit":
			os.Exit(0)
		}

		if err := scanner.Err(); err != nil {
			fmt.Println("Error reading input: ", err)
		}
	}

}
