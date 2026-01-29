package main

import (
	"fmt"
	"bufio"
	"os"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	for ;; {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		text := scanner.Text()
		cleanText := cleanInput(text)
		cmd, ok := getCommands()[cleanText[0]]
		if !ok {
			fmt.Println("Unknown command")
		} else {
			cmd.callback()
		}
		
	}
}