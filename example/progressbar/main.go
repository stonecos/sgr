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

	fmt.Printf("Progress bar:\n")
	fmt.Printf("\t[%30s] %3.0f%%",
		plot.ProgressBar(f, 0, sgr.BrightGreen, sgr.Default), 0.0)
	for i := 0; i < 100; i++ {
		time.Sleep(10 * time.Millisecond)
		v := float64(i) * 0.01
		fmt.Printf("\r\t[%30s] %3.0f%%",
			plot.ProgressBar(f, v, sgr.BrightGreen, sgr.Default), v*100)
	}
	fmt.Printf("\r\t[%30s] Done\n",
		plot.ProgressBar(f, 1, sgr.BrightGreen, sgr.Default))
}
