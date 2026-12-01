package main

import (
	"os"

	"github.com/hunterdw0007/envsetup/internal/setup"
)

var version string

func main() {
	os.Exit(setup.Main(os.Args[1:], version))
}
