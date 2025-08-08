package main

import (
	"archive/zip"
	"fmt"
	"path/filepath"

	LOG "github.apps.gevernova.net/GS-ST-INNER-SOURCE/csp-application/cmd/cspapplication/customLogger"
)

type CustomCallbacks struct{}

// ////////////////////////////////////////////////////////////////////////////////////
//
//	Application specific implementation of ALL callbacks defined in defaultCallbacks.go
//
// ////////////////////////////////////////////////////////////////////////////////////

//////// FSM Callbacks ////////

func (c CustomCallbacks) OnInitApp(configAppDataPtr *AppConfig) {
	customLog.PrintLogMsg(LOG.DebugLevel, "AppInit state: Application specific actions to do")
	// TODO: Add application specific actions to do in the AppInit state
}

func (c CustomCallbacks) OnInitIO() error {
	customLog.PrintLogMsg(LOG.DebugLevel, "IoInit state: Application specific actions to do")
	// TODO: Add application specific actions to do in the IoInit state

	return nil
}

func (c CustomCallbacks) OnSettingsActivation() {
	customLog.PrintLogMsg(LOG.DebugLevel, "SettingsActivation state: Application specific actions to do")
	// TODO: Add application specific actions to do in the SettingsActivation state
}

func (c CustomCallbacks) OnSettingsActivationFail() {
	customLog.PrintLogMsg(LOG.DebugLevel, "SettingsActivationRecovery state: Application specific actions to do")
	// TODO: Add application specific actions to do in the SettingsActivationRecovery state
}

func (c CustomCallbacks) OnSettingsChange(configAppDataPtr *AppConfig) {
	customLog.PrintLogMsg(LOG.DebugLevel, "SettingsChange state: Application specific actions to do")
	// TODO: Add application specific actions to do in the SettingsChange state
}

func (c CustomCallbacks) OnExecCore() error {
	//customLog.PrintLogMsg(LOG.DebugLevel, "CoreExecution state: Application specific actions to do")
	// TODO: Add application specific actions to do in the CoreExecution state

	return nil
}

func (c CustomCallbacks) OnCoreRecovery() {
	customLog.PrintLogMsg(LOG.DebugLevel, "CoreRecovery state: Application specific actions to do")
	// TODO: Add application specific actions to do in the CoreRecovery state
}

func (c CustomCallbacks) OnWaitForCoreRecovery() error {
	customLog.PrintLogMsg(LOG.DebugLevel, "WaitForCoreRecovery state: Application specific actions to do")
	// TODO: Add application specific actions to do in the WaitForCoreRecovery state

	return nil
}

func (c CustomCallbacks) OnAppTermination() {
	customLog.PrintLogMsg(LOG.DebugLevel, "AppTermination state: Application specific actions to do")
	// TODO: Add application specific actions to do in the AppTermination state
}

//////// Application commands Callbacks ////////

func (c CustomCallbacks) OnApplicationCommand(ccommand, handler string, status_detailed_msg *string, parameters map[string]string) (bool, error) {
	customLog.PrintLogMsg(LOG.DebugLevel, "Specific application commands")
	// TODO: Add specific application command actions

	return false, nil
}

func (c CustomCallbacks) OnApplicationPackageCommand(packagePath, handler, packageType string, parameters map[string]string) (bool, error) {
	customLog.PrintLogMsg(LOG.DebugLevel, "Specific application package commands")
	// TODO: Add specific application package command actions

	return false, nil
}

func (c CustomCallbacks) OnFileValidation(cfgZipFileName *zip.ReadCloser, cfgFileName string) error {
	customLog.PrintLogMsg(LOG.DebugLevel, "Update Configuration commands: Application specific file validation")

	extension := filepath.Ext(cfgFileName)

	// TODO: Add application specific file validation for not json configuration files

	msg := fmt.Sprintf("File validation for extension %s is not implemented", extension)
	return fmt.Errorf("%s", msg)
}
