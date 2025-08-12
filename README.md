# Name
CSP Go Application Template

# Background
The CSP Golang App Template is a Golang based microservice template which can manage lifecycle by FSM, manage multiple mqtt clients, manage Redis and MinIO clients, manage application commands (update configuration) and manage Lua scripts.

## Supported Architectures
The following are supported (the latter two using Go cross compilation):
- `amd64`
- `arm`
- `arm64`

The architecture to build for is selected via the value of the `ARCH` environment variable.

# Links

The Go Application Template is intended to be developed in line with Go best practice and conform to
the Go project layout requirements [here](https://github.com/golang-standards/project-layout).

# Install and Setup
## Installing
Install by running the following command.


## Building

The build (and other related activities) is achieved via a set of shell scripts found in the `scripts` directory. The
scripts are configured via environment variables all of which have sensible default values (which are shown below). In
the vast majority of cases the values will not require change. To change a value simply export it into the environment
before running the scripts.

To automate the most important part of the build process a simple `Makefile` is provided with `build`, `all-build` and
`clean` targets.

The variables (and their default values are shown below).

| Variable | Description | Default Value |
|----------|-------------|---------------|
| `OS` | The value of GOOS to use | `linux` |
| `ARCH` | The value of GOARCH to use | `amd64` |
| `APPNAME` | The name of the application binary | `${APP_NAME}` |
| `VERSION` | The semantic version of the application | `1.0.0` |
| `REGISTRY` | The Docker Trusted Registry to push and pull to/from | `artifactory.apps.gevernova.net/ysfpw-docker` |
| `BUILD_IMAGE` | The name of the build container | `csp-golang:1.21-bookworm` |
| `PROTODIR` | The location of protocol buffer files | `proto` |
| `BASE_IMAGE` | The base of the application container | `alpine:3.10` |

The build is performed within a consistent environment defined by a build container. The build container can be created
using the `scripts/buildbuildcontainer` script. This script has an optional `--push` argument which can be used to push
the created build container to a registry.

This script can be further customised via the following variable:

- `BASE_BUILD_IMAGE` = `golang:1.21-bookworm`

### Building the Application

Run `scripts/buildapplication` to build the application.

The shell script `build/build.sh` is used to build the application.

### Testing the Application

Run `scripts/testapplication` to test the application.

The shell script `build/test.sh` is used to test the application.

### Containerising the Application

Run `scripts/buildcontainer` to containerise the application.

### Pushing the Application Container

Run `scripts/pushcontainer` to push the containerised application to a registry.

- You may need to authenticate with the registry for this to complete without error.

### Packaging the Application

Run `scripts/packageapplication` to package the containerised application for Predix Edge OS deployment.

### Signing the Packaged Application

Run `scripts/signpackage` to sign the packaged application for deployment on production builds of Predix Edge OS.

### Cleaning Up

Run `scripts/cleanup` to clean up the working directory.


## Propel CI/CD

Build.GE's `Propel` self service CI/CD system is used to create a Jenkins pipeline to automatically build,
unit test and deploy (to Artifactory) the Go application. To learn how to setup this facility please see the
following page: [DevOps CTT - Propel CI/CD](https://stamp.gs.ec.ge.com/confluence/x/tQjOL). The file `Jenkinsfile`
defines the build to `Jenkins` in declarative form.

# Configuration


# Usage
## Integration with Predix Edge (Development Build)

### Manual method (using Edge Agent API)

Discover the IP address of the Predix Edge OS instance to which you want to deploy the application.

Copy the application `.tar.gz` file to the Predix Edge instance; for example:
```bash
scp ./${APP_NAME}-1.0.0-amd64.tar.gz root@$IPADDR:/mnt/data/.
```
where `IPADDR` is the IP address of the target.

Login to the target using ssh and deploy the application giving it an instance identifer of `${APP_NAME}`:
```bash
cd /mnt/data
curl http://localhost/api/v1/applications \
    --unix-socket /var/run/edge-core/edge-core.sock \
    -X POST \
    -F "file=@${APP_NAME}-1.0.0-amd64.tar.gz" \
    -H "app_name: ${APP_NAME}"
```

The application can subsequently be deleted as follows:
```bash
curl http://localhost/api/v1/applications/${APP_NAME} \
    --unix-socket /var/run/edge-core/edge-core.sock \
    -X DELETE
```

### Manual method (using ssh and Edge Agent tools)

Discover the IP address of the Predix Edge OS instance to which you want to deploy the application.

Copy the application `.tar.gz` file to the Predix Edge instance; for example:
```bash
scp ./${APP_NAME}-1.0.0-amd64.tar.gz root@$IPADDR:/mnt/data/.
```
where `IPADDR` is the IP address of the target.

Login to the target using ssh and deploy the application giving it an instance identifer of `${APP_NAME}`,
note we are able to do this by remounting the root file system as read write:
```bash
mount -o rw,remount /
mv /mnt/data/${APP_NAME}.tar.gz /opt/application-system-containers/${APP_NAME}.tar.gz
docker stack rm ${APP_NAME}
set -o allexport
. /opt/edge-agent/edge-agent-environment
set +o allexport
sleep 5
/opt/edge-agent/app-deploy ${APP_NAME} /opt/application-system-containers/${APP_NAME}.tar.gz
```

The application can subsequently be deleted as follows:
```bash
/opt/edge-agent/app-delete --appInstanceId=${APP_NAME}
```
## LUA Module
The template includes a example.lua file to be taken as reference. This lua script is run at FSM SettingsActivation state to show how to execute a lua script.

The steps to add a lua script are:
Step 1 - Create a lua file and save it in the /lua folder.
Step 2 - Add the new lua script to the "appLuaConfig" parameter of the config-app.json configuration file:
    - luaFilenames slice contains the list of the lua script file names.
    - luaMainFuncNames slice contains the name of the entry function of each lua script file.
Step 3 - Run the lua script using the API of the appLuaManager:
    func runAppLuaScript(luaFile, luaMainFunc string, args ...any) (bool, error), where:
    - luaFile - the name of the lua script file.
    - luaMainFunc - the name of the entry function in the lua script file.
    - args - the arguments of the entry function of the lua script to run.

NOTE - Current lua wrapper only supports:
    - For input arguments: types must be "string" or "[]string".
    - For return values: first one is boolean and second one error

## Callbacks Modules
The template includes callbacks to allow each application to perform actions on:
- FSM states: there is one callback for each FSM state
- Application command
    - Management of specific application commands
    - Management of specific application package commands
    - Non-JSON file validation process for the configuration update command

To use these callbacks, the application specific must:
- config-app-json - Enable callbacks parameter
- customCallbacks.go - Complete the implementation of the callbacks

## IO Modules
There are several clients that communicate the application for input and output information:
- MQTT Clients
- Redis clients
- MinIO client

## Finite State Machine
The main process of the template runs as a Finite State Machine (FSM), this will manage the times of the application loading configuration files, managing I/O clients and safely stopping the application when it is required. The diagram of the FSM is the one seen in below figure:
![CSP-GoAppTemplate-FSM-Diagram_v2](https://github.apps.gevernova.net/GS-GA-CTT/CSP-App-Go-Template/assets/4318/5812f20f-58a5-45e7-bc9e-afd3ef1eb216)

# Security
## Signing Tools


# API
N/A

# More Informations
## Go Modules

The build assumes the use of Go modules (which will be the default for all Go builds as of Go 1.13).
If you remove dependencies run `go mod tidy` to remove modules no longer needed. The Go module mechanism uses two files `go.mod` and `go.sum` which should be committed each time they change.

For more details about Go modules see [here](https://golang.org/ref/mod).


# Working Together
Get Help:

File Issues:

Image Update:

# Contribute
Please refer to the [CONTRIBUTING.md] file
for information about how to get involved. We welcome issues, questions, and pull requests.

# Maintainers
George ZHAO: george.zhao1@ge.com (Maintainer)

