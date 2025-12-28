package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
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

	if !try_run_program(command, args) {
		fmt.Println(command + ": command not found")
	}
}

func try_run_program(command string, args string) bool {
	parts := strings.Split(args, " ")
	cmd := exec.Command(command, parts...)
	output, error := cmd.CombinedOutput()
	if error != nil {
		return false
	}

	fmt.Print(string(output))
	return true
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
		return
	}

	path, found := is_executable(args)
	if found {
		fmt.Println(args + " is " + path)
		return
	}

	fmt.Println(args + ": not found")
}

const PATH_SEPARATOR = ":"

func is_executable(command string) (string, bool) {
	paths := strings.Split(os.Getenv("PATH"), PATH_SEPARATOR)

	for i := range len(paths) {
		path := paths[i]

		entries, error := os.ReadDir(path)
		if error != nil {
			continue
		}

		for j := range len(entries) {
			entry := entries[j]
			if entry.IsDir() {
				continue
			}

			file_info, error := entry.Info()

			if error != nil {
				continue
			}

			if file_info.Name() == command {
				mode := file_info.Mode()
				perm := mode.Perm()

				if perm&0111 != 0 {
					return path + "/" + command, true
				}
			}

		}

	}

	return "", false
}
