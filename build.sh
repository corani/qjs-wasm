#!/bin/bash
mkdir -p bin
go generate ./...
go build -o bin/server ./server/
