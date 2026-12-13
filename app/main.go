package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("$ ")

		if !scanner.Scan() {
			fmt.Println() // EOF (Ctrl+D): move to a fresh line before exiting
			return
		}

		command := scanner.Text()
		fmt.Printf("%s: command not found\n", command)
	}

}
