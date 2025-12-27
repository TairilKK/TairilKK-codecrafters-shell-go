package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

var commands = make(map[string]func(string))

func register_commands() {
	commands["exit"] = exit
}

func main() {
	register_commands()
	reader := bufio.NewReader(os.Stdin)

	for {
		inp := read(reader)
		eval(inp)
	}
}

func read(reader *bufio.Reader) string {
	fmt.Print("$ ")

	line, _ := reader.ReadString('\n')
	line = strings.Trim(line, "\n")

	return line
}

func eval(inp string) {
	cmd, error := commands[inp]
	if error {
		cmd(inp)
		return
	}
	fmt.Println(inp + ": command not found")
}

func exit(_ string) {
	os.Exit(0)
}
