package main

import (
	"waylight/internal/modules"
	"waylight/internal/modules/downloads"
)

func init() {
	registerModule("downloads", func(d moduleDeps) modules.Module {
		return downloads.New(d.out.integration, d.connections, d.clock)
	})
}
