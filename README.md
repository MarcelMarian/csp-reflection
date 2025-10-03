# Name
CSP-REFLECTION

# Background
The app is a Golang based microservice implementing a gRPC server application exposing it's services and methods using gRPC Reflection module.

## Supported Architectures
The following are supported (the latter two using Go cross compilation):
- `amd64`
- `arm`
- `arm64`

The architecture to build for is selected via the value of the `ARCH` environment variable.

# Links

The Go Application is intended to be developed in line with Go best practice and conform to
the Go project layout requirements [here](https://github.com/golang-standards/project-layout).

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

- `BASE_BUILD_IMAGE` = `golang:1.24-bookworm`

### Building the Application

Run `scripts/buildapplication` to build the application.

The shell script `build/build.sh` is used to build the application.

### Testing the Application

Run `scripts/testapplication` to test the application.

The shell script `build/test.sh` is used to test the application.

### Containerising the Application

Run `scripts/buildcontainer` to containerise the application.
