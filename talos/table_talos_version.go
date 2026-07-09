package talos

import (
	"context"

	"github.com/turbot/steampipe-plugin-sdk/v5/grpc/proto"
	"github.com/turbot/steampipe-plugin-sdk/v5/plugin"
	"github.com/turbot/steampipe-plugin-sdk/v5/plugin/transform"
)

func tableTalosVersion() *plugin.Table {
	return &plugin.Table{
		Name:        "talos_version",
		Description: "Version information for Talos nodes.",
		List: &plugin.ListConfig{
			Hydrate: listVersions,
			KeyColumns: plugin.KeyColumnSlice{
				{Name: "node", Require: plugin.Optional},
			},
		},
		Columns: []*plugin.Column{
			{Name: "node", Type: proto.ColumnType_STRING, Description: "The node the version information is from.", Transform: transform.FromField("Node")},
			{Name: "tag", Type: proto.ColumnType_STRING, Description: "The Talos version tag.", Transform: transform.FromField("Tag")},
			{Name: "sha", Type: proto.ColumnType_STRING, Description: "The git SHA of the build.", Transform: transform.FromField("Sha")},
			{Name: "built", Type: proto.ColumnType_STRING, Description: "The build timestamp.", Transform: transform.FromField("Built")},
			{Name: "go_version", Type: proto.ColumnType_STRING, Description: "The Go version used to build.", Transform: transform.FromField("GoVersion")},
			{Name: "os", Type: proto.ColumnType_STRING, Description: "The operating system.", Transform: transform.FromField("Os")},
			{Name: "arch", Type: proto.ColumnType_STRING, Description: "The architecture.", Transform: transform.FromField("Arch")},
			{Name: "platform_name", Type: proto.ColumnType_STRING, Description: "The platform name (e.g. metal, aws, gcp).", Transform: transform.FromField("PlatformName")},
			{Name: "platform_mode", Type: proto.ColumnType_STRING, Description: "The platform mode.", Transform: transform.FromField("PlatformMode")},
		},
	}
}

type versionRow struct {
	Node         string
	Tag          string
	Sha          string
	Built        string
	GoVersion    string
	Os           string
	Arch         string
	PlatformName string
	PlatformMode string
}

func listVersions(ctx context.Context, d *plugin.QueryData, _ *plugin.HydrateData) (interface{}, error) {
	client, err := getClient(ctx, d)
	if err != nil {
		return nil, err
	}

	ctx = nodeContext(ctx, d)

	resp, err := client.Version(ctx)
	if err != nil {
		return nil, err
	}

	for _, msg := range resp.Messages {
		row := &versionRow{}
		if msg.Metadata != nil {
			row.Node = msg.Metadata.Hostname
		}
		if msg.Version != nil {
			row.Tag = msg.Version.Tag
			row.Sha = msg.Version.Sha
			row.Built = msg.Version.Built
			row.GoVersion = msg.Version.GoVersion
			row.Os = msg.Version.Os
			row.Arch = msg.Version.Arch
		}
		if msg.Platform != nil {
			row.PlatformName = msg.Platform.Name
			row.PlatformMode = msg.Platform.Mode
		}
		d.StreamListItem(ctx, row)
	}
	return nil, nil
}
