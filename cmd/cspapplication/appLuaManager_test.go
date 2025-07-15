package main

import (
	"os"
	"testing"

	LUA "github.apps.gevernova.net/GS-ST-INNER-SOURCE/csp-application/cmd/cspapplication/luaWrapper"
)

var mockConfigData = &AppConfig{
	AppLuaConfig: AppLuaConfigStruct{
		LuaFilenames: []string{"example1.lua", "example2.lua"},
	},
}

func mockLuaFiles() {
	// Mock content for example1.lua
	example1LuaContent := `
            function example1Check(stringList, name)
                return "true"
            end
`
	// Mock content for file_permission.lua
	example2LuaContent := `
            function example2Check(name)
                return "true"
            end
`

	// Write mock content to temporary files
	os.WriteFile(mockConfigData.AppLuaConfig.LuaFilenames[0], []byte(example1LuaContent), 0644)
	os.WriteFile(mockConfigData.AppLuaConfig.LuaFilenames[1], []byte(example2LuaContent), 0644)
}

func removeMockLuaFiles() {
	os.Remove(mockConfigData.AppLuaConfig.LuaFilenames[0])
	os.Remove(mockConfigData.AppLuaConfig.LuaFilenames[1])
}

func TestInitAppLuaManager(t *testing.T) {
	mockLuaFiles()
	defer removeMockLuaFiles()

	var scriptId LUA.LuaScript

	for _, luaFile := range mockConfigData.AppLuaConfig.LuaFilenames {
		if luaFile != "" {
			fileContent, err := os.ReadFile(luaFile)
			if err != nil {
				t.Fatalf("Expected lua file be opened")
			}

			scriptId, err = LUA.CreateLuaScript(string(fileContent))
			if err != nil || scriptId == nil {
				t.Fatalf("Expected script to be initialized")
			}
		} else {
			t.Fatalf("Expected lua file name")
		}
	}
}

func TestCloseAppLuaManager(t *testing.T) {
	mockLuaFiles()
	defer removeMockLuaFiles()

	gLuaScriptBuffer = New()

	var scriptId LUA.LuaScript
	for _, luaFile := range mockConfigData.AppLuaConfig.LuaFilenames {
		if luaFile != "" {
			fileContent, err := os.ReadFile(luaFile)
			if err != nil {
				t.Fatalf("Expected lua file be opened")
			}

			scriptId, err = LUA.CreateLuaScript(string(fileContent))
			if err != nil || scriptId == nil {
				t.Fatalf("Expected script to be initialized")
			} else {
				gLuaScriptBuffer.setLuaScriptWithLock(luaFile, scriptId)
			}
		} else {
			t.Fatalf("Expected lua file name")
		}
	}

	for _, luaFile := range mockConfigData.AppLuaConfig.LuaFilenames {
		luaScriptId := gLuaScriptBuffer.getLuaScriptWithLock(luaFile)
		if luaScriptId == nil {
			t.Fatalf("Expected script to be closed")
		} else {
			LUA.CloseLuaScript(luaScriptId)
			gLuaScriptBuffer.deleteLuaScriptWithLock(luaFile)
		}
	}

	for _, luaFile := range mockConfigData.AppLuaConfig.LuaFilenames {
		luaScriptId := gLuaScriptBuffer.getLuaScriptWithLock(luaFile)
		if luaScriptId != nil {
			t.Fatalf("Expected script to be closed")
		}
	}
}

func TestRunAppLuaScript(t *testing.T) {
	mockLuaFiles()
	defer removeMockLuaFiles()
	gLuaScriptBuffer = New()

	stringListVar := []string{"argument1", "argument2"}

	var scriptId LUA.LuaScript
	for _, luaFile := range mockConfigData.AppLuaConfig.LuaFilenames {
		if luaFile != "" {
			fileContent, err := os.ReadFile(luaFile)
			if err != nil {
				t.Fatalf("Expected lua file be opened")
			}

			scriptId, err = LUA.CreateLuaScript(string(fileContent))
			if err != nil || scriptId == nil {
				t.Fatalf("Expected script to be initialized")
			} else {
				gLuaScriptBuffer.setLuaScriptWithLock(luaFile, scriptId)
			}
		} else {
			t.Fatalf("Expected lua file name")
		}
	}

	for _, luaFile := range mockConfigData.AppLuaConfig.LuaFilenames {
		switch luaFile {
		case "example1.lua":
			result, err := runAppLuaScript(luaFile, "example1Check", stringListVar, "test_name")
			if err != nil {
				t.Fatalf("Expected no error, got %v", err)
			}

			if result != true {
				t.Fatalf("Expected result to be true")
			}
		case "example2.lua":
			result, err := runAppLuaScript(luaFile, "example2Check", "test_name")
			if err != nil {
				t.Fatalf("Expected no error, got %v", err)
			}

			if result != true {
				t.Fatalf("Expected result to be true")
			}
		}
	}
}
