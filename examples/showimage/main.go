// Package showimage is a small utility that will display images in the terminal.
//
// # Usage
//
//	showimage [files...]
package main

import (
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"os"

	"git.sr.ht/~rj/sgr"
	"git.sr.ht/~rj/sgr/termimage"
)

func main() {
	for _, v := range os.Args[1:] {
		err := draw(v)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: %s\n", err)
			os.Exit(1)
		}
	}
}

func draw(path string) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()

	src, _, err := image.Decode(file)
	if err != nil {
		return err
	}

	f := sgr.NewFormatter()
	return termimage.DrawImage(os.Stdout, f, src)
}
