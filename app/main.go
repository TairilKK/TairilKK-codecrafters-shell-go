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
	commands["echo"] = echo
	commands["type"] = type_command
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
	command, args, found := strings.Cut(inp, " ")
	if !found {
		command = inp
		args = ""
	}

	cmd, error := commands[command]
	if error {
		cmd(args)
		return
	}
	fmt.Println(command + ": command not found")
}

func exit(_ string) {
	os.Exit(0)
}

func echo(args string) {
	fmt.Println(args)
}

func type_command(args string) {
	_, found := commands[args]
	if found {
		fmt.Println(args + " is a shell builtin")
	} else {
		fmt.Println(args + ": not found")
	}
}
