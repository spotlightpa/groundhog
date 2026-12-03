package main

import (
	"os"

	"github.com/spotlightpa/groundhog/internal/groundhogapp"
)

func main() {
	os.Exit(groundhogapp.CLI(os.Args[1:]))
}
