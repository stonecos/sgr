// Package horizontalbar shows examples of horizontal bars from package plot.
package main

import (
	"fmt"
	"time"

	"git.sr.ht/~rj/sgr"
	"git.sr.ht/~rj/sgr/plot"
)

func main() {
	f := sgr.NewFormatter()

	const v = 0.52

	fmt.Printf("Yellow:   [%30s] %3.0f%%\n",
		plot.HorizontalBar(f, v, sgr.BrightYellow), 100*v)

	fmt.Printf("Default:  [%30s] %3.0f%%\n",
		plot.HorizontalBar(f, v, sgr.Default), 100*v)

	fmt.Printf("No ANSI:  [%30s] %3.0f%%\n",
		plot.HorizontalBar(nil, v, sgr.BrightYellow), 100*v)

	fmt.Printf("\nProgress bar:\n")
	fmt.Printf("          [%30s] %3.0f%%",
		plot.HorizontalBar(nil, 0, sgr.BrightYellow), 0.0)
	for i := 0; i < 100; i++ {
		time.Sleep(10 * time.Millisecond)
		v := float64(i) * 0.01
		fmt.Printf("\r          [%30s] %3.0f%%",
			plot.HorizontalBar(f, v, sgr.BrightGreen), v*100)
	}
	fmt.Printf("\r          [%30s] Done\n",
		plot.HorizontalBar(f, 1, sgr.BrightGreen))
}
