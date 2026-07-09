package main

import (
	"github.com/turbot/steampipe-plugin-sdk/v5/plugin"
	"github.com/upmind/steampipe-plugin-talos/talos"
)

func main() {
	plugin.Serve(&plugin.ServeOpts{PluginFunc: talos.Plugin})
}
