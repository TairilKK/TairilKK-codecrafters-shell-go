package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	reader := bufio.NewReader(os.Stdin)

	fmt.Print("$ ")

	line, _ := reader.ReadString('\n')
	line = strings.Trim(line, "\n")

	fmt.Println(line + ": command not found")
}
