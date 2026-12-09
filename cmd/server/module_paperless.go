package main

import (
	"waylight/internal/modules"
	"waylight/internal/modules/paperless"
)

func init() {
	registerModule("paperless", func(d moduleDeps) modules.Module {
		return paperless.New(d.out.integration, d.connections, d.clock)
	})
}
