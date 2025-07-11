package main

import (
	"context"
	"testing"
	"time"

	"github.com/looplab/fsm"
)

func TestStartApp(t *testing.T) {
	initFsm()
	go startApp()

	time.Sleep(1 * time.Second) // Allow some time for the goroutine to run

	if fsmPtr.Current() == "Initial" {
		t.Fatalf("Expected state to be different 'Initial', got %s", fsmPtr.Current())
	}
}

func TestEventChange(t *testing.T) {
	initFsm()
	eventChange("initApp")

	if newEvent != "initApp" {
		t.Fatalf("Expected newEvent to be 'initApp', got %s", newEvent)
	}
}

func TestExitFsmSignal(t *testing.T) {
	exitFsmSignal()

	if !exitFSM {
		t.Fatalf("Expected exitFSM to be true")
	}
}

func TestGetCurrentState(t *testing.T) {
	initFsm()
	GetCurrentState()

	if fsmPtr.Current() != "Initial" {
		t.Fatalf("Expected state to be 'Initial', got %s", fsmPtr.Current())
	}
}

func TestCheckRedisConnection(t *testing.T) {
	// This test requires setting up a mock Redis service
}

func TestLeaveState(t *testing.T) {
	initFsm()
	event := &fsm.Event{FSM: fsmPtr}

	leave_state(context.Background(), event)
}

func TestEnterState(t *testing.T) {
	initFsm()
	event := &fsm.Event{FSM: fsmPtr}

	enter_state(context.Background(), event)
}

func TestInitApp(t *testing.T) {
	initFsm()
	// Need mock clients to test
	//	event := &fsm.Event{FSM: fsmPtr}
	//	initApp(context.Background(), event)
}

func TestInitIO(t *testing.T) {
	initFsm()
	event := &fsm.Event{FSM: fsmPtr}

	initIO(context.Background(), event)
}

func TestSettingsActivation(t *testing.T) {
	initFsm()
	event := &fsm.Event{FSM: fsmPtr}

	settingsActivation(context.Background(), event)
}

func TestSettingsActivationFail(t *testing.T) {
	initFsm()
	event := &fsm.Event{FSM: fsmPtr}

	settingsActivationFail(context.Background(), event)
}

func TestSettingsChange(t *testing.T) {
	initFsm()
	event := &fsm.Event{FSM: fsmPtr}

	settingsChange(context.Background(), event)
}

func TestExecCore(t *testing.T) {
	initFsm()
	// Need mock clients to test
	//	event := &fsm.Event{FSM: fsmPtr}

	//	execCore(context.Background(), event)
}

func TestCoreRecovery(t *testing.T) {
	initFsm()
	event := &fsm.Event{FSM: fsmPtr}

	coreRecovery(context.Background(), event)
}

func TestWaitForCoreRecovery(t *testing.T) {
	initFsm()
	event := &fsm.Event{FSM: fsmPtr}

	waitForCoreRecovery(context.Background(), event)
}

func TestAppTermination(t *testing.T) {
	initFsm()
	event := &fsm.Event{FSM: fsmPtr}

	appTermination(context.Background(), event)
}

func TestFinal(t *testing.T) {
	initFsm()
	event := &fsm.Event{FSM: fsmPtr}

	final(context.Background(), event)
}
