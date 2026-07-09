package talos

import (
	"context"
	"crypto/tls"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/cosi-project/runtime/pkg/resource/meta"
	"github.com/cosi-project/runtime/pkg/safe"
	"github.com/siderolabs/talos/pkg/machinery/client"
	clientconfig "github.com/siderolabs/talos/pkg/machinery/client/config"
	"github.com/turbot/steampipe-plugin-sdk/v5/plugin"
	"github.com/turbot/steampipe-plugin-sdk/v5/plugin/transform"
)

func Plugin(ctx context.Context) *plugin.Plugin {
	p := &plugin.Plugin{
		Name:             "steampipe-plugin-talos",
		DefaultTransform: transform.FromGo().NullIfZero(),
		SchemaMode:       plugin.SchemaModeDynamic,
		ConnectionConfigSchema: &plugin.ConnectionConfigSchema{
			NewInstance: ConfigInstance,
		},
		TableMapFunc: tableMap,
	}
	return p
}

func tableMap(ctx context.Context, d *plugin.TableMapData) (map[string]*plugin.Table, error) {
	tables := map[string]*plugin.Table{
		"talos_etcd_member":         tableTalosEtcdMember(),
		"talos_resource":            tableTalosResource(),
		"talos_resource_definition": tableTalosResourceDefinition(),
		"talos_version":             tableTalosVersion(),
	}

	// Connect to the cluster and discover resource definitions to generate
	// a table per resource type (e.g. talos_blockdevice, talos_service, etc.)
	dynamicTables, err := discoverResourceTables(ctx, d)
	if err != nil {
		plugin.Logger(ctx).Warn("failed to discover dynamic resource tables, only static tables will be available", "error", err)
		return tables, nil
	}

	for name, table := range dynamicTables {
		tables[name] = table
	}

	return tables, nil
}

func discoverResourceTables(ctx context.Context, d *plugin.TableMapData) (map[string]*plugin.Table, error) {
	config := GetConfig(d.Connection)

	configPath := ""
	if config.ConfigPath != nil {
		configPath = *config.ConfigPath
	}
	if configPath == "" {
		configPath = os.Getenv("TALOSCONFIG")
	}
	if configPath == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return nil, err
		}
		configPath = filepath.Join(home, ".talos", "config")
	}
	if strings.HasPrefix(configPath, "~/") {
		home, _ := os.UserHomeDir()
		configPath = filepath.Join(home, configPath[2:])
	}

	cfg, err := clientconfig.Open(configPath)
	if err != nil {
		return nil, fmt.Errorf("error loading Talos config: %w", err)
	}

	contextName := ""
	if config.ContextName != nil {
		contextName = *config.ContextName
	}
	if contextName == "" {
		contextName = cfg.Context
	}

	configCtx, ok := cfg.Contexts[contextName]
	if !ok {
		return nil, fmt.Errorf("Talos config context %q not found", contextName)
	}

	tlsCfg, err := buildTLSConfig(configCtx)
	if err != nil {
		return nil, err
	}

	endpoints := configCtx.Endpoints
	if len(config.Nodes) > 0 {
		endpoints = config.Nodes
	}
	if len(endpoints) == 0 {
		return nil, fmt.Errorf("no endpoints configured")
	}

	c, err := client.New(ctx,
		client.WithTLSConfig(tlsCfg),
		client.WithEndpoints(endpoints[0]),
	)
	if err != nil {
		return nil, fmt.Errorf("error creating Talos client for discovery: %w", err)
	}
	defer c.Close()

	// Target the first available node
	node := endpoints[0]
	if len(configCtx.Nodes) > 0 {
		node = configCtx.Nodes[0]
	}
	nodeCtx := client.WithNode(ctx, node)

	list, err := safe.StateListAll[*meta.ResourceDefinition](nodeCtx, c.COSI)
	if err != nil {
		return nil, fmt.Errorf("error listing resource definitions: %w", err)
	}

	tables := make(map[string]*plugin.Table)

	for iter := list.Iterator(); iter.Next(); {
		rd := iter.Value().TypedSpec()

		tableName := resourceTableName(rd)
		if tableName == "" {
			continue
		}

		// Skip if it would collide with a static table
		switch tableName {
		case "talos_etcd_member", "talos_resource", "talos_resource_definition", "talos_version":
			continue
		}

		tables[tableName] = dynamicResourceTable(tableName, rd.Type, rd.DefaultNamespace, rd.DisplayType)
	}

	return tables, nil
}

// resourceTableName returns the steampipe table name for a resource definition.
// Uses the first (shortest) alias, e.g. "bd" for BlockDevices → "talos_bd".
// Falls back to the display type lowercased.
func resourceTableName(rd *meta.ResourceDefinitionSpec) string {
	name := ""
	if len(rd.Aliases) > 0 {
		name = rd.Aliases[0]
	} else if rd.DisplayType != "" {
		name = rd.DisplayType
	}

	if name == "" {
		return ""
	}

	// Sanitize to valid SQL identifier: lowercase, replace hyphens/spaces with underscores
	name = strings.ToLower(name)
	name = strings.NewReplacer("-", "_", " ", "_").Replace(name)

	return "talos_" + name
}

// buildTLSConfig is used during discovery (before the plugin's talosClient is available).
func buildTLSConfig(configCtx *clientconfig.Context) (*tls.Config, error) {
	return tlsConfigFromContext(configCtx)
}
