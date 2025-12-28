package main

import (
	"fmt"
	"os"
	"strings"
)

const homeDirCharacter = "~"

func Cd(inp string) {
	if inp[0] == homeDirCharacter[0] {
		home := os.Getenv("HOME")
		inp = strings.Replace(inp, homeDirCharacter, home, 1)
	}

	if err := os.Chdir(inp); err != nil {
		fmt.Println("cd: " + inp + ": No such file or directory")
	}
}
