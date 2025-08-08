package main

import (
	"archive/zip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"sync"
	"time"

	LOG "github.apps.gevernova.net/GS-ST-INNER-SOURCE/csp-application/cmd/cspapplication/customLogger"
	MINIO "github.apps.gevernova.net/GS-ST-INNER-SOURCE/csp-application/cmd/cspapplication/minioClient"
	MQTTBROKER "github.apps.gevernova.net/GS-ST-INNER-SOURCE/csp-application/cmd/cspapplication/mqttBroker"
	REDIS "github.apps.gevernova.net/GS-ST-INNER-SOURCE/csp-application/cmd/cspapplication/redisClient"
)

// //////////////////////////////////////////////////////////////////////////////////////////////////////
//
//	Implementation of APIs to manage received commands
//
// //////////////////////////////////////////////////////////////////////////////////////////////////////
var appCommandMqttBroker *MQTTBROKER.MultipleMqttBroker
var appCommandClientID = "appCommandClient" // Client ID used by application command
var gRespData = newRespData()               // gRespData to copy callback mqtt broker response

var ch_msg = make(chan bool)

// var t0, t1 time.Time	// Only for development phase
var keyParam1 = "filepath"
var backupFolder = "tmp"
var persistentBucketName = ""
var suffixPersistentBucketName = "-config-backup"

var manifestConfigFile = "manifest-app.json"
var HashKey = "Firmware"

// Manifest version template file
type Cfg_file struct {
	Name            string   `json:"name"`
	Compat_versions []string `json:"compat_versions"`
}
type Cfg struct {
	Main_cfg  string     `json:"main_cfg"`
	Cfg_files []Cfg_file `json:"cfg_files"`
}
type FirmwareVersion struct {
	Sw_Id        string   `json:"sw-id"`
	Version      string   `json:"version"`
	Release_date string   `json:"release_date"`
	Author       string   `json:"author"`
	Description  string   `json:"description"`
	Changelog    []string `json:"changelog"`
	Config       Cfg      `json:"config"`
}

// Manifest app template file
type CfgFile struct {
	File_name    string `json:"file_name"`
	File_version string `json:"file_version"`
}
type Manifest struct {
	Sw_Id         string    `json:"sw_id"`
	Zip_file_name string    `json:"zip_file_name"`
	Version       string    `json:"version"`
	Files         []CfgFile `json:"files"`
}

var HandlerStr = "update"
var CommandStr = "configuration"

var CompatStr = "%s:%s is compatible with %s:%s\n"
var IncompatStr = "%s:%s is NOT compatible with %s:%s"

var ValidateStr = "File %s validation: Format and integrate check pass\n"
var NotValidateStr = "File %s validation: Format and integrate check FAIL"

var SuccessResponse = "{\"status\":\"SUCCESS\",\"status_message\":\"%s\",\"status_detailed_message\":\"%s\",\"output\":\"SUCCESS\"}"
var FailResponse = "{\"status\":\"FAILURE\",\"status_message\":\"%s\",\"status_detailed_message\":\"%s\",\"output\":\"FAILURE\"}"
var NotSupportResponse = "{\"status\":\"NOTSUPPORTED\",\"status_message\":\"%s\",\"status_detailed_message\":\"%s\",\"output\":\"NOTSUPPORTED\"}"

var PackageSuccessResponse = "{\"status\":\"SUCCESS\",\"status_message\":\"SUCCESS\",\"status_detailed_message\":\"Application package command is SUCCESS\"}"
var PackageFailResponse = "{\"status\":\"FAILURE\",\"status_message\":\"FAILURE\",\"status_detailed_message\":\"%s\"}"
var PackageNotSupportResponse = "{\"status\":\"NOTSUPPORTED\",\"status_message\":\"NOTSUPPORTED\",\"status_detailed_message\":\"Application package command is NOTSUPPORTED\"}"

func mqttCallbackAppCommand(message []byte, topic string) {
	var objmap map[string]interface{}

	var command string = ""
	var handler string = ""
	var responseTopic string = ""
	var packagePath string = ""
	var packageType string = ""
	var params map[string]interface{}

	customLog.PrintLogf(LOG.DebugLevel, "mqttCallbackAppCommand get message: %v", string(message))

	//t0 = time.Now()		// Only for development phase

	err := json.Unmarshal([]byte(message), &objmap)

	if err == nil {
		// Parse command
		if _, ok := objmap["command"]; ok {
			command = objmap["command"].(string)
		}
		// Parse handler
		if _, ok := objmap["handler"]; ok {
			handler = objmap["handler"].(string)
		}
		// Parse responseTopic
		if _, ok := objmap["responseTopic"]; ok {
			responseTopic = objmap["responseTopic"].(string)
		}
		// Parse params
		if _, ok := objmap["params"]; ok {
			if _, ok := objmap["params"].(map[string]interface{}); ok {
				params = objmap["params"].(map[string]interface{})
			}
		}
		// Parse package
		if _, ok := objmap["package"]; ok {
			packagePath = objmap["package"].(string)
			if _, ok := objmap["type"]; ok {
				packageType = objmap["type"].(string)
			}
		}
		gRespData.setValueWithLock(command, handler, responseTopic, packagePath, packageType, params)

		// Start to process the message
		ch_msg <- true // Send a true value on the channel to the appCommandProcess routine
		//appCommandProcess()	// Call to the appCommandProcess
	} else {
		customLog.PrintLogf(LOG.ErrLevel, "mqttCallbackAppCommand parse msg error: %v", err)
	}
}

func appCommandProcess() {
	var sendMsg bool = false
	for {
		customLog.PrintLogMsg(LOG.DebugLevel, "Application Command routine waiting")
		check := <-ch_msg
		if check {
			// Check new App Command
			command := gRespData.getCommandValueWithLock()
			if command != "" {
				responseTopic := gRespData.getRespTopicValueWithLock()
				var response = ""
				// Check update configuration command
				handler := gRespData.getHandlerValueWithLock()
				st_msg := command + " " + handler
				if handler == HandlerStr && command == CommandStr {
					err := updateConfig()
					if err == nil {
						sendMsg = true
						response = fmt.Sprintf(SuccessResponse, st_msg+" SUCCESS", persistentBucketName)
					} else {
						response = fmt.Sprintf(FailResponse, st_msg+" FAILURE", err.Error())
					}
				} else {
					parameters := gRespData.getParamsValueWithLock()
					status_detailed_msg := ""
					supported, err := GetCallbacks().OnApplicationCommand(command, handler, &status_detailed_msg, parameters)
					if supported {
						if err == nil {
							response = fmt.Sprintf(SuccessResponse, st_msg+" SUCCESS", status_detailed_msg)
						} else {
							response = fmt.Sprintf(FailResponse, st_msg+" FAILURE", err.Error())
						}
					} else {
						response = fmt.Sprintf(NotSupportResponse, st_msg+" NOTSUPPORTED", "Application command is not supported")
					}
				}
				//t1 = time.Now()		// Only for development phase
				// Publish command response
				if err := appCommandMqttBroker.Publish(appCommandClientID, responseTopic, response); err != nil {
				}

				customLog.PrintLogf(LOG.DebugLevel, "Application Command responseTopic %s, response: %s", responseTopic, response)
				// Only for development phase
				//elapsed := t1.Sub(t0)
				//customLog.PrintLogf(LOG.DebugLevel, "Application Command Time elapsed from mqtt callback to handler send response %v", elapsed)

				// Delete callback response
				gRespData.deleteBuff()
			}

			// Check new App Package Command
			packagePath := gRespData.getPackagePathValueWithLock()
			if packagePath != "" {
				responseTopic := gRespData.getRespTopicValueWithLock()

				response := ""
				handler := gRespData.getHandlerValueWithLock()
				parameters := gRespData.getParamsValueWithLock()
				packageType := gRespData.getPackageTypeValueWithLock()
				supported, err := GetCallbacks().OnApplicationPackageCommand(packagePath, handler, packageType, parameters)
				if supported {
					if err == nil {
						response = PackageSuccessResponse
					} else {
						response = fmt.Sprintf(PackageFailResponse, err.Error())
					}
				} else {
					response = PackageNotSupportResponse
				}

				// Publish command response
				customLog.PrintLogf(LOG.DebugLevel, "Application Package Command responseTopic %s, response: %s", responseTopic, response)
				if err := appCommandMqttBroker.Publish(appCommandClientID, responseTopic, response); err != nil {
				}

				// Delete callback response
				gRespData.deleteBuff()
			}
		}

		if sendMsg {
			// Stop and wait 1 second before sending message to FSM routine to send the response
			time.Sleep(1 * time.Second)
			// Send "settingsChange" to FSM routine
			msgSettingChange <- "settingsChange"
			// Exit from the for loop
			break
		}
	}

	customLog.PrintLogMsg(LOG.DebugLevel, "Application Command routine closing")
}

func updateConfig() error {
	var manifest Manifest
	var fwVer *FirmwareVersion

	persistentBucketName = "" // Clear value

	// Get params value and validate them
	parameters := gRespData.getParamsValueWithLock()
	origFileNameStr := parameters[keyParam1]

	// Copy config files from MinIo to local container FS
	dstFileNameStr, err := MINIO.CacheFileToLocal(origFileNameStr)
	if err != nil {
		customLog.PrintLogf(LOG.DebugLevel, "updateConfig->cacheFileToLocal error: %v", err)
		return err
	}
	customLog.PrintLogf(LOG.DebugLevel, "updateConfig->cacheFileToLocal destination file name is %s", dstFileNameStr)

	// Read config file (zip), unzip and parse it
	cfgZip, err := zip.OpenReader(dstFileNameStr)
	if err != nil {
		customLog.PrintLogf(LOG.DebugLevel, "updateConfig->OpenReader error: %v", err)
		return err
	}
	defer cfgZip.Close()

	for _, f := range cfgZip.File {
		customLog.PrintLogf(LOG.DebugLevel, "updateConfig: file name is %s", f.Name)
		if f.Name == manifestConfigFile {
			fileIncfgZip, err := f.Open()
			if err != nil {
				customLog.PrintLogf(LOG.DebugLevel, "updateConfig->f.Open error: %v", err)
				return err
			}
			defer fileIncfgZip.Close()

			/***** Load manifest file *****/
			// Read manifest config file
			byteValue, err := io.ReadAll(fileIncfgZip)
			if err != nil {
				customLog.PrintLogf(LOG.DebugLevel, "updateConfig->ReadAll error: %v", err)
				return err
			}
			// Unmarshall the json file into Manifest struct
			err = json.Unmarshal(byteValue, &manifest)
			if err != nil {
				customLog.PrintLogf(LOG.DebugLevel, "updateConfig->Unmarshal json file error: %v", err)
				return err
			}

			// Read current version from Redis
			fwVer, err = loadFwVerFromRedis(HashKey, manifest.Sw_Id)
			if err != nil {
				customLog.PrintLogf(LOG.DebugLevel, "updateConfig->loadFwVerFromRedis error: %v", err)
				return err
			}
			customLog.PrintLogf(LOG.DebugLevel, "updateConfig->loadFwVerFromRedis fw version is %v", fwVer)

			// Check the configuration version compatibility
			compat_str := ""
			validate_str := ""
			for k := 0; k < len(manifest.Files); k++ {
				thisInst := ""
				if !isCompatible(fwVer, manifest.Files[k].File_name, manifest.Files[k].File_version) {
					msg := fmt.Sprintf(IncompatStr, fwVer.Sw_Id, fwVer.Version, manifest.Files[k].File_name, manifest.Files[k].File_version)
					customLog.PrintLogf(LOG.DebugLevel, "updateConfig->isCompatible result: %s", msg)
					return fmt.Errorf("%s", msg)
				} else {
					thisInst = fmt.Sprintf(CompatStr, fwVer.Sw_Id, fwVer.Version, manifest.Files[k].File_name, manifest.Files[k].File_version)
					compat_str += thisInst

					// Check the file validation (format & integrate check)
					if !isFileValidation(cfgZip, manifest.Files[k].File_name) {
						msg := fmt.Sprintf(NotValidateStr, manifest.Files[k].File_name)
						customLog.PrintLogf(LOG.DebugLevel, "updateConfig->isFileValidation result: %s", msg)
						return fmt.Errorf("%s", msg)
					} else {
						thisInst = fmt.Sprintf(ValidateStr, manifest.Files[k].File_name)
						validate_str += thisInst
					}
				}
			}
			customLog.PrintLogf(LOG.DebugLevel, "updateConfig version compatibility: %s", compat_str)
			customLog.PrintLogf(LOG.DebugLevel, "updateConfig version validation: %s", validate_str)

			// Move files from "/data/config" to "/tmp"
			err = moveFilesFromSrcToDest(defaultConfigPath, backupFolder)
			if err != nil {
				customLog.PrintLogf(LOG.DebugLevel, "updateConfig Move config files to backup folder error: %v", err)
			}

			// Replace the config files to /data/config folder
			err = replaceConfigFilesAtDefaultLocation(cfgZip)
			if err != nil {
				customLog.PrintLogf(LOG.DebugLevel, "updateConfig Replace config files to default folder error: %v", err)
				if err_backup := moveFilesFromSrcToDest(backupFolder, defaultConfigPath); err_backup != nil {
					customLog.PrintLogf(LOG.DebugLevel, "updateConfig Replace config files from backup folder to default folder error: %v", err)
				}
				return err
			}

			// Copy the applied config file to MinIO persistent bucket
			persistentBucketName = manifest.Sw_Id + suffixPersistentBucketName
			_, file := filepath.Split(origFileNameStr)
			customLog.PrintLogf(LOG.DebugLevel, "updateConfig persistent Bucket %s, file %s, destination File %s", persistentBucketName, file, dstFileNameStr)
			err = MINIO.PutObject(persistentBucketName, file, dstFileNameStr)
			if err != nil {
				customLog.PrintLogf(LOG.DebugLevel, "updateConfig Copy the applied config file to MinIO persistent bucket error: %v", err)
				if err_backup := moveFilesFromSrcToDest(backupFolder, defaultConfigPath); err_backup != nil {
					customLog.PrintLogf(LOG.DebugLevel, "updateConfig Replace the config files from backup folder to default folder error: %v", err)
				}
				return err
			}

			return nil
		}
	}

	return errors.New("Manifest config file not found")
}

func loadFwVerFromRedis(hash, swId string) (*FirmwareVersion, error) {
	str, err := REDIS.LoadHashFieldFromRedis(hash, swId)
	if err != nil {
		return nil, err
	}
	customLog.PrintLogf(LOG.DebugLevel, "loadFwVerFromRedis-> LoadHashFieldFromRedis result: %s", str)

	// unmarshall the json file into FirmwareVersion structure
	var fwm FirmwareVersion
	err = json.Unmarshal([]byte(str), &fwm)
	if err != nil {
		return nil, err
	}

	return &fwm, err
}

// Check compatibility of config file vs "Firmware" report in Redis hash
func isCompatible(fwVer *FirmwareVersion, cfgFileName, cfgFileVer string) bool {
	for i := 0; i < len(fwVer.Config.Cfg_files); i++ {
		if cfgFileName == fwVer.Config.Cfg_files[i].Name {
			for k := 0; k < len(fwVer.Config.Cfg_files[i].Compat_versions); k++ {
				if cfgFileVer == fwVer.Config.Cfg_files[i].Compat_versions[k] {
					return true
				}
			}
		}
	}
	return false
}

// Check configuration file validation (format & integrate check)
func isFileValidation(cfgZipFileName *zip.ReadCloser, cfgFileName string) bool {
	var objmap map[string]interface{}

	for _, f := range cfgZipFileName.File {
		if f.Name == cfgFileName {
			fileIncfgZip, err := f.Open()
			if err != nil {
				customLog.PrintLogf(LOG.DebugLevel, "isFileValidation -> f.Open error: %v", err)
				return false
			}
			defer fileIncfgZip.Close()

			byteValue, err := io.ReadAll(fileIncfgZip)
			if err != nil {
				customLog.PrintLogf(LOG.DebugLevel, "isFileValidation -> ReadAll error: %v", err)
				return false
			}

			// Get the extension of the file
			extension := filepath.Ext(cfgFileName)
			if extension == ".json" {
				err = json.Unmarshal(byteValue, &objmap)
				if err != nil {
					customLog.PrintLogf(LOG.DebugLevel, "isFileValidation -> Unmarshal error: %v", err)
					return false
				}
			} else {
				err = GetCallbacks().OnFileValidation(cfgZipFileName, cfgFileName)
				if err != nil {
					customLog.PrintLogf(LOG.DebugLevel, "isFileValidation -> Application specific error: %v", err)
					return false
				}
			}

			return true
		}
	}
	return false
}

// Replaces the config files to /data/config folder
func replaceConfigFilesAtDefaultLocation(cfgZipFileName *zip.ReadCloser) error {
	for _, f := range cfgZipFileName.File {
		if f.Name != manifestConfigFile { // checking not to copy manifestConfigFile
			fileIncfgZip, err := f.Open()
			if err != nil {
				return err
			}
			defer fileIncfgZip.Close()

			destPath := filepath.Join(defaultConfigPath, f.Name)
			destination, err := os.Create(destPath)
			if err != nil {
				return err
			}
			defer destination.Close()

			if _, err := io.Copy(destination, fileIncfgZip); err != nil {
				return err
			}
		}
	}
	return nil
}

// Move files from srcFolder to destFolder
func moveFilesFromSrcToDest(srcFolder, destFolder string) error {
	entries, err := os.ReadDir(srcFolder)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if filepath.Ext(entry.Name()) != ".zip" {
			sourcePath := filepath.Join(srcFolder, entry.Name())
			destPath := filepath.Join(destFolder, entry.Name())

			customLog.PrintLogf(LOG.DebugLevel, "moveFilesFromSrcToDest: From %s to %s", sourcePath, destPath)

			err = moveFile(sourcePath, destPath)
			if err != nil {
				return err
			}
		}
	}

	return nil
}

/*
GoLang: os.Rename() give error "invalid cross-device link" for Docker container with Volumes.
MoveFile(source, destination) will work moving file between folders
*/
func moveFile(sourcePath, destPath string) error {
	inputFile, err := os.Open(sourcePath)
	if err != nil {
		return fmt.Errorf("couldn't open source file: %s", err)
	}
	outputFile, err := os.Create(destPath)
	if err != nil {
		if errClose := inputFile.Close(); errClose != nil {
		}
		return fmt.Errorf("couldn't open dest file: %s", err)
	}
	defer outputFile.Close()
	_, err = io.Copy(outputFile, inputFile)
	if errClose := inputFile.Close(); errClose != nil {
	}
	if err != nil {
		return fmt.Errorf("writing to output file failed: %s", err)
	}

	return nil
}

// //////////////////////////////////////////////////////////////////////////////////////////////////////
//
//	Implementation of APIs to manage the MQTT connection
//
// //////////////////////////////////////////////////////////////////////////////////////////////////////
var MqttConfigFile = "/shared/mqtt_config.json"

type SharedMqttConfigStruct struct {
	RequestTopic string `json:"requestTopic"`
	StatusTopic  string `json:"statusTopic"`
	Username     string `json:"username"`
	PasswordFile string `json:"passwordFile"`
	Host         string `json:"host"`
	Port         string `json:"port"`
}

var mqttConfig SharedMqttConfigStruct

func initAppCommandConfig(configPath string) {

	gRespData.deleteBuff()

	configFile, err := os.Open(configPath)

	if err != nil {
		customLog.PrintLogf(LOG.WarnLevel, "Open mqtt config file error: %v", err)
		configFile, err = os.Open("./mqtt_config.json")
		if err != nil {
			customLog.PrintLogf(LOG.ErrLevel, "Open mqtt config file error: %v", err)
			return
		}
	}
	customLog.PrintLogf(LOG.InfoLevel, "Open mqtt config file %s", configPath)

	defer configFile.Close()

	byteValue, err := io.ReadAll(configFile)
	if err != nil {
		customLog.PrintLogf(LOG.ErrLevel, "Read mqtt config file error: %v", err)
		return
	}

	err = json.Unmarshal([]byte(byteValue), &mqttConfig)

	if err != nil {
		customLog.PrintLogf(LOG.ErrLevel, "Read mqtt config file error: %v", err)
		return
	}

	structValue := reflect.ValueOf(mqttConfig)
	for i := 0; i < structValue.NumField(); i++ {
		field := structValue.Field(i)
		tagValue := structValue.Type().Field(i).Tag.Get("json")
		customLog.PrintLogAttrs(LOG.InfoLevel, tagValue, field.Interface())
	}
}

func appCommandMqttBrokerConnect() error {

	appCommandMqttBroker = new(MQTTBROKER.MultipleMqttBroker)

	// Create an mqtt client and connect
	serverAddr := mqttConfig.Host + ":" + mqttConfig.Port
	if mqttConfig.Username == "" { // Use unsecured MQTT topics
		err := appCommandMqttBroker.Connect(appCommandClientID, serverAddr)
		if err != nil {
			customLog.PrintLogf(LOG.ErrLevel, "App Command connection mqtt error: %v", err)
			return err
		}
	} else {
		content, err := os.ReadFile(mqttConfig.PasswordFile)
		if err != nil {
			customLog.PrintLogf(LOG.ErrLevel, "App Command read mqtt password file error: %v", err)
		}
		password := string(content)
		customLog.PrintLogf(LOG.DebugLevel, "App Command password %s", password)
		err = appCommandMqttBroker.ConnectWithCred(appCommandClientID, serverAddr, mqttConfig.Username, password)
		if err != nil {
			customLog.PrintLogf(LOG.ErrLevel, "App Command connection mqtt with credentials error: %v", err)
			return err
		}
	}

	// Subscribe to RequestTopic
	err := appCommandMqttBroker.Subscribe(appCommandClientID, mqttConfig.RequestTopic, mqttCallbackAppCommand)
	if err != nil {
		customLog.PrintLogf(LOG.ErrLevel, "App Command subscribe topic error: %v", err)
		return err
	}

	return nil
}

func appCommandMqttBrokerDisconnect() {

	if appCommandMqttBroker != nil {
		// Unsubscribe of the RequestTopic
		err := appCommandMqttBroker.Unsubscribe(appCommandClientID, mqttConfig.RequestTopic)
		if err != nil {
			customLog.PrintLogf(LOG.ErrLevel, "App Command unsubscribe to topic %s error: %v", mqttConfig.RequestTopic, err)
		}
		// Disconnect the mqtt client
		appCommandMqttBroker.Disconnect(appCommandClientID)
	}
}

func appCommandMqttBrokerReconnect() error {

	status, err := appCommandMqttBroker.GetConnectionStatus(appCommandClientID)
	if err != nil {
		customLog.PrintLogMsg(LOG.InfoLevel, "App Command Reconnect: connection failed at initialization, try again now")
		// Create an mqtt client and connect
		serverAddr := mqttConfig.Host + ":" + mqttConfig.Port
		if mqttConfig.Username == "" { // Use unsecured MQTT topics
			err := appCommandMqttBroker.Connect(appCommandClientID, serverAddr)
			if err != nil {
				customLog.PrintLogf(LOG.ErrLevel, "App Command connection mqtt error: %v", err)
				return err
			}
		} else {
			content, err := os.ReadFile(mqttConfig.PasswordFile)
			if err != nil {
				customLog.PrintLogf(LOG.ErrLevel, "App Command read mqtt password file error: %v", err)
			}
			password := string(content)
			customLog.PrintLogf(LOG.DebugLevel, "App Command password %s", password)
			err = appCommandMqttBroker.ConnectWithCred(appCommandClientID, serverAddr, mqttConfig.Username, password)
			if err != nil {
				customLog.PrintLogf(LOG.ErrLevel, "App Command connection mqtt with credentials error: %v", err)
				return err
			}
		}
		// Subscribe to RequestTopic
		err := appCommandMqttBroker.Subscribe(appCommandClientID, mqttConfig.RequestTopic, mqttCallbackAppCommand)
		if err != nil {
			customLog.PrintLogf(LOG.ErrLevel, "App Command subscribe topic error: %v", err)
			return err
		}
	} else {
		if status {
			// Subscribe to RequestTopic
			err := appCommandMqttBroker.Subscribe(appCommandClientID, mqttConfig.RequestTopic, mqttCallbackAppCommand)
			if err != nil {
				customLog.PrintLogf(LOG.ErrLevel, "App Command subscribe topic error: %v", err)
				return err
			}
			err = nil
		} else {
			err = fmt.Errorf("MQTT Broker for App Command not connected")
		}
	}

	return err
}

func appCommandMqttBrokerCheckState() bool {
	return appCommandMqttBroker.IsConnectionOpen(appCommandClientID)
}

// //////////////////////////////////////////////////////////////////////////////////////////////////////
//
//	Implementation of APIs to manage the response data received by the callback
//
// //////////////////////////////////////////////////////////////////////////////////////////////////////
type respData struct {
	mutexCmdMng   sync.Mutex
	command       string
	handler       string
	responseTopic string
	params        map[string]string
	packagePath   string
	packageType   string
}

func newRespData() *respData {
	return &respData{
		params: make(map[string]string),
	}
}

func (rd *respData) setValue(command, handler, responseTopic, packagePath, packageType string, params map[string]interface{}) {
	rd.command = command
	rd.handler = handler
	rd.responseTopic = responseTopic
	rd.packagePath = packagePath
	rd.packageType = packageType

	for key, value := range params {
		valueStr := fmt.Sprint(value)
		if valueStr == "<nil>" {
			valueStr = ""
		}
		rd.params[key] = valueStr
	}

	//customLog.PrintLogf(LOG.DebugLevel, "respData.setValue: %v", rd)
}

func (rd *respData) getCommandValue() string {
	return rd.command
}

func (rd *respData) getHandlerValue() string {
	return rd.handler
}

func (rd *respData) getRespTopicValue() string {
	return rd.responseTopic
}

func (rd *respData) getPackagePathValue() string {
	return rd.packagePath
}

func (rd *respData) getPackageTypeValue() string {
	return rd.packageType
}

func (rd *respData) getParamsValue() map[string]string {
	return rd.params
}

func (rd *respData) setValueWithLock(command, handler, responseTopic, packagePath, packageType string, params map[string]interface{}) {
	rd.mutexCmdMng.Lock()
	defer rd.mutexCmdMng.Unlock()
	rd.setValue(command, handler, responseTopic, packagePath, packageType, params)
}

func (rd *respData) getCommandValueWithLock() string {
	rd.mutexCmdMng.Lock()
	defer rd.mutexCmdMng.Unlock()
	return rd.getCommandValue()
}

func (rd *respData) getHandlerValueWithLock() string {
	rd.mutexCmdMng.Lock()
	defer rd.mutexCmdMng.Unlock()
	return rd.getHandlerValue()
}

func (rd *respData) getRespTopicValueWithLock() string {
	rd.mutexCmdMng.Lock()
	defer rd.mutexCmdMng.Unlock()
	return rd.getRespTopicValue()
}

func (rd *respData) getPackagePathValueWithLock() string {
	rd.mutexCmdMng.Lock()
	defer rd.mutexCmdMng.Unlock()
	return rd.getPackagePathValue()
}

func (rd *respData) getPackageTypeValueWithLock() string {
	rd.mutexCmdMng.Lock()
	defer rd.mutexCmdMng.Unlock()
	return rd.getPackageTypeValue()
}

func (rd *respData) getParamsValueWithLock() map[string]string {
	rd.mutexCmdMng.Lock()
	defer rd.mutexCmdMng.Unlock()
	return rd.getParamsValue()
}

func (rd *respData) deleteBuff() {
	rd.mutexCmdMng.Lock()
	rd.command = ""
	rd.handler = ""
	rd.responseTopic = ""
	rd.packagePath = ""
	rd.packageType = ""

	for key := range rd.params {
		delete(rd.params, key)
	}

	rd.mutexCmdMng.Unlock()
}
