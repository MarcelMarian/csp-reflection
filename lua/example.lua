-- Customizing application management by Lua for Go
-- Example management
-- Type of Arguments: string, []string


local json = require("json")

local config_app_file =     "/data/config/config-app.json"
local appLuaConfigName =    "appLuaConfig"

-- Read an entire file.
function readall(filename)
	local fh = assert(io.open(filename, "r"))
	local contents = assert(fh:read("*a"))
	fh:close()
	return contents
end


-- Function for example check
function exampleCheck(stringList, name)

--[[ ***** Open the json file *****	--]]
	filecontent = readall(config_app_file)
	print("**** Content read from json file: ****")
	print(filecontent)

--[[ ***** Parse the json file ***** --]]
	local fileparse = assert(json.decode(filecontent))

--[[ ***** Print data from the json file ***** --]]
	print("**** Application LUA files are: ****")
	for index=1, #fileparse[appLuaConfigName].luaFilenames do
		print('\t', fileparse[appLuaConfigName].luaFilenames[index])
	end

--[[ ***** Print input data from exampleCheck() ***** --]]
    print("**** Input data: ****")
	print(os.date('%Y-%m-%d %H:%M:%S'), 'LUA input PermissionList Length:\t',#stringList)
	for idx=1, #stringList do
		print( 'LUA input slice:\t',stringList[idx])
	end
	print( 'LUA input name:\t',name)

    return "true"
end
