package main

import (
	"waylight/internal/modules"
	"waylight/internal/modules/uptimekuma"
)

func init() {
	registerModule("uptimekuma", func(d moduleDeps) modules.Module {
		return uptimekuma.New(d.out.integration, d.connections, d.clock)
	})
}
