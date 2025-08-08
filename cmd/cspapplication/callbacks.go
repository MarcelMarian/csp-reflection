package main

import "archive/zip"

// ////////////////////////////////////////////////////////////////////////////
//
//	Callbacks interface definition
//
// ////////////////////////////////////////////////////////////////////////////
type Callbacks interface {
	//////// FSM Callbacks ////////

	// Function: OnInitApp
	// Description: Implement the application specific actions to do in the AppInit state
	// Arguments: Pointer to data read from config-app.json file
	// Returns: -
	OnInitApp(configAppDataPtr *AppConfig)

	// Function: OnInitIO
	// Description: Implement the application specific actions to do in the IoInit state
	// Arguments: -
	// Returns: Result of the actions (nil or err)
	OnInitIO() error

	// Function: OnSettingsActivation
	// Description: Implement the application specific actions to do in the SettingsActivation state
	// Arguments: -
	// Returns: -
	OnSettingsActivation()

	// Function: OnSettingsActivationFail
	// Description: Implement the application specific actions to do in the SettingsActivationRecovery state
	// Arguments: -
	// Returns: -
	OnSettingsActivationFail()

	// Function: OnSettingsChange
	// Description: Implement the application specific actions to do in the SettingsChange state
	// Arguments: Pointer to data read from config-app.json file
	// Returns: -
	OnSettingsChange(configAppDataPtr *AppConfig)

	// Function: OnExecCore
	// Description: Implement the application specific actions to do in the CoreExecution state
	// Arguments: -
	// Returns: Result of the actions (nil or err)
	OnExecCore() error

	// Function: OnCoreRecovery
	// Description: Implement the application specific actions to do in the CoreRecovery state
	// Arguments: -
	// Returns: -
	OnCoreRecovery()

	// Function: OnWaitForCoreRecovery
	// Description: Implement the application specific actions to do in the WaitForCoreRecovery state
	// Arguments: -
	// Returns: Result of the actions (nil or err)
	OnWaitForCoreRecovery() error

	// Function: OnAppTermination
	// Description: Implement the application specific actions to do in the AppTermination state
	// Arguments: -
	// Returns: -
	OnAppTermination()

	//////// Application commands Callbacks ////////

	// Function: OnApplicationCommand
	// Description: Process specific application commands
	// Arguments:
	//     command - The command is being requested to execute
	//     handler - The handler to which the command is addressed
	//     status_detailed_msg - The status detailed message to be used in the response of the process
	//     parameters - A json object containing key/value pairs to be used by the command
	// Returns:
	//     bool - True if the application command is supported, else false
	//     error - In case of application command is supported, the result of the process
	OnApplicationCommand(command, handler string, status_detailed_msg *string, parameters map[string]string) (bool, error)

	// Function: OnApplicationPackageCommand
	// Description: Process specific application package commands
	// Arguments:
	//     packagePath - The path to the package to be uploaded
	//     handler - The handler to which the package is addressed
	//     packageType - The type od the incoming package
	//     parameters - A json object containing key/value pairs to be used by the command
	// Returns:
	//     bool - True if the application package command is supported, else false
	//     error - In case of application package command is supported, the result of the process
	OnApplicationPackageCommand(packagePath, handler, packageType string, parameters map[string]string) (bool, error)

	// Function: OnFileValidation
	// Description: Validate a not json file during the configuration update command process
	// Arguments:
	//     cfgZipFileName - Pointer to a ReadCloser of the zipped file containing the file to be validated
	//     cfgFileName - Name of the file to be validated
	// Returns: Result of the file validation (nil or err)
	OnFileValidation(cfgZipFileName *zip.ReadCloser, cfgFileName string) error
}

// ////////////////////////////////////////////////////////////////////////////
//
//	Callbacks management
//
// ////////////////////////////////////////////////////////////////////////////

var callbackImpl Callbacks = DefaultCallbacks{} // default

func SetCallbacks(cb Callbacks) {
	callbackImpl = cb
}
func GetCallbacks() Callbacks {
	return callbackImpl
}
