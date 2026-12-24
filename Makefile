VERSION := 1.0
REPO := jcostabe
NAME := go-demo-3
MAIN := ./cmd/go-demo-3/main.go
CURRENT_PATH := .
EXTERNAL_PORT := "8080"
INTERNAL_PORT := "8080"
CONTAINER_TOOL ?= podman

.DEFAULT_GOAL := build

.PHONY: build_go run_go build push run delete clean


build_go:
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-w -s" -o /out/main ${MAIN}

run_go:
	go run ${MAIN}

build:
	${CONTAINER_TOOL} build -t ${REPO}\/${NAME}\:${VERSION} ${CURRENT_PATH}

push:
	${CONTAINER_TOOL} push ${REPO}\/${NAME}\:${VERSION}

run:
	${CONTAINER_TOOL} run -d --name ${NAME} -p ${EXTERNAL_PORT}:${INTERNAL_PORT} --volume ${PWD}/config:/config ${REPO}\/${NAME}\:${VERSION}

delete:
	${CONTAINER_TOOL} rm -f ${NAME}

clean:
	rm -f main
