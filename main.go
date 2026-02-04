package main

import (
	"fmt"
	"os"

	"mikrossg/internal/builder"
	"mikrossg/internal/server"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("usage: mikrossg [build|serve]")
		return
	}

	switch os.Args[1] {
	case "build":
		builder.Build(false)
	case "serve":
		server.Serve()
	default:
		fmt.Println("unknown command")
	}
}
