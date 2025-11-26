package main

import (
	"context"
	_ "embed"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/fastschema/qjs"
)

func must[T any](val T, err error) T {
	if err != nil {
		log.Fatalf("Error: %v", err)
	}
	return val
}

//go:embed handlers.js
var script string

func getHostname(this *qjs.This) (*qjs.Value, error) {
	return this.Context().
		NewString(must(os.Hostname())), nil
}

func main() {
	ctx := context.Background()

	add := NewAdd(ctx)
	defer add.Close()

	options := qjs.Option{
		CacheDir: ".cache",
		Context:  ctx,
	}

	rt := must(qjs.New(options))
	defer rt.Close()

	rtc := rt.Context()

	// Precompile the script to bytecode
	byteCode := must(rtc.Compile("script.js", qjs.Code(script), qjs.TypeModule()))

	// Use a pool of runtimes for concurrent requests
	pool := qjs.NewPool(3, options, func(r *qjs.Runtime) error {
		rtc := r.Context()
		rtc.SetFunc("getHostname", getHostname)
		rtc.SetFunc("myAdd", add.Add)

		results := must(rtc.Eval("script.js", qjs.Bytecode(byteCode), qjs.TypeModule()))

		// Store the exported functions in the global object for easy access
		rtc.Global().SetPropertyStr("handlers", results)

		return nil
	})

	// Register HTTP handlers based on JS functions
	val := must(rtc.Eval("script.js", qjs.Bytecode(byteCode), qjs.TypeModule()))
	methodNames := must(val.GetOwnPropertyNames())
	val.Free()

	for _, methodName := range methodNames {
		http.HandleFunc("/"+methodName, func(w http.ResponseWriter, r *http.Request) {
			runtime := must(pool.Get())
			defer pool.Put(runtime)

			// Collect a map of arguments
			// TODO: Match parameters based on actual function arguments, instead of
			// requiring a single map.
			args := runtime.Context().NewMap()
			defer args.Free()

			for k, v := range r.URL.Query() {
				// TODO: Typechecking, instead of assuming it's a string?
				arg := runtime.Context().NewString(v[0])
				defer arg.Free()

				args.SetPropertyStr(k, arg)
			}

			// Call the corresponding JS function
			handlers := runtime.Context().Global().GetPropertyStr("handlers")

			result := must(handlers.InvokeJS(methodName, args.Value))
			defer result.Free()

			_, _ = fmt.Fprint(w, result.String())
		})
	}

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprintf(w, "Hello from Go's HTTP server!")
	})

	log.Println("Server listening on :8080")

	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatalf("Server error: %v\n", err)
	}
}
