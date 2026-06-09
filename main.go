package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: catchy <your name>")
		os.Exit(1)
	}

	name := os.Args[1]
	fmt.Printf("Hello, %s!", name)
}
