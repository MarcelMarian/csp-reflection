package main

import (
	"encoding/json"
	"io"
	"os"
	"testing"
)

func loadMqttConfig(filePath string) (*MqttConfigStruct, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	bytes, err := io.ReadAll(file)
	if err != nil {
		return nil, err
	}

	var config MqttConfigStruct
	if err := json.Unmarshal(bytes, &config); err != nil {
		return nil, err
	}

	return &config, nil
}

func saveMqttConfig(filePath string, config *MqttConfigStruct) error {
	bytes, err := json.Marshal(config)
	if err != nil {
		return err
	}

	if err := os.WriteFile(filePath, bytes, 0644); err != nil {
		return err
	}

	return nil
}

func TestLoadMqttConfig(t *testing.T) {
	configContent := `{
        "mqttHost": "predix-edge-broker",
        "mqttPort": 1883,
        "mqttSubTopics": "app/0/sub_topic",
        "mqttPubTopics": "app/0/pub_topic"
    }`

	tmpFile, err := os.CreateTemp("", "config-*.json")
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	defer os.Remove(tmpFile.Name())

	if _, err := tmpFile.Write([]byte(configContent)); err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if err := tmpFile.Close(); err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	config, err := loadMqttConfig(tmpFile.Name())
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	expectedConfig := MqttConfigStruct{
		Address:  "predix-edge-broker",
		Port:     1883,
		SubTopic: "app/0/sub_topic",
		PubTopic: "app/0/pub_topic",
	}

	if *config != expectedConfig {
		t.Fatalf("Expected %v, got %v", expectedConfig, *config)
	}
}

func TestSaveMqttConfig(t *testing.T) {
	config := &MqttConfigStruct{
		Address:  "predix-edge-broker",
		Port:     1883,
		SubTopic: "app/0/sub_topic",
		PubTopic: "app/0/pub_topic",
	}

	tmpFile, err := os.CreateTemp("", "config-*.json")
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	defer os.Remove(tmpFile.Name())

	if err := saveMqttConfig(tmpFile.Name(), config); err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	content, err := os.ReadFile(tmpFile.Name())
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	var loadedConfig MqttConfigStruct
	if err := json.Unmarshal(content, &loadedConfig); err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if *config != loadedConfig {
		t.Fatalf("Expected %v, got %v", *config, loadedConfig)
	}
}

func TestCopyConfigFilesToDefaultLocation(t *testing.T) {
	// This test requires setting up a mock file system or using a temporary directory
	// Implement as needed based on your environment
}

func TestIsEmptyDir(t *testing.T) {
	dir := t.TempDir()

	isEmpty, err := isEmptyDir(dir)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if !isEmpty {
		t.Fatalf("Expected directory to be empty")
	}

	file, err := os.CreateTemp(dir, "testfile")
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	file.Close()

	isEmpty, err = isEmptyDir(dir)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if isEmpty {
		t.Fatalf("Expected directory to not be empty")
	}
}

func TestCheckLocationDefaultConfigFiles(t *testing.T) {
	// This test requires setting up a mock file system or using a temporary directory
	// Implement as needed based on your environment
}
