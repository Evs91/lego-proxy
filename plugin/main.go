package main

import (
	"github.com/traefik/genconf/dynamic"
	"github.com/traefik/genconf/dynamic/tls")

func main() {
	plugin.Serve(&plugin.ServeConfig{
		Provider: &ACMEProxyProvider{},
	})
}
