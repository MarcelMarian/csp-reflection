package main

import (
	"context"
	"os"
	"sync"
	"time"

	"github.com/looplab/fsm"

	LOG "github.apps.gevernova.net/GS-ST-INNER-SOURCE/csp-golang-app-template/cmd/apptemplate/customLogger"
)

// Get the custom logger to record logs (singleton instance): JSON Logger by default
var customLog = LOG.GetCustomSlogger(os.Stdout)

var maxTimeForCheckConnections = 5 // In seconds
var settingsActivationRetries int32

var newEvent string = ""
var msgSettingChange = make(chan string)
var exitFSM bool = false
var mutexexitFSM sync.Mutex

//////////////////////////////////////////////////////////////////////
// 	Implementation of FSM auxiliary functions for Csp Adapter
//////////////////////////////////////////////////////////////////////

func startApp() {
	// Init variable
	newEvent = "initApp"

	// Process events
	for {
		err := fsmPtr.Event(context.Background(), newEvent)
		if err != nil {
			if fsmPtr.Current() == "AppTermination" {
				newEvent = "final"
			} else {
				customLog.PrintLogf(LOG.ErrLevel, "fsm error: %v", err)
			}
		}
		if newEvent == "" {
			break // Exit from the for loop
		}
	}
	customLog.PrintLogMsg(LOG.InfoLevel, "startApp routine finish")
}

func eventChange(event string) {
	// Update the next event to process
	mutexexitFSM.Lock()
	if exitFSM {
		event = "appTermination"
		exitFSM = false
	}
	mutexexitFSM.Unlock()

	if newEvent != "final" {
		newEvent = event
	}
}

func exitFsmSignal() {
	mutexexitFSM.Lock()
	exitFSM = true
	mutexexitFSM.Unlock()
}

func GetCurrentState() {
	customLog.PrintLogf(LOG.InfoLevel, "Current state is %s", fsmPtr.Current())
}

//////////////////////////////////////////////////////////////////////
// 	Implementation of FSM callbacks for Csp Adapter
//////////////////////////////////////////////////////////////////////

func leave_state(_ context.Context, e *fsm.Event) {
	customLog.PrintLogf(LOG.InfoLevel, "FSM from state %s", e.FSM.Current())
}

func enter_state(_ context.Context, e *fsm.Event) {
	customLog.PrintLogf(LOG.InfoLevel, "FSM to state %s", e.FSM.Current())
}

func initApp(_ context.Context, e *fsm.Event) {

	eventChange("initIO")
}

func initIO(_ context.Context, e *fsm.Event) {

	// Set to 0 the number of retries to get the gRPC server started
	settingsActivationRetries = 0

	eventChange("settingsActivation")
}

func settingsActivation(_ context.Context, e *fsm.Event) {

	eventChange("execCore")
}

func settingsActivationFail(_ context.Context, e *fsm.Event) {

	// Sleep
	time.Sleep(5 * time.Second)

	eventChange("settingsActivation")
}

func settingsChange(_ context.Context, e *fsm.Event) {

	eventChange("initIO")
}

func execCore(_ context.Context, e *fsm.Event) {

	var event_type string = ""
	var timeForCheckConnections = 0

	for {
		timeForCheckConnections++
		if timeForCheckConnections >= maxTimeForCheckConnections {
			timeForCheckConnections = 0

		}

		// Check settings change message from the routine adapterCommandManager()
		select {
		case msg := <-msgSettingChange:
			if msg == "settingsChange" {
				customLog.PrintLogf(LOG.InfoLevel, "Message received is %s", msg)
				event_type = "settingsChange"
			}

		default: // Non-blocking channel operation
		}
		if event_type == "settingsChange" {
			break
		}

		// Sleep
		time.Sleep(time.Second)
	}
	eventChange(event_type)
}

func coreRecovery(_ context.Context, e *fsm.Event) {

	// Report error
	customLog.PrintLogMsg(LOG.WarnLevel, "Core execution fails")
	// Sleep
	time.Sleep(5 * time.Second)

	eventChange("waitForCoreRecovery")
}

func waitForCoreRecovery(_ context.Context, e *fsm.Event) {

	eventChange("appTermination")
}

func appTermination(_ context.Context, e *fsm.Event) {

	eventChange("final")
}

func final(_ context.Context, e *fsm.Event) {

	newEvent = ""
}

// ////////////////////////////////////////////////////////////////////
//
//	Implementation of main() function for Csp application
//
// ////////////////////////////////////////////////////////////////////
func main() {

	customLog.PrintLogMsg(LOG.InfoLevel, "CSP application template starts")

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
	customLog.PrintLogMsg(LOG.InfoLevel, "CSP application template ends")
	os.Exit(1)
}
