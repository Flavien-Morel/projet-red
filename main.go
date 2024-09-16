package main

import (
	"fmt"
)

func main() {
	colored := fmt.Sprintf("\x1b[%dm%s\x1b[0m", 34, "Hello")
	fmt.Println(colored)
}
