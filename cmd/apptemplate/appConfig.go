package main

import (
	"encoding/json"
	"io"
	"os"
	"reflect"

	LOG "github.apps.gevernova.net/GS-ST-INNER-SOURCE/csp-golang-app-template/cmd/apptemplate/customLogger"
)

type LoggerConfigStruct struct {
	LogLevel     string `json:"logLevel"`
	OutputFormat string `json:"outputFormat"`
}

type FsmConfigStruct struct {
	MaxNumRetries int32 `json:"fsmMaxNumRetries"`
}

type AdapterVersioningCfgStruct struct {
	Enable bool `json:"enable"`
}

type CustomPermissionConfigStruct struct {
	CommandPermissionLua string `json:"commandLua"`
	FilePermissionLua    string `json:"fileLua"`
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
}

type MqttConfigStruct struct {
	Address  string `json:"mqttHost"`
	Port     int64  `json:"mqttPort"`
	SubTopic string `json:"mqttSubTopics"`
	PubTopic string `json:"mqttPubTopics"`
}

type AdapterConfig struct {
	AppName                string                       `json:"appName"`
	Version                string                       `json:"version"`
	LoggerConfig           LoggerConfigStruct           `json:"loggerConfig"`
	FsmConfig              FsmConfigStruct              `json:"fsmConfig"`
	AdapterVersioningCfg   AdapterVersioningCfgStruct   `json:"adapterVersioningConfig"`
	CustomPermissionConfig CustomPermissionConfigStruct `json:"customPermissionConfig"`
	RedisConfig            RedisConfigStruct            `json:"redisConfig"`
	MinioConfig            MinioStruct                  `json:"minioConfig"`
	MqttConfig             MqttConfigStruct             `json:"mqttConfig"`
}

var configData AdapterConfig

func initConfig(configPath string) *AdapterConfig {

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
