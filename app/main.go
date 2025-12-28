package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

func main() {
	RegisterCommands()
	reader := bufio.NewReader(os.Stdin)

	for {
		inp, err := read(reader)
		if err != nil {
			return
		}
		eval(inp)
	}
}

func read(reader *bufio.Reader) (string, error) {
	fmt.Print("$ ")
	line, err := reader.ReadString('\n')
	return strings.TrimSpace(line), err
}

func eval(inp string) {
	command, args, found := strings.Cut(inp, " ")
	if !found {
		command = inp
		args = ""
	}

	cmd, ok := Builtins[command]
	if ok {
		cmd(args)
		return
	}

	if !runExternal(command, args) {
		fmt.Println(command + ": command not found")
	}
}

func runExternal(command string, args string) bool {
	parts := strings.Split(args, " ")
	cmd := exec.Command(command, parts...)
	output, error := cmd.CombinedOutput()
	if error != nil {
		return false
	}

	fmt.Print(string(output))
	return true
}
