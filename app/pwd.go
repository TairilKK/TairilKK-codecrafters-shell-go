package main

import (
	"fmt"
	"os"
)

func Pwd(_ string) {
	dir, err := os.Getwd()

	if err != nil {
		return
	}

	fmt.Println(dir)
}
