package main

import (
	"fmt"
	"os"
	"strings"
)

func TypeCommand(args string) {

	if _, ok := Builtins[args]; ok {
		fmt.Println(args + " is a shell builtin")
		return
	}

	if path, ok := findExecutable(args); ok {
		fmt.Println(args + " is " + path)
		return
	}

	fmt.Println(args + ": not found")
}

const pathSeparator = ":"
const executableMask = 0111

func findExecutable(command string) (string, bool) {
	paths := strings.Split(os.Getenv("PATH"), pathSeparator)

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

			fileInfo, error := entry.Info()

			if error != nil {
				continue
			}

			if fileInfo.Name() == command {
				mode := fileInfo.Mode()
				perm := mode.Perm()

				if perm&executableMask != 0 {
					return path + "/" + command, true
				}
			}

		}

	}

	return "", false
}
