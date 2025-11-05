package main

import "fmt"

var (
	version   = "dev"
	buildTime = "unknown"
)

func main() {
	fmt.Printf("Gateway\n")
	fmt.Printf("Version:    %s\n", version)
	fmt.Printf("Build Time: %s\n", buildTime)
}
