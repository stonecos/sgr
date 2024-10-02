// Package simple shows the simple text formatting options.
package main

import (
	"fmt"

	"git.sr.ht/~rj/sgr"
)

func main() {
	f := sgr.NewFormatter()

	fmt.Printf("--> %-20s <--\n", "Hello, world!")
	fmt.Printf("--> %-20s <--\n", f.Bold("Hello, world!"))
	fmt.Printf("--> %-20s <--\n", f.Dim("Hello, world!"))
	fmt.Printf("--> %-20s <--\n", f.Italic("Hello, world!"))
	fmt.Printf("--> %-20s <--\n", f.Red("Hello, world!"))
	fmt.Printf("--> %-20s <--\n", f.Green("Hello, world!"))
}
