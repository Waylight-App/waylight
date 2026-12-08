package main

import (
	"waylight/internal/modules"
	"waylight/internal/modules/reverseproxy"
)

func init() {
	registerModule("reverseproxy", func(d moduleDeps) modules.Module {
		return reverseproxy.New(d.out.integration, d.connections, d.clock)
	})
}
