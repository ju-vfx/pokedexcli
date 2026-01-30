package main

import (
	"fmt"
	"bufio"
	"os"
)

type config struct {
	Next		string
	Previous 	string
}

func main() {
	conf := &config{}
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
			cmd.callback(conf)
		}
		
	}
}