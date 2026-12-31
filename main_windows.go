//go:build windows

package main

import "os"

func main() {
	autoConnect := false
	for _, arg := range os.Args[1:] {
		if arg == "--connect" || arg == "-connect" {
			autoConnect = true
		}
	}
	RunApp(autoConnect)
}
