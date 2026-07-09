package talos

import (
	"context"

	machineapi "github.com/siderolabs/talos/pkg/machinery/api/machine"
	"github.com/turbot/steampipe-plugin-sdk/v5/grpc/proto"
	"github.com/turbot/steampipe-plugin-sdk/v5/plugin"
	"github.com/turbot/steampipe-plugin-sdk/v5/plugin/transform"
)

func tableTalosEtcdMember() *plugin.Table {
	return &plugin.Table{
		Name:        "talos_etcd_member",
		Description: "Etcd cluster members as reported by Talos nodes.",
		List: &plugin.ListConfig{
			Hydrate: listEtcdMembers,
			KeyColumns: plugin.KeyColumnSlice{
				{Name: "node", Require: plugin.Optional},
			},
		},
		Columns: []*plugin.Column{
			{Name: "node", Type: proto.ColumnType_STRING, Description: "The Talos node that reported this member.", Transform: transform.FromField("Node")},
			{Name: "id", Type: proto.ColumnType_INT, Description: "The etcd member ID.", Transform: transform.FromField("Id")},
			{Name: "hostname", Type: proto.ColumnType_STRING, Description: "The hostname of the etcd member.", Transform: transform.FromField("Hostname")},
			{Name: "peer_urls", Type: proto.ColumnType_JSON, Description: "The peer URLs.", Transform: transform.FromField("PeerUrls")},
			{Name: "client_urls", Type: proto.ColumnType_JSON, Description: "The client URLs.", Transform: transform.FromField("ClientUrls")},
			{Name: "is_learner", Type: proto.ColumnType_BOOL, Description: "Whether the member is a learner.", Transform: transform.FromField("IsLearner")},
		},
	}
}

type etcdMemberRow struct {
	Node       string
	Id         uint64
	Hostname   string
	PeerUrls   []string
	ClientUrls []string
	IsLearner  bool
}

func listEtcdMembers(ctx context.Context, d *plugin.QueryData, _ *plugin.HydrateData) (interface{}, error) {
	c, err := getClient(ctx, d)
	if err != nil {
		return nil, err
	}

	ctx = nodeContext(ctx, d)

	resp, err := c.EtcdMemberList(ctx, &machineapi.EtcdMemberListRequest{
		QueryLocal: false,
	})
	if err != nil {
		return nil, err
	}

	for _, msg := range resp.Messages {
		node := ""
		if msg.Metadata != nil {
			node = msg.Metadata.Hostname
		}
		for _, member := range msg.Members {
			d.StreamListItem(ctx, &etcdMemberRow{
				Node:       node,
				Id:         member.Id,
				Hostname:   member.Hostname,
				PeerUrls:   member.PeerUrls,
				ClientUrls: member.ClientUrls,
				IsLearner:  member.IsLearner,
			})
		}
	}
	return nil, nil
}
