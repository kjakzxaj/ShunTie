//go:build windows

package main

import "shuntie/internal/host"

func run(uiHTML string, iconBytes []byte) error {
	return host.Run(uiHTML, iconBytes)
}

func fatalError(title, msg string) {
	host.FatalError(title, msg)
}
