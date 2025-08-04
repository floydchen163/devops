BUILD_ENV := CGO_ENABLED=0
BUILD=`date +%FT%T%z`
BIN_NAME=devops
BIN_SCHEDULER_NAME=devops-scheduler

setup:
	mkdir -p build/linux
	mkdir -p build/osx

clean:
	rm -rf build

build-front:
	cd console-fe && yarn build && cd ..

setup:
	go mod tidy

build-linux-scheduler: setup
	${BUILD_ENV} GOARCH=amd64 GOOS=linux go build -o build/linux/${BIN_SCHEDULER_NAME} cmd/scheduler.go

build-linux: setup
	${BUILD_ENV} GOARCH=amd64 GOOS=linux go build -o build/linux/${BIN_NAME} main.go
	cp -rf dist build/linux
	cp -r bootstrap.yml build/linux

build-osx: setup build-front
	${BUILD_ENV} GOARCH=amd64 GOOS=darwin go build ${LDFLAGS} -o build/osx/${BIN_NAME} main.go
	cp -rf dist build/osx
	cp -r bootstrap.yml build/osx

.PHONY: all clean setup build-linux

all: clean setup build-linux build-linux-scheduler