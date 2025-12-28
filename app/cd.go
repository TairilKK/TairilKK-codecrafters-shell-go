package main

import (
	"fmt"
	"os"
)

func Cd(inp string) {
	if err := os.Chdir(inp); err != nil {
		fmt.Println("cd: " + inp + ": No such file or directory")
	}
}
