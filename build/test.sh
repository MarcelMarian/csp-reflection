#!/bin/bash

# Copyright 2016 The Kubernetes Authors.
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
#     http://www.apache.org/licenses/LICENSE-2.0
#
# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.

set -euo pipefail

git config --global --add safe.directory /src

export CGO_ENABLED=0
export GO111MODULE=on
export GOFLAGS="-mod=mod"

TARGETS=$(for d in "$@"; do echo ./$d/...; done)

go install github.com/jstemmer/go-junit-report/v2@latest
go install github.com/boumenot/gocover-cobertura@latest
export GOPATH="$HOME/go"
export PATH="$PATH:$GOPATH/bin"
mkdir -p ./tests/functional_tests/reports

echo "Running tests:"
go test $(go list ./... ) -installsuffix "static" ${TARGETS} -coverprofile=coverage.out -o ./
go test $(go list ./... ) -coverprofile=coverage.out -o ./
gocover-cobertura < coverage.out > ./coverage.xml
go test $(go list ./... ) -json 2>&1 | go-junit-report -parser gojson > ./tests/functional_tests/reports/unit_test_report.xml


echo -n "Checking gofmt: "
ERRS=$(find "$@" -type f -name \*.go | xargs gofmt -l 2>&1 || true)
if [ -n "${ERRS}" ]; then
    echo "FAIL - the following files need to be gofmt'ed:"
    for e in ${ERRS}; do
        echo "    $e"
    done
    echo
    exit 1
fi
echo "PASS"

echo -n "Checking go vet: "
ERRS=$(go vet $(go list ./... ) 2>&1 || true)
if [ -n "${ERRS}" ]; then
    echo "FAIL"
    echo "${ERRS}"
    echo
    exit 1
fi
echo "PASS"
