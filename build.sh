#!/bin/bash
GOOS=wasip1 GOARCH=wasm go build -buildmode=c-shared -o server/add/main.wasm ./server/add/
mkdir -p bin
go build -o bin/server ./server/
