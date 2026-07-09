package talos

import (
	"github.com/turbot/steampipe-plugin-sdk/v5/plugin"
)

type talosConfig struct {
	ConfigPath  *string  `hcl:"config_path"`
	ContextName *string  `hcl:"context_name"`
	Nodes       []string `hcl:"nodes,optional"`
}

func ConfigInstance() interface{} {
	return &talosConfig{}
}

func GetConfig(connection *plugin.Connection) talosConfig {
	if connection == nil || connection.Config == nil {
		return talosConfig{}
	}
	config, _ := connection.Config.(talosConfig)
	return config
}
