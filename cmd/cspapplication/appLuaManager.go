package main

import (
	"fmt"
	"os"
	"sync"

	LOG "github.apps.gevernova.net/GS-ST-INNER-SOURCE/csp-application/cmd/cspapplication/customLogger"
	LUA "github.apps.gevernova.net/GS-ST-INNER-SOURCE/csp-application/cmd/cspapplication/luaWrapper"
)

var gLuaScriptBuffer = New() //LUA scripts buffer
var defaultLuaFilesPath = "/usr/sbin/lua/"

// ///////////////////////////////////////////////////////////////////////
//
//	Implementation of lua manager supporting multiple lua scripts
//
// ///////////////////////////////////////////////////////////////////////
func initAppLuaManager() {

	var luaFilePath string
	var scriptId LUA.LuaScript

	for _, luaFile := range configDataPtr.AppLuaConfig.LuaFilenames {
		if luaFile != "" {
			luaFilePath = defaultLuaFilesPath + luaFile

			fileContent, err := os.ReadFile(luaFilePath)
			if err != nil {
				customLog.PrintLogf(LOG.ErrLevel, "Reading lua file error: %v", err)
				luaFilePath = "./" + luaFile
				fileContent, err = os.ReadFile(luaFilePath)
				if err != nil {
					customLog.PrintLogf(LOG.ErrLevel, "Reading lua file error: %v", err)
				}
			}
			if err == nil {
				customLog.PrintLogf(LOG.InfoLevel, "Reading lua file %s", luaFilePath)
				scriptId, err = LUA.CreateLuaScript(string(fileContent))
				if err != nil {
					customLog.PrintLogf(LOG.ErrLevel, "Creating lua script error: %v", err)
				} else {
					gLuaScriptBuffer.setLuaScriptWithLock(luaFile, scriptId)
				}
			}
		}
	}
}

func closeAppLuaManager() {

	for _, luaFile := range configDataPtr.AppLuaConfig.LuaFilenames {
		luaScriptId := gLuaScriptBuffer.getLuaScriptWithLock(luaFile)
		if luaScriptId == nil {
			customLog.PrintLogf(LOG.WarnLevel, "file %s: LUA script does not exist", luaFile)
		} else {
			LUA.CloseLuaScript(luaScriptId)
			gLuaScriptBuffer.deleteLuaScriptWithLock(luaFile)
		}
	}
}

func runAppLuaScript(luaFile, luaMainFunc string, args ...any) (bool, error) {

	luaScriptId := gLuaScriptBuffer.getLuaScriptWithLock(luaFile)
	if luaScriptId == nil {
		customLog.PrintLogf(LOG.DebugLevel, "file %s: LUA script not initialized", luaFile)
		return false, fmt.Errorf("file %s: LUA script not initialized", luaFile)
	}

	result, err := LUA.RunLuaScript(luaScriptId, luaMainFunc, args...)
	if err != nil {
		customLog.PrintLogf(LOG.WarnLevel, "Run file lua script error: %v", err)
		return false, err
	} else {
		if result == "true" {
			return true, nil
		} else {
			return false, fmt.Errorf("result of running lua script is false")
		}
	}
}

// //////////////////////////////////////////////////////////////////////
//
//	Implementation of APIs to manage several lua scripts
//
// //////////////////////////////////////////////////////////////////////
type luaScript struct {
	mutexScript sync.Mutex
	script      map[string]LUA.LuaScript
}

func New() *luaScript {
	return &luaScript{
		script: make(map[string]LUA.LuaScript),
	}
}

func (cl *luaScript) setLuaScript(key string, script_handler LUA.LuaScript) {
	cl.script[key] = script_handler
}

func (cl *luaScript) getLuaScript(key string) LUA.LuaScript {
	value, ok := cl.script[key]
	if ok {
		return value
	}
	return nil
}

func (cl *luaScript) deleteLuaScript(key string) {
	delete(cl.script, key)
}

func (cl *luaScript) setLuaScriptWithLock(key string, script_handler LUA.LuaScript) {
	cl.mutexScript.Lock()
	defer cl.mutexScript.Unlock()
	cl.setLuaScript(key, script_handler)
}

func (cl *luaScript) getLuaScriptWithLock(key string) LUA.LuaScript {
	cl.mutexScript.Lock()
	defer cl.mutexScript.Unlock()
	return cl.getLuaScript(key)
}

func (cl *luaScript) deleteLuaScriptWithLock(key string) {
	cl.mutexScript.Lock()
	defer cl.mutexScript.Unlock()
	cl.deleteLuaScript(key)
}
