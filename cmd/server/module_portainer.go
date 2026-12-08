package main

import (
	"waylight/internal/modules"
	"waylight/internal/modules/portainer"
)

func init() {
	registerModule("portainer", func(d moduleDeps) modules.Module {
		return portainer.New(d.out.integration, d.out.pinned, d.connections, d.clock)
	})
}
