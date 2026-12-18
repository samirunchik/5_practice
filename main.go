package main

import (
	"flag"
	"fmt"
	"os"
	"runtime"
	"time"
)

var Version = "0.1.0"

func main() {
	versionFlag := flag.Bool("version", false, "Print version")
	flag.Parse()

	if *versionFlag {
		fmt.Printf("syspulse %s\n", Version)
		os.Exit(0)
	}

	hostname, _ := os.Hostname()
	fmt.Printf("=== syspulse %s ===\n", Version)
	fmt.Printf("Hostname: %s\n", hostname)
	fmt.Printf("OS/Arch: %s/%s\n", runtime.GOOS, runtime.GOARCH)
	fmt.Printf("CPUs: %d\n", runtime.NumCPU())
	fmt.Printf("Time: %s\n", time.Now().Format(time.RFC3339))
}
