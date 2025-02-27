package main

import (
	"github.com/looplab/fsm"
)

var fsmPtr *fsm.FSM

func initFsm() {
    //FSM data struct
    fsmPtr = fsm.NewFSM(
        "Initial",
        fsm.Events{
            {Name: "initApp",               Src: []string{"Initial"},                                   Dst: "AppInit"},
            {Name: "initIO",                Src: []string{"AppInit", "SettingsChange"},                 Dst: "IoInit"},
            {Name: "settingsActivation",    Src: []string{"IoInit", "SettingsActivationRecovery"},      Dst: "SettingsActivation"},
            {Name: "appTermination",        Src: []string{"IoInit", "SettingsActivationRecovery",
                                                          "CoreExecution", "WaitForCoreRecovery",
                                                          "AppInit", "SettingsActivation",
                                                          "SettingsChange", "CoreRecovery"},            Dst: "AppTermination"},
            {Name: "settingsActivationFail",Src: []string{"SettingsActivation"},                        Dst: "SettingsActivationRecovery"},
            {Name: "execCore",              Src: []string{"SettingsActivation", "WaitForCoreRecovery"}, Dst: "CoreExecution"},
            {Name: "settingsChange",        Src: []string{"CoreExecution"},                             Dst: "SettingsChange"},
            {Name: "coreRecovery",          Src: []string{"CoreExecution"},                             Dst: "CoreRecovery"},
            {Name: "waitForCoreRecovery",   Src: []string{"CoreRecovery"},                              Dst: "WaitForCoreRecovery"},
            {Name: "final",                 Src: []string{"AppTermination"},                            Dst: "Final"},
        },
        fsm.Callbacks{
            "initApp":                  initApp,
            "initIO":                   initIO,
            "settingsActivation":       settingsActivation,
            "settingsActivationFail":   settingsActivationFail,
            "settingsChange":           settingsChange,
            "execCore":                 execCore,
            "coreRecovery":             coreRecovery,
            "waitForCoreRecovery":      waitForCoreRecovery,
            "appTermination":           appTermination,
            "final":                    final,
            "leave_state":              leave_state,
            "enter_state":              enter_state,
        },
    )
}

