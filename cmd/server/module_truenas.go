package main

import (
	"waylight/internal/modules"
	"waylight/internal/modules/truenas"
)

func init() {
	registerModule("truenas", func(d moduleDeps) modules.Module {
		return truenas.New(d.out.dialTLS, d.connections, d.clock)
	})
}
