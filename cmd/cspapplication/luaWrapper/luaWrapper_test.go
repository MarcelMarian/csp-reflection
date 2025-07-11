package luaWrapper

import (
	"reflect"
	"testing"

	lua "github.com/yuin/gopher-lua"
)

func TestCreateLuaScript(t *testing.T) {
	code := `
        function testFunc()
            return "Hello, World!"
        end
    `
	L, err := CreateLuaScript(code)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	defer CloseLuaScript(L)

	if L == nil {
		t.Fatalf("Expected Lua state to be created")
	}
}

func TestRunLuaScript(t *testing.T) {
	code := `
        function testFunc()
            return "Hello, World!"
        end
    `
	L, err := CreateLuaScript(code)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	defer CloseLuaScript(L)

	result, err := RunLuaScript(L, "testFunc")
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	expected := "Hello, World!"
	if result != expected {
		t.Fatalf("Expected result to be %s, got %s", expected, result)
	}
}

func TestRunLuaScriptWithArgs(t *testing.T) {
	code := `
        function testFunc(arg1, arg2)
            return arg1 .. " " .. arg2
        end
    `
	L, err := CreateLuaScript(code)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	defer CloseLuaScript(L)

	result, err := RunLuaScript(L, "testFunc", "Hello", "World")
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	expected := "Hello World"
	if result != expected {
		t.Fatalf("Expected result to be %s, got %s", expected, result)
	}
}

func TestGetLValue(t *testing.T) {
	L := lua.NewState()
	defer L.Close()

	tests := []struct {
		input    any
		expected lua.LValue
	}{
		{"testString", lua.LString("testString")},
		{[]string{"item1", "item2"}, func() lua.LValue {
			tbl := L.CreateTable(2, 0)
			tbl.Append(lua.LString("item1"))
			tbl.Append(lua.LString("item2"))
			return tbl
		}()},
	}

	for _, test := range tests {
		result, err := getLValue(L, test.input)
		if err != nil {
			t.Fatalf("Expected no error, got %v", err)
		}

		if !reflect.DeepEqual(result, test.expected) {
			t.Fatalf("Expected %v, got %v", test.expected, result)
		}
	}
}
