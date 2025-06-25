package main

import (
	"os"
	"time"

	LOG "github.apps.gevernova.net/GS-ST-INNER-SOURCE/csp-golang-app-template/cmd/apptemplate/customLogger"
)

// Get the custom logger to record logs (singleton instance): JSON Logger by default
var customLog = LOG.GetCustomSlogger(os.Stdout)

// ////////////////////////////////////////////////////////////////////
//
//	Implementation of main() function for CSP application
//
// ////////////////////////////////////////////////////////////////////
func main() {

	customLog.PrintLogMsg(LOG.InfoLevel, "CSP application starts")

	// Initialize FSM
	customLog.PrintLogMsg(LOG.InfoLevel, "Init FSM")
	initFsm()
	customLog.PrintLogMsg(LOG.InfoLevel, "Start FSM")
	go startApp()

	// Check if FSM ends...
	for {
		time.Sleep(5000 * time.Millisecond)
		if fsmPtr.Current() == "Final" {
			customLog.PrintLogMsg(LOG.DebugLevel, "FSM Final state")
			break
		}
	}
	customLog.PrintLogMsg(LOG.InfoLevel, "CSP application ends")
	os.Exit(1)
}
