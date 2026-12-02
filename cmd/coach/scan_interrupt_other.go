//go:build !unix

package main

import "os"

func endBySignal(os.Signal) { os.Exit(130) }
