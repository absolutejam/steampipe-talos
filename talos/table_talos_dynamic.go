package talos

import (
	"context"
	"fmt"

	"github.com/cosi-project/runtime/pkg/resource"
	client "github.com/siderolabs/talos/pkg/machinery/client"
	"github.com/turbot/steampipe-plugin-sdk/v5/grpc/proto"
	"github.com/turbot/steampipe-plugin-sdk/v5/plugin"
	"github.com/turbot/steampipe-plugin-sdk/v5/plugin/transform"
)

// dynamicResourceTable creates a Steampipe table for a specific COSI resource type.
// The resource type and namespace are baked into the table — no need for WHERE type = '...'.
func dynamicResourceTable(tableName, resourceType, defaultNamespace, displayType string) *plugin.Table {
	return &plugin.Table{
		Name:        tableName,
		Description: fmt.Sprintf("%s resources from Talos nodes (%s).", displayType, resourceType),
		List: &plugin.ListConfig{
			Hydrate:    listDynamicResources(resourceType, defaultNamespace),
			KeyColumns: plugin.KeyColumnSlice{
				{Name: "node", Require: plugin.Optional},
				{Name: "id", Require: plugin.Optional},
			},
		},
		Get: &plugin.GetConfig{
			KeyColumns: plugin.SingleColumn("id"),
			Hydrate:    getDynamicResource(resourceType, defaultNamespace),
		},
		Columns: []*plugin.Column{
			{Name: "node", Type: proto.ColumnType_STRING, Description: "The node the resource is from.", Transform: transform.FromField("Node")},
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

// listDynamicResources returns a hydrate function that lists resources of a specific type.
func listDynamicResources(resourceType, defaultNamespace string) plugin.HydrateFunc {
	return func(ctx context.Context, d *plugin.QueryData, _ *plugin.HydrateData) (interface{}, error) {
		c, err := getClient(ctx, d)
		if err != nil {
			return nil, err
		}

		nodes := getTargetNodes(d, c)
		if len(nodes) == 0 {
			return nil, fmt.Errorf("no target nodes configured")
		}

		md := resource.NewMetadata(defaultNamespace, resourceType, "", resource.VersionUndefined)

		for _, node := range nodes {
			nodeCtx := client.WithNode(ctx, node)

			items, err := c.COSI.List(nodeCtx, &md)
			if err != nil {
				plugin.Logger(ctx).Warn("error listing resources on node", "node", node, "type", resourceType, "error", err)
				continue
			}

			for _, item := range items.Items {
				d.StreamListItem(ctx, dynamicResourceToRow(item, node))
			}
		}
		return nil, nil
	}
}

// getDynamicResource returns a hydrate function that gets a single resource by ID.
func getDynamicResource(resourceType, defaultNamespace string) plugin.HydrateFunc {
	return func(ctx context.Context, d *plugin.QueryData, _ *plugin.HydrateData) (interface{}, error) {
		id := d.EqualsQualString("id")
		if id == "" {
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
		md := resource.NewMetadata(defaultNamespace, resourceType, id, resource.VersionUndefined)

		r, err := c.COSI.Get(nodeCtx, &md)
		if err != nil {
			return nil, err
		}

		return dynamicResourceToRow(r, nodes[0]), nil
	}
}

// dynamicResourceRow is the row struct for dynamic tables.
// It omits namespace/type since those are implied by the table name.
type dynamicResourceRow struct {
	Node        string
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

func dynamicResourceToRow(r resource.Resource, node string) *dynamicResourceRow {
	md := r.Metadata()

	row := &dynamicResourceRow{
		Node:    node,
		Id:      md.ID(),
		Version: md.Version().String(),
		Phase:   md.Phase().String(),
		Owner:   md.Owner(),
		Spec:    specToJSON(r),
	}

	if !md.Created().IsZero() {
		row.Created = md.Created().UTC().Format("2006-01-02T15:04:05Z")
	}
	if !md.Updated().IsZero() {
		row.Updated = md.Updated().UTC().Format("2006-01-02T15:04:05Z")
	}

	if labels := md.Labels(); labels != nil {
		raw := labels.Raw()
		if len(raw) > 0 {
			row.Labels = raw
		}
	}

	if annotations := md.Annotations(); annotations != nil {
		raw := annotations.Raw()
		if len(raw) > 0 {
			row.Annotations = raw
		}
	}

	if finalizers := md.Finalizers(); finalizers != nil {
		if f := *finalizers; len(f) > 0 {
			row.Finalizers = f
		}
	}

	return row
}
