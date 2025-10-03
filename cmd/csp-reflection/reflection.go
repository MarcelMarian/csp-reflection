package main

import (
	fmt "fmt"
	"os"
	"os/signal"
	"strconv"
	sync "sync"
	"syscall"
	"time"
)

var exitFSM bool = false
var mutexexitFSM sync.Mutex

func exitFsmSignal() {
	mutexexitFSM.Lock()
	exitFSM = true
	mutexexitFSM.Unlock()
}

// System signal handle
func initSignalHandle() {
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-c
		// Run Cleanup
		fmt.Printf("Get exit signal, exit now\n")

		exitFsmSignal()

		// Just in case FSM is blocked, wait 10 seconds and exit
		time.Sleep(10 * time.Second)
		os.Exit(1)
	}()
}

// ///////////////////////////////
// App usage help
// ///////////////////////////////
func help() {
	fmt.Println("********************")
	fmt.Println("csp-reflection usage: ")
	fmt.Println("./csp-reflection srv|cli")
}

func main() {
	// Initialize Handle system exit signal
	initSignalHandle()

	// Get command line arguments without the program name
	argWithoutProg := os.Args[1:]

	if len(argWithoutProg) < 1 {
		fmt.Println("No input for main()! ")
		help()
		return
	}

	fmt.Println("csp-reflection starts. Arg is: ", argWithoutProg[1])

	switch argWithoutProg[1] {
	case "srv":
		if len(argWithoutProg) < 1 {
			fmt.Println("No port provided for server!")
			help()
			return
		}
		fmt.Println("Starting Reflection Server...")
		port, err := strconv.Atoi(argWithoutProg[2])
		if err != nil {
			fmt.Printf("Invalid port: %s\n", argWithoutProg[2])
			help()
			return
		}
		server(port)
	case "cli":
		fmt.Println("Starting Reflection Gateway/Client...")
		gateway()
	default:
		fmt.Printf("Invalid input for main(): %s\n", argWithoutProg[0])
		help()
		return
	}
	fmt.Println("csp-reflection finished.")
	return
}
