package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"

	LOG "github.apps.gevernova.net/GS-ST-INNER-SOURCE/csp-application/cmd/cspapplication/customLogger"
)

type LoggerConfigStruct struct {
	LogLevel     string `json:"logLevel"`
	OutputFormat string `json:"outputFormat"`
}

type FsmConfigStruct struct {
	MaxNumRetries int32 `json:"fsmMaxNumRetries"`
}

type AppCommandConfigStruct struct {
	Enable bool `json:"enable"`
}

type AppLuaConfigStruct struct {
	LuaFilenames     []string `json:"luaFilenames"`
	LuaMainFuncNames []string `json:"luaMainFuncNames"`
}

type CallbacksConfigStruct struct {
	Enable bool `json:"enable"`
}

type RedisConfigStruct struct {
	Address    string `json:"redisHost"`
	Port       int64  `json:"redisPort"`
	SubStreams string `json:"redisSubStreams"`
	PubStreams string `json:"redisPubStreams"`
}

type MinioStruct struct {
	Endpoint        string `json:"endpoint"`
	AccessKeyid     string `json:"accessKeyId"`
	SecretAccessKey string `json:"secretAccessKey"`
	UseSsl          bool   `json:"minioUseSSL"`
	ContentType     string `json:"contentType"`
	Location        string `json:"location"`
	TmpfsLimitMB    int32  `json:"tmpfsLimitMB"`
}

type MqttConfigStruct struct {
	Address  string `json:"mqttHost"`
	Port     int64  `json:"mqttPort"`
	SubTopic string `json:"mqttSubTopics"`
	PubTopic string `json:"mqttPubTopics"`
}

type AppConfig struct {
	AppName          string                 `json:"appName"`
	Version          string                 `json:"version"`
	LoggerConfig     LoggerConfigStruct     `json:"loggerConfig"`
	FsmConfig        FsmConfigStruct        `json:"fsmConfig"`
	AppCommandConfig AppCommandConfigStruct `json:"appCommandConfig"`
	AppLuaConfig     AppLuaConfigStruct     `json:"appLuaConfig"`
	CallbacksConfig  CallbacksConfigStruct  `json:"callbacksConfig"`
	RedisConfig      RedisConfigStruct      `json:"redisConfig"`
	MinioConfig      MinioStruct            `json:"minioConfig"`
	MqttConfig       MqttConfigStruct       `json:"mqttConfig"`
}

var configData AppConfig
var manifestData Manifest
var defaultConfigPath = "/data/config"
var defaultSrcConfigPath = "/config"

func initConfig(configPath string) *AppConfig {

	configFile, err := os.Open(configPath)

	if err != nil {
		customLog.PrintLogf(LOG.WarnLevel, "Open config file error: %v", err)

		configFile, err = os.Open("./config-app.json")

		if err != nil {
			customLog.PrintLogf(LOG.ErrLevel, "Open config file error: %v", err)
			return &configData
		}
	}
	customLog.PrintLogf(LOG.InfoLevel, "Open config file %s", configPath)

	defer configFile.Close()

	byteValue, err := io.ReadAll(configFile)
	if err != nil {
		customLog.PrintLogf(LOG.ErrLevel, "Read config file error: %v", err)
		return &configData
	}

	err = json.Unmarshal([]byte(byteValue), &configData)

	if err != nil {
		customLog.PrintLogf(LOG.ErrLevel, "Read config file error: %v", err)
		return &configData
	}

	structValue := reflect.ValueOf(configData)
	for i := 0; i < structValue.NumField(); i++ {
		field := structValue.Field(i)
		tagValue := structValue.Type().Field(i).Tag.Get("json")
		customLog.PrintLogAttrs(LOG.InfoLevel, tagValue, field.Interface())
	}

	return &configData
}

func initManifestConfig(configPath string) *Manifest {

	configFile, err := os.Open(configPath)

	if err != nil {
		customLog.PrintLogf(LOG.WarnLevel, "Open manifest config file error: %v", err)

		configFile, err = os.Open("./manifest-app.json")

		if err != nil {
			customLog.PrintLogf(LOG.ErrLevel, "Open manifest config file error: %v", err)
			return &manifestData
		}
	}
	customLog.PrintLogf(LOG.InfoLevel, "Open manifest config file %s", configPath)

	defer configFile.Close()

	byteValue, err := io.ReadAll(configFile)
	if err != nil {
		customLog.PrintLogf(LOG.ErrLevel, "Read manifest config file error: %v", err)
		return &manifestData
	}

	err = json.Unmarshal([]byte(byteValue), &manifestData)

	if err != nil {
		customLog.PrintLogf(LOG.ErrLevel, "Read config file error: %v", err)
		return &manifestData
	}

	structValue := reflect.ValueOf(manifestData)
	for i := 0; i < structValue.NumField(); i++ {
		field := structValue.Field(i)
		tagValue := structValue.Type().Field(i).Tag.Get("json")
		customLog.PrintLogAttrs(LOG.DebugLevel, tagValue, field.Interface())
	}

	return &manifestData
}

func copyConfigFilesToDefaultLocation() error {
	// Copy files from /config folder to /data/config folder
	entries, err := os.ReadDir(defaultSrcConfigPath)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		sourcePath := filepath.Join(defaultSrcConfigPath, entry.Name())
		destPath := filepath.Join(defaultConfigPath, entry.Name())

		sourceFileStat, err := os.Stat(sourcePath)
		if err != nil {
			return err
		}
		if !sourceFileStat.Mode().IsRegular() {
			err = fmt.Errorf("%s is not a regular file", sourcePath)
			return err
		}

		source, err := os.Open(sourcePath)
		if err != nil {
			return err
		}
		defer source.Close()

		destination, err := os.Create(destPath)
		if err != nil {
			return err
		}
		defer destination.Close()

		_, err = io.Copy(destination, source)
		if err != nil {
			return err
		}
	}
	return nil
}

func isEmptyDir(name string) (bool, error) {
	entries, err := os.ReadDir(name)
	if err != nil {
		return false, err
	}
	return len(entries) == 0, nil
}

func checkLocationDefaultConfigFiles() error {
	if _, err := os.Stat(defaultConfigPath); errors.Is(err, os.ErrNotExist) {
		customLog.PrintLogf(LOG.DebugLevel, "Default config folder %s not exist", defaultConfigPath)

		// Create the default configuration folder
		err = os.Mkdir(defaultConfigPath, 0770) // 0770 Unix permission bits
		if err != nil && !os.IsExist(err) {
			return err
		}
		// Copy files from /config folder to /data/config folder
		if err = copyConfigFilesToDefaultLocation(); err != nil {
			return err
		}

		customLog.PrintLogMsg(LOG.DebugLevel, "Create default config folder and copy files from /config folder")
	} else {
		// Check if default configuration folder is empty
		empty, err := isEmptyDir(defaultConfigPath)
		if err != nil {
			return err
		}
		if empty {
			customLog.PrintLogf(LOG.DebugLevel, "Default config folder %s exists, but empty", defaultConfigPath)
			// Copy files from /config folder to /data/config folder
			if err = copyConfigFilesToDefaultLocation(); err != nil {
				return err
			}
			customLog.PrintLogMsg(LOG.DebugLevel, "Copy files from /config folder")
		} else {
			customLog.PrintLogf(LOG.InfoLevel, "Default config folder %s exists and not empty", defaultConfigPath)
		}
	}

	return nil
}
