package main

import (
	"fmt"
	"os"
)

func render(args []string) string {
	if len(args) == 1 {
		return args[0] + "\n"
	}
	return ""
}

func main() {
	fmt.Print(render(os.Args[1:]))
}
