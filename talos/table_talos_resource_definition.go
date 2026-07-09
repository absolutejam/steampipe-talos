package talos

import (
	"context"
	"fmt"

	"github.com/cosi-project/runtime/pkg/resource"
	"github.com/cosi-project/runtime/pkg/resource/meta"
	"github.com/cosi-project/runtime/pkg/safe"
	client "github.com/siderolabs/talos/pkg/machinery/client"
	"github.com/turbot/steampipe-plugin-sdk/v5/grpc/proto"
	"github.com/turbot/steampipe-plugin-sdk/v5/plugin"
	"github.com/turbot/steampipe-plugin-sdk/v5/plugin/transform"
	yaml "go.yaml.in/yaml/v4"
)

func tableTalosResourceDefinition() *plugin.Table {
	return &plugin.Table{
		Name:        "talos_resource_definition",
		Description: "Resource definitions available on Talos nodes. Use this table to discover resource types and their default namespaces for querying via talos_resource.",
		List: &plugin.ListConfig{
			Hydrate: listResourceDefinitions,
			KeyColumns: plugin.KeyColumnSlice{
				{Name: "node", Require: plugin.Optional},
			},
		},
		Get: &plugin.GetConfig{
			KeyColumns: plugin.SingleColumn("type"),
			Hydrate:    getResourceDefinition,
		},
		Columns: []*plugin.Column{
			{Name: "node", Type: proto.ColumnType_STRING, Description: "The node the resource definition is from.", Transform: transform.FromField("Node")},
			{Name: "type", Type: proto.ColumnType_STRING, Description: "The canonical resource type (e.g. services.v1alpha1.talos.dev).", Transform: transform.FromField("Type")},
			{Name: "display_type", Type: proto.ColumnType_STRING, Description: "The human-readable resource type name.", Transform: transform.FromField("DisplayType")},
			{Name: "default_namespace", Type: proto.ColumnType_STRING, Description: "The default namespace for this resource type. Use this value as the namespace column in talos_resource queries.", Transform: transform.FromField("DefaultNamespace")},
			{Name: "aliases", Type: proto.ColumnType_JSON, Description: "Human-readable aliases for the resource type.", Transform: transform.FromField("Aliases")},
			{Name: "all_aliases", Type: proto.ColumnType_JSON, Description: "All aliases for automatic matching.", Transform: transform.FromField("AllAliases")},
			{Name: "sensitivity", Type: proto.ColumnType_STRING, Description: "The sensitivity level of the resource type. Empty means non-sensitive.", Transform: transform.FromField("Sensitivity")},
		},
	}
}

type resourceDefinitionRow struct {
	Node             string
	Type             string
	DisplayType      string
	DefaultNamespace string
	Aliases          []string
	AllAliases       []string
	Sensitivity      string
}

func listResourceDefinitions(ctx context.Context, d *plugin.QueryData, _ *plugin.HydrateData) (interface{}, error) {
	c, err := getClient(ctx, d)
	if err != nil {
		return nil, err
	}

	// Resource definitions are cluster-global; target a single node
	nodes := getTargetNodes(d, c)
	if len(nodes) == 0 {
		return nil, fmt.Errorf("no target nodes configured")
	}
	ctx = client.WithNode(ctx, nodes[0])
	node := d.EqualsQualString("node")

	// Try typed list first
	list, err := safe.StateListAll[*meta.ResourceDefinition](ctx, c.COSI)
	if err == nil {
		for iter := list.Iterator(); iter.Next(); {
			rd := iter.Value()
			spec := rd.TypedSpec()
			d.StreamListItem(ctx, &resourceDefinitionRow{
				Node:             node,
				Type:             spec.Type,
				DisplayType:      spec.DisplayType,
				DefaultNamespace: spec.DefaultNamespace,
				Aliases:          spec.Aliases,
				AllAliases:       spec.AllAliases,
				Sensitivity:      string(spec.Sensitivity),
			})
		}
		return nil, nil
	}

	// Fallback: use untyped COSI List with YAML extraction
	md := resource.NewMetadata(meta.NamespaceName, meta.ResourceDefinitionType, "", resource.VersionUndefined)
	items, listErr := c.COSI.List(ctx, &md)
	if listErr != nil {
		return nil, listErr
	}

	for _, item := range items.Items {
		row := rdFromResource(item, node)
		if row != nil {
			d.StreamListItem(ctx, row)
		}
	}
	return nil, nil
}

func getResourceDefinition(ctx context.Context, d *plugin.QueryData, _ *plugin.HydrateData) (interface{}, error) {
	typ := d.EqualsQualString("type")
	if typ == "" {
		return nil, nil
	}

	c, err := getClient(ctx, d)
	if err != nil {
		return nil, err
	}

	nodes := getTargetNodes(d, c)
	if len(nodes) == 0 {
		return nil, fmt.Errorf("no target nodes configured")
	}
	nodeCtx := client.WithNode(ctx, nodes[0])
	node := d.EqualsQualString("node")

	// The resource ID for a resource definition is its type
	md := resource.NewMetadata(meta.NamespaceName, meta.ResourceDefinitionType, typ, resource.VersionUndefined)
	r, getErr := c.COSI.Get(nodeCtx, &md)
	if getErr != nil {
		return nil, getErr
	}

	return rdFromResource(r, node), nil
}

// rdFromResource extracts resource definition fields from an untyped COSI resource via YAML.
func rdFromResource(r resource.Resource, node string) *resourceDefinitionRow {
	yamlData, err := resource.MarshalYAML(r)
	if err != nil {
		return &resourceDefinitionRow{
			Node: node,
			Type: r.Metadata().ID(),
		}
	}

	yamlBytes, err := yaml.Marshal(yamlData)
	if err != nil {
		return &resourceDefinitionRow{
			Node: node,
			Type: r.Metadata().ID(),
		}
	}

	var full map[string]interface{}
	if err := yaml.Unmarshal(yamlBytes, &full); err != nil {
		return &resourceDefinitionRow{
			Node: node,
			Type: r.Metadata().ID(),
		}
	}

	spec, ok := full["spec"].(map[string]interface{})
	if !ok {
		return &resourceDefinitionRow{
			Node: node,
			Type: r.Metadata().ID(),
		}
	}

	row := &resourceDefinitionRow{
		Node: node,
	}

	if v, ok := spec["type"].(string); ok {
		row.Type = v
	}
	if v, ok := spec["displayType"].(string); ok {
		row.DisplayType = v
	}
	if v, ok := spec["defaultNamespace"].(string); ok {
		row.DefaultNamespace = v
	}
	if v, ok := spec["sensitivity"].(string); ok {
		row.Sensitivity = v
	}
	if v, ok := spec["aliases"].([]interface{}); ok {
		for _, a := range v {
			if s, ok := a.(string); ok {
				row.Aliases = append(row.Aliases, s)
			}
		}
	}
	if v, ok := spec["allAliases"].([]interface{}); ok {
		for _, a := range v {
			if s, ok := a.(string); ok {
				row.AllAliases = append(row.AllAliases, s)
			}
		}
	}

	return row
}
