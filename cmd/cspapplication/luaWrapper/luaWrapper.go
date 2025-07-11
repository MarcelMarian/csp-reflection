package luaWrapper

import (
	"fmt"
	"reflect"

	json "github.com/layeh/gopher-json"
	lua "github.com/yuin/gopher-lua"
)

type LuaScript *lua.LState

func CreateLuaScript(code string) (*lua.LState, error) {
	// Creates a new LUA state
	L := lua.NewState(lua.Options{
		RegistrySize:        1024 * 4,   // this is the initial size of the registry
		RegistryMaxSize:     1024 * 128, // this is the maximum size that the registry can grow to. If set to `0` (the default) then the registry will not auto grow
		RegistryGrowStep:    32,         // this is how much to step up the registry by each time it runs out of space. The default is `32`.
		CallStackSize:       64,         // this is the maximum callstack size of this LState
		MinimizeStackMemory: true,       // Defaults to `false` if not specified. If set, the callstack will auto grow and shrink as needed up to a max of `CallStackSize`. If not set, the callstack will be fixed at `CallStackSize`.
	})

	// Adds json to the given Lua state's package.preload table
	json.Preload(L)

	// Push the function to the runtime and Initialize by calling the script
	if err := L.DoString(code); err != nil {
		L.Close()
		return nil, err
	}

	return L, nil
}

func CloseLuaScript(ls *lua.LState) {
	if ls != nil {
		ls.Close()
	}
}

func RunLuaScript(ls *lua.LState, luaMainFunc string, args ...any) (string, error) {
	if ls == nil {
		return "", fmt.Errorf("ERR: RunLuaScript - lua script is nil")
	}

	// Push the arguments into the state
	ls.Push(ls.GetGlobal(luaMainFunc))
	for _, arg := range args {
		argLValue, err := getLValue(ls, arg)
		if err != nil {
			return "", err
		}
		ls.Push((argLValue))
	}

	// Call the main function (CallByParam with NRet=1 and Protect=true)
	if err := ls.PCall(len(args), 1, nil); err != nil {
		return "", err
	}

	// Pop the returned value
	result := ls.Get(-1)
	ls.Pop(1) // remove received value

	if str, ok := result.(lua.LString); ok {
		return string(str), nil
	}
	return "", fmt.Errorf("ERR: returned value from LUA script of type %v not supported. String required", result.Type())
}

func getLValue(ls *lua.LState, data any) (lua.LValue, error) {
	if data == nil {
		return lua.LNil, fmt.Errorf("argument to run the Lua script cannot be nil")
	}
	if lval, ok := data.(lua.LValue); ok {
		return lval, nil
	}

	switch val := reflect.ValueOf(data); val.Kind() {
	case reflect.String:
		//println("---- getLValue data is reflect.String:  ", val.String())
		return lua.LString(val.String()), nil

	case reflect.Slice:
		if val.IsNil() {
			return lua.LNil, fmt.Errorf("argument of slice type to run the Lua script is nil")
		}

		switch v := val.Interface().(type) {
		case []string:
			tbl := ls.CreateTable(len(v)+4, 0)
			for _, item := range v {
				tbl.Append(lua.LString(item))
				//println("---- getLValue data is reflect.Slice / []string:  ", item)
			}
			return tbl, nil

		default:
			return lua.LNil, fmt.Errorf("data type %T is not supported as argument to run the Lua script", v)
		}

	default:
		return lua.LNil, fmt.Errorf("data type %d is NOT supported as argument to run the Lua script", val.Kind())
	}
}
