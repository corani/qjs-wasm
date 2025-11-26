package main

import (
	"context"
	_ "embed"
	"log"

	"github.com/fastschema/qjs"
	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/api"
	wsp1 "github.com/tetratelabs/wazero/imports/wasi_snapshot_preview1"
)

//go:embed add/main.wasm
var addWasm []byte

func NewAdd(ctx context.Context) *wasmProxy {
	cache, err := wazero.NewCompilationCacheWithDir(".cache")
	if err != nil {
		log.Panicf("compilation cache: %v", err)
	}

	config := wazero.NewRuntimeConfig().
		WithCompilationCache(cache)

	proxy := &wasmProxy{
		ctx:     ctx,
		runtime: wazero.NewRuntimeWithConfig(ctx, config),
		modules: make(map[string]api.Module),
	}

	wsp1.MustInstantiate(ctx, proxy.runtime)

	mod, err := proxy.runtime.InstantiateWithConfig(ctx,
		addWasm,
		wazero.NewModuleConfig().
			WithStartFunctions("_initialize"))
	if err != nil {
		log.Panicf("failed to instantiate module: %v", err)
	}

	proxy.modules["add"] = mod

	// TODO: we could probably reflect on the module and dynamically create
	// proxy functions?

	return proxy
}

type wasmProxy struct {
	runtime wazero.Runtime
	modules map[string]api.Module
	ctx     context.Context
}

func (p *wasmProxy) Close() {
	for _, mod := range p.modules {
		mod.Close(p.ctx)
	}

	p.runtime.Close(p.ctx)
}

func (p *wasmProxy) Add(this *qjs.This) (*qjs.Value, error) {
	x := this.Args()[0].Uint32()
	y := this.Args()[1].Uint32()

	fn := p.modules["add"].ExportedFunction("add")

	result, err := fn.Call(p.ctx, uint64(x), uint64(y))
	if err != nil {
		log.Panicf("failed to call add: %v", err)
	}

	return this.Context().NewUint32(uint32(result[0])), nil
}
