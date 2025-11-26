package main

//go:generate env GOOS=wasip1 GOARCH=wasm go build -buildmode=c-shared -o main.wasm

//go:wasmexport add
func add(x, y uint32) uint32 {
	return x + y
}

// main is required for the `wasi` target, even if it isn't used.
func main() {}
