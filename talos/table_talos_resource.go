package talos

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/cosi-project/runtime/pkg/resource"
	client "github.com/siderolabs/talos/pkg/machinery/client"
	"github.com/turbot/steampipe-plugin-sdk/v5/grpc/proto"
	"github.com/turbot/steampipe-plugin-sdk/v5/plugin"
	"github.com/turbot/steampipe-plugin-sdk/v5/plugin/transform"
	yamlv4 "go.yaml.in/yaml/v4"
)

func tableTalosResource() *plugin.Table {
	return &plugin.Table{
		Name:        "talos_resource",
		Description: "Generic COSI resources from Talos nodes. Covers all resource types including services, volumes, routes, addresses, hardware, and more.",
		List: &plugin.ListConfig{
			Hydrate: listResources,
			KeyColumns: plugin.KeyColumnSlice{
				{Name: "type", Require: plugin.Required},
				{Name: "namespace", Require: plugin.Optional},
				{Name: "node", Require: plugin.Optional},
			},
		},
		Get: &plugin.GetConfig{
			KeyColumns: plugin.AllColumns([]string{"type", "id"}),
			Hydrate:    getResource,
		},
		Columns: []*plugin.Column{
			{Name: "node", Type: proto.ColumnType_STRING, Description: "The node the resource is from.", Transform: transform.FromField("Node")},
			{Name: "namespace", Type: proto.ColumnType_STRING, Description: "The resource namespace.", Transform: transform.FromField("Namespace")},
			{Name: "type", Type: proto.ColumnType_STRING, Description: "The resource type.", Transform: transform.FromField("Type")},
			{Name: "id", Type: proto.ColumnType_STRING, Description: "The resource ID.", Transform: transform.FromField("Id")},
			{Name: "version", Type: proto.ColumnType_STRING, Description: "The resource version.", Transform: transform.FromField("Version")},
			{Name: "phase", Type: proto.ColumnType_STRING, Description: "The resource phase (running, teardown).", Transform: transform.FromField("Phase")},
			{Name: "owner", Type: proto.ColumnType_STRING, Description: "The resource owner.", Transform: transform.FromField("Owner")},
			{Name: "created", Type: proto.ColumnType_TIMESTAMP, Description: "When the resource was created.", Transform: transform.FromField("Created")},
			{Name: "updated", Type: proto.ColumnType_TIMESTAMP, Description: "When the resource was last updated.", Transform: transform.FromField("Updated")},
			{Name: "labels", Type: proto.ColumnType_JSON, Description: "The resource labels.", Transform: transform.FromField("Labels")},
			{Name: "annotations", Type: proto.ColumnType_JSON, Description: "The resource annotations.", Transform: transform.FromField("Annotations")},
			{Name: "finalizers", Type: proto.ColumnType_JSON, Description: "The resource finalizers.", Transform: transform.FromField("Finalizers")},
			{Name: "spec", Type: proto.ColumnType_JSON, Description: "The resource spec as JSON.", Transform: transform.FromField("Spec")},
		},
	}
}

type resourceRow struct {
	Node        string
	Namespace   string
	Type        string
	Id          string
	Version     string
	Phase       string
	Owner       string
	Created     string
	Updated     string
	Labels      map[string]string
	Annotations map[string]string
	Finalizers  []string
	Spec        interface{}
}

// resourceToRow converts a COSI resource to a row. The userType and userNS
// parameters are the original values from the user's WHERE clause — we use
// these instead of the canonical COSI type/namespace so that Steampipe's
// KeyColumn post-filtering doesn't discard rows (e.g. user queries "bd"
// but COSI returns type "BlockDevices.block.talos.dev").
func resourceToRow(r resource.Resource, node, userType, userNS string) *resourceRow {
	md := r.Metadata()

	ns := userNS
	if ns == "" {
		ns = md.Namespace()
	}
	typ := userType
	if typ == "" {
		typ = md.Type()
	}

	row := &resourceRow{
		Node:      node,
		Namespace: ns,
		Type:      typ,
		Id:        md.ID(),
		Version:   md.Version().String(),
		Phase:     md.Phase().String(),
		Owner:     md.Owner(),
	}

	if !md.Created().IsZero() {
		row.Created = md.Created().UTC().Format("2006-01-02T15:04:05Z")
	}
	if !md.Updated().IsZero() {
		row.Updated = md.Updated().UTC().Format("2006-01-02T15:04:05Z")
	}

	// Extract labels
	if labels := md.Labels(); labels != nil {
		raw := labels.Raw()
		if len(raw) > 0 {
			row.Labels = raw
		}
	}

	// Extract annotations
	if annotations := md.Annotations(); annotations != nil {
		raw := annotations.Raw()
		if len(raw) > 0 {
			row.Annotations = raw
		}
	}

	// Extract finalizers
	if finalizers := md.Finalizers(); finalizers != nil {
		if f := *finalizers; len(f) > 0 {
			row.Finalizers = f
		}
	}

	// Extract spec as JSON-compatible data
	row.Spec = specToJSON(r)

	return row
}

// specToJSON converts the resource spec to a JSON-compatible map.
// The COSI protobuf spec uses go.yaml.in/yaml/v4 (libyaml) for marshaling,
// so we must use that library to get clean YAML, then unmarshal to a generic map.
func specToJSON(r resource.Resource) interface{} {
	specBytes, err := yamlv4.Marshal(r.Spec())
	if err != nil {
		return nil
	}

	var specMap interface{}
	if err := yamlv4.Unmarshal(specBytes, &specMap); err != nil {
		return nil
	}

	return specMap
}

func listResources(ctx context.Context, d *plugin.QueryData, _ *plugin.HydrateData) (interface{}, error) {
	c, err := getClient(ctx, d)
	if err != nil {
		return nil, err
	}

	typ := d.EqualsQualString("type")
	if typ == "" {
		return nil, nil
	}

	// Resolve type/namespace targeting a single node (COSI doesn't support multi-node proxy)
	nodes := getTargetNodes(d, c)
	if len(nodes) == 0 {
		return nil, fmt.Errorf("no target nodes configured")
	}
	resolveCtx := client.WithNode(ctx, nodes[0])
	ns, resolvedType, err := resolveResource(resolveCtx, c, d.EqualsQualString("namespace"), typ)
	if err != nil {
		return nil, err
	}

	// The COSI state client queries one node at a time (unlike the machine API which
	// aggregates across nodes). We iterate per node to get resources from each one
	// and tag rows with the node address.
	md := resource.NewMetadata(ns, resolvedType, "", resource.VersionUndefined)

	for _, node := range nodes {
		nodeCtx := client.WithNode(ctx, node)

		items, err := c.COSI.List(nodeCtx, &md)
		if err != nil {
			plugin.Logger(ctx).Warn("error listing resources on node", "node", node, "error", err)
			continue
		}

		for _, item := range items.Items {
			d.StreamListItem(ctx, resourceToRow(item, node, typ, d.EqualsQualString("namespace")))
		}
	}
	return nil, nil
}

func getResource(ctx context.Context, d *plugin.QueryData, _ *plugin.HydrateData) (interface{}, error) {
	c, err := getClient(ctx, d)
	if err != nil {
		return nil, err
	}

	typ := d.EqualsQualString("type")
	id := d.EqualsQualString("id")
	if typ == "" || id == "" {
		return nil, nil
	}

	nodes := getTargetNodes(d, c)
	if len(nodes) == 0 {
		return nil, fmt.Errorf("no target nodes configured")
	}

	// COSI requires a single node target
	node := nodes[0]
	nodeCtx := client.WithNode(ctx, node)

	ns, resolvedType, err := resolveResource(nodeCtx, c, d.EqualsQualString("namespace"), typ)
	if err != nil {
		return nil, err
	}

	md := resource.NewMetadata(ns, resolvedType, id, resource.VersionUndefined)

	r, err := c.COSI.Get(nodeCtx, &md)
	if err != nil {
		return nil, err
	}
	return resourceToRow(r, node, typ, d.EqualsQualString("namespace")), nil
}

// Ensure json package is used (for potential future use with spec marshaling)
var _ = json.Marshal
