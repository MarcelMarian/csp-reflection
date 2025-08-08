package main

import (
	"archive/zip"
	"fmt"
)

type DefaultCallbacks struct{}

// ////// FSM Callbacks ////////
func (d DefaultCallbacks) OnInitApp(configAppDataPtr *AppConfig)        {}
func (d DefaultCallbacks) OnInitIO() error                              { return nil }
func (d DefaultCallbacks) OnSettingsActivation()                        {}
func (d DefaultCallbacks) OnSettingsActivationFail()                    {}
func (d DefaultCallbacks) OnSettingsChange(configAppDataPtr *AppConfig) {}
func (d DefaultCallbacks) OnExecCore() error                            { return nil }
func (d DefaultCallbacks) OnCoreRecovery()                              {}
func (d DefaultCallbacks) OnWaitForCoreRecovery() error                 { return nil }
func (d DefaultCallbacks) OnAppTermination()                            {}

// ////// Application commands Callbacks ////////
func (d DefaultCallbacks) OnApplicationCommand(ccommand, handler string, status_detailed_msg *string, parameters map[string]string) (bool, error) {
	return false, nil
}
func (d DefaultCallbacks) OnApplicationPackageCommand(packagePath, handler, packageType string, parameters map[string]string) (bool, error) {
	return false, nil
}
func (d DefaultCallbacks) OnFileValidation(cfgZipFileName *zip.ReadCloser, cfgFileName string) error {
	return fmt.Errorf("%s", "Only supported json configuration files")
}
