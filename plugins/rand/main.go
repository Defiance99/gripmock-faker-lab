package main

import (
	"math/rand"
	"sync"
	"time"

	"github.com/bavix/gripmock/v3/pkg/plugins"
)

var (
	rng   = rand.New(rand.NewSource(time.Now().UnixNano()))
	rngMu sync.Mutex
)

func Register(reg plugins.Registry) {
	reg.AddPlugin(
		plugins.PluginInfo{
			Name:         "rand",
			Version:      "v1.0.0",
			Kind:         "external",
			Capabilities: []string{"template-funcs"},
		},
		[]plugins.SpecProvider{
			plugins.Specs(
				plugins.FuncSpec{
					Name:        "randInt",
					Fn:          randInt,
					Description: "Random int in inclusive range [min,max]",
				},
				plugins.FuncSpec{
					Name:        "randBool",
					Fn:          randBool,
					Description: "Random boolean value",
				},
			),
		},
	)
}

func randInt(min, max int) int {
	if max < min {
		min, max = max, min
	}
	if min == max {
		return min
	}

	rngMu.Lock()
	defer rngMu.Unlock()

	return min + rng.Intn(max-min+1)
}

func randBool() bool {
	rngMu.Lock()
	defer rngMu.Unlock()

	return rng.Intn(2) == 1
}
