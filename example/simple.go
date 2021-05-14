package main

import (
	"fmt"
	"os"

	"git.sr.ht/~rj/sgr"
)

func main() {
	f := sgr.NewFormatter(os.Stdout)

	fmt.Printf("--> %-20s <--\n", "Hello, world!")
	fmt.Printf("--> %-20s <--\n", f.Bold("Hello, world!"))
	fmt.Printf("--> %-20s <--\n", f.Dim("Hello, world!"))
	fmt.Printf("--> %-20s <--\n", f.Red("Hello, world!"))
	fmt.Printf("--> %-20s <--\n", f.Green("Hello, world!"))
}
