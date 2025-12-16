package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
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
	fmt.Println(inp + ": command not found")
}
