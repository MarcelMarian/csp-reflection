package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/looplab/fsm"

	LOG "github.apps.gevernova.net/GS-ST-INNER-SOURCE/csp-application/cmd/cspapplication/customLogger"
	MINIO "github.apps.gevernova.net/GS-ST-INNER-SOURCE/csp-application/cmd/cspapplication/minioClient"
	REDIS "github.apps.gevernova.net/GS-ST-INNER-SOURCE/csp-application/cmd/cspapplication/redisClient"
)

var configDataPtr *AppConfig
var defaultConfigFile = "/data/config/config-app.json"

var maxTimeForCheckConnections = 5 // In seconds
var settingsActivationRetries int32

var newEvent string = ""
var msgSettingChange = make(chan string)
var exitFSM bool = false
var mutexexitFSM sync.Mutex

type ConnState uint8

const (
	CONNSTATE_REDIS ConnState = 1 << iota
	CONNSTATE_MQTT_APPCOMMAND
	CONNSTATE_CUSTOM_APP
	CONNSTATE_NONE ConnState = 0
)

var connectionState ConnState

//////////////////////////////////////////////////////////////////////
// 	Implementation of FSM auxiliary functions for CSP application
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

// System signal handle
func initSignalHandle() {
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-c
		// Run Cleanup
		customLog.PrintLogMsg(LOG.InfoLevel, "Get exit signal, exit now")

		exitFsmSignal()

		// Just in case FSM is blocked, wait 10 seconds and exit
		time.Sleep(10 * time.Second)
		os.Exit(1)
	}()
}

func GetCurrentState() {
	customLog.PrintLogf(LOG.InfoLevel, "Current state is %s", fsmPtr.Current())
}

func checkConnState(conn_id ConnState) bool {
	if connectionState&conn_id != 0 {
		return false // Not Connected
	} else {
		return true // Connected
	}
}

func setConnState(conn_id ConnState) {
	connectionState = connectionState | conn_id
}

func clearConnState(conn_id ConnState) {
	connectionState = connectionState &^ conn_id
}

func checkRedisConnection() {
	pong, err := REDIS.RedisPingTest()

	if err != nil {
		customLog.PrintLogf(LOG.WarnLevel, "Redis connection failed: %v", err)
		setConnState(CONNSTATE_REDIS)
	} else if pong == "PONG" {
		clearConnState(CONNSTATE_REDIS)
	} else {
		customLog.PrintLogMsg(LOG.ErrLevel, "Redis response unexpected")
		setConnState(CONNSTATE_REDIS)
	}
}

func initMinIOConnection() {

	var minioConfig MINIO.MinioConfig

	minioConfig.Endpoint = configDataPtr.MinioConfig.Endpoint
	minioConfig.AccessKeyid = configDataPtr.MinioConfig.AccessKeyid
	minioConfig.SecretAccessKey = configDataPtr.MinioConfig.SecretAccessKey
	minioConfig.UseSsl = configDataPtr.MinioConfig.UseSsl
	minioConfig.ContentType = configDataPtr.MinioConfig.ContentType
	minioConfig.Location = configDataPtr.MinioConfig.Location

	MINIO.InitMinioClient(&minioConfig, configDataPtr.MinioConfig.TmpfsLimitMB)
}

//////////////////////////////////////////////////////////////////////
// 	Implementation of FSM callbacks for CSP application
//////////////////////////////////////////////////////////////////////

func leave_state(_ context.Context, e *fsm.Event) {
	customLog.PrintLogf(LOG.InfoLevel, "FSM from state %s", e.FSM.Current())
}

func enter_state(_ context.Context, e *fsm.Event) {
	customLog.PrintLogf(LOG.InfoLevel, "FSM to state %s", e.FSM.Current())
}

func initApp(_ context.Context, e *fsm.Event) {

	// Initialize System signal handle
	initSignalHandle()

	// Check the location of the default configuration files
	err := checkLocationDefaultConfigFiles()
	if err != nil {
		customLog.PrintLogf(LOG.ErrLevel, "Check Location Default Config Files error: %v", err)
	}

	// Initialize configuration: load configuration files
	configDataPtr = initConfig(defaultConfigFile)

	// Update logger configuration
	customLog.ConfigLogger(LOG.LoggerLevel(configDataPtr.LoggerConfig.LogLevel), LOG.OutputFormat(configDataPtr.LoggerConfig.OutputFormat))

	// Initialize configuration: load Application Command configuration fike
	if configDataPtr.AppCommandConfig.Enable {
		initAppCommandConfig(MqttConfigFile)
	}

	// Update callbacks configuration
	if configDataPtr.CallbacksConfig.Enable {
		SetCallbacks(CustomCallbacks{}) // override default
	}

	// Application specific actions to do in the AppInit state
	GetCallbacks().OnInitApp(configDataPtr)

	eventChange("initIO")
}

func initIO(_ context.Context, e *fsm.Event) {

	// Clear the connection state bitmask
	connectionState = CONNSTATE_NONE

	// Initialize Minio client
	initMinIOConnection()

	// Initialize Redis client
	customLog.PrintLogf(LOG.DebugLevel, "Redis client IP address is %s:%d", configDataPtr.RedisConfig.Address, configDataPtr.RedisConfig.Port)
	uri := fmt.Sprintf("%s:%d", configDataPtr.RedisConfig.Address, configDataPtr.RedisConfig.Port)
	REDIS.InitRedisClient(uri)
	// Check Redis connection
	checkRedisConnection()

	// Initialize mqtt client used for Application Command
	if configDataPtr.AppCommandConfig.Enable {
		if err := appCommandMqttBrokerConnect(); err != nil {
			setConnState(CONNSTATE_MQTT_APPCOMMAND)
		}
	}

	// Initialize application LUA Manager
	initAppLuaManager()

	// Set to 0 the number of retries to pass the SettingsActivation state
	settingsActivationRetries = 0

	// Application specific actions to do in the IoInit state
	if err := GetCallbacks().OnInitIO(); err != nil {
		setConnState(CONNSTATE_CUSTOM_APP)
	}

	eventChange("settingsActivation")
}

func settingsActivation(_ context.Context, e *fsm.Event) {

	var event_type string = "execCore"

	// Start Application Command routine
	if configDataPtr.AppCommandConfig.Enable {
		customLog.PrintLogMsg(LOG.DebugLevel, "Start Application Command routine")
		go appCommandProcess()
	}

	// Application specific actions to do in the SettingsActivation state
	GetCallbacks().OnSettingsActivation()

	/* BEGIN - CODE TO TEST LUA SCRIPTS */
	if len(configDataPtr.AppLuaConfig.LuaFilenames) != 0 {
		var exampleArg = []string{"Hello", "world", "!!!"}
		ret, err := runAppLuaScript(configDataPtr.AppLuaConfig.LuaFilenames[0],
			configDataPtr.AppLuaConfig.LuaMainFuncNames[0], exampleArg, "test")
		if err != nil {
			customLog.PrintLogf(LOG.DebugLevel, "Test lua script result is: %v", err)
		} else {
			customLog.PrintLogf(LOG.DebugLevel, "Test lua script result is: %v", ret)
		}
	}
	/* END - CODE TO TEST LUA SCRIPTS */

	eventChange(event_type)
}

func settingsActivationFail(_ context.Context, e *fsm.Event) {

	var event_type string = "settingsActivation"

	// Application specific actions to do in the SettingsActivationRecovery state
	GetCallbacks().OnSettingsActivationFail()

	// Report error
	customLog.PrintLogMsg(LOG.ErrLevel, "Settings Activation error")

	// Check number of retries
	if configDataPtr.FsmConfig.MaxNumRetries != -1 {
		settingsActivationRetries++
		if settingsActivationRetries > configDataPtr.FsmConfig.MaxNumRetries {
			event_type = "appTermination"
		}
	}
	// Sleep
	time.Sleep(5 * time.Second)

	eventChange(event_type)
}

func settingsChange(_ context.Context, e *fsm.Event) {

	// Close REDIS connection
	REDIS.CloseRedisClient()

	// Close mqtt client used for Application Command
	if configDataPtr.AppCommandConfig.Enable {
		appCommandMqttBrokerDisconnect()
	}

	// Close application LUA Manager
	closeAppLuaManager()

	// Initialize configuration: load configuration files
	configDataPtr = initConfig(defaultConfigFile)

	// Update logger configuration
	customLog.ConfigLogger(LOG.LoggerLevel(configDataPtr.LoggerConfig.LogLevel), LOG.OutputFormat(configDataPtr.LoggerConfig.OutputFormat))

	// Update callbacks configuration
	if configDataPtr.CallbacksConfig.Enable {
		SetCallbacks(CustomCallbacks{}) // override default
	} else {
		SetCallbacks(DefaultCallbacks{})
	}

	// Application specific actions to do in the SettingsChange state
	GetCallbacks().OnSettingsChange(configDataPtr)

	eventChange("initIO")
}

func execCore(_ context.Context, e *fsm.Event) {

	var event_type string = ""
	var timeForCheckConnections = 0

	for {
		timeForCheckConnections++
		if timeForCheckConnections >= maxTimeForCheckConnections {
			timeForCheckConnections = 0

			// Check REDIS connection
			checkRedisConnection()
			time.Sleep(100 * time.Millisecond)

			// Check mqtt client used for Application Command
			if configDataPtr.AppCommandConfig.Enable {
				if !appCommandMqttBrokerCheckState() {
					setConnState(CONNSTATE_MQTT_APPCOMMAND)
				}
				time.Sleep(100 * time.Millisecond)
			}

		}

		// Application specific actions to do in the CoreExecution state
		if err := GetCallbacks().OnExecCore(); err != nil {
			setConnState(CONNSTATE_CUSTOM_APP)
		}

		// Check settings change message from the routine appCommandProcess()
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

		// Check message from System signal handle
		mutexexitFSM.Lock()
		if exitFSM {
			mutexexitFSM.Unlock()
			break
		}
		mutexexitFSM.Unlock()

		// Check connection state
		if !checkConnState(CONNSTATE_REDIS | CONNSTATE_MQTT_APPCOMMAND | CONNSTATE_CUSTOM_APP) {
			event_type = "coreRecovery"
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
	// Application specific actions to do in the CoreRecovery state
	GetCallbacks().OnCoreRecovery()

	// Sleep
	time.Sleep(5 * time.Second)

	eventChange("waitForCoreRecovery")
}

func waitForCoreRecovery(_ context.Context, e *fsm.Event) {

	var event_type string = ""
	var num_retries int32 = 0
	var timeForCheckConnections = 0

	for {
		timeForCheckConnections++
		if timeForCheckConnections >= maxTimeForCheckConnections {
			timeForCheckConnections = 0

			// Check REDIS connection
			if !checkConnState(CONNSTATE_REDIS) {
				checkRedisConnection()

			}

			// Reconnect mqtt client used for Application Command
			if configDataPtr.AppCommandConfig.Enable {
				if !checkConnState(CONNSTATE_MQTT_APPCOMMAND) {
					if err := appCommandMqttBrokerReconnect(); err == nil {
						customLog.PrintLogMsg(LOG.InfoLevel, "Application Command mqtt client - Reconnect with MQTT Broker successfully")
						clearConnState(CONNSTATE_MQTT_APPCOMMAND)
					}
				}
			}
		}

		// Application specific actions to do in the WaitForCoreRecovery state
		if err := GetCallbacks().OnWaitForCoreRecovery(); err == nil {
			clearConnState(CONNSTATE_CUSTOM_APP)
		}

		// Check message from System signal handle
		mutexexitFSM.Lock()
		if exitFSM {
			mutexexitFSM.Unlock()
			break
		}
		mutexexitFSM.Unlock()

		// Check connection state and number of retries
		if checkConnState(CONNSTATE_REDIS | CONNSTATE_MQTT_APPCOMMAND | CONNSTATE_CUSTOM_APP) {
			event_type = "execCore"
			break
		} else if configDataPtr.FsmConfig.MaxNumRetries != -1 {
			// Default MaxNumRetries is -1, won't go to termination state
			num_retries++
			if num_retries > configDataPtr.FsmConfig.MaxNumRetries {
				event_type = "appTermination"
				break
			}
		}

		// Sleep
		time.Sleep(time.Second)
	}

	eventChange(event_type)
}

func appTermination(_ context.Context, e *fsm.Event) {

	// Close REDIS connection
	REDIS.CloseRedisClient()

	// Close mqtt client used for Application Command
	if configDataPtr.AppCommandConfig.Enable {
		appCommandMqttBrokerDisconnect()
	}

	// Close application LUA Manager
	closeAppLuaManager()

	// Application specific actions to do in the AppTermination state
	GetCallbacks().OnAppTermination()

	eventChange("final")
}

func final(_ context.Context, e *fsm.Event) {

	newEvent = ""
}
