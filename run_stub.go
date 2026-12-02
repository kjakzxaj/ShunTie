//go:build !windows

package main

import (
	"fmt"
	"os"
)

func run(uiHTML string, iconBytes []byte) error {
	_ = uiHTML
	_ = iconBytes
	return fmt.Errorf("瞬贴是 Windows 应用程序，请运行交叉编译得到的 ShunTie.exe")
}

func fatalError(title, msg string) {
	fmt.Fprintf(os.Stderr, "%s: %s\n", title, msg)
}
