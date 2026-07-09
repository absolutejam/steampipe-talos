package talos

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/cosi-project/runtime/pkg/resource"
	"github.com/cosi-project/runtime/pkg/resource/meta"
	"github.com/cosi-project/runtime/pkg/safe"
	"github.com/siderolabs/talos/pkg/machinery/client"
	clientconfig "github.com/siderolabs/talos/pkg/machinery/client/config"
	"github.com/turbot/steampipe-plugin-sdk/v5/plugin"
)

// talosClient wraps the Talos client with the list of target nodes from
// the config context. The underlying client is created without nodes set
// to avoid COSI "one-2-many" proxy errors.
type talosClient struct {
	*client.Client
	nodes []string // from the config context's Nodes field
}

func getClient(ctx context.Context, d *plugin.QueryData) (*talosClient, error) {
	cacheKey := "talos_client"

	if cachedData, ok := d.ConnectionManager.Cache.Get(cacheKey); ok {
		return cachedData.(*talosClient), nil
	}

	spcConfig := GetConfig(d.Connection)

	configPath := ""
	if spcConfig.ConfigPath != nil {
		configPath = *spcConfig.ConfigPath
	}
	if configPath == "" {
		configPath = os.Getenv("TALOSCONFIG")
	}
	if configPath == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return nil, fmt.Errorf("error getting home directory: %w", err)
		}
		configPath = filepath.Join(home, ".talos", "config")
	}

	// Expand ~ to the user's home directory
	if strings.HasPrefix(configPath, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return nil, fmt.Errorf("error getting home directory: %w", err)
		}
		configPath = filepath.Join(home, configPath[2:])
	}

	// Load the config manually so we can control what gets set on the client.
	// We must NOT let the Talos client auto-inject Nodes from the config context,
	// because COSI methods fail with "one-2-many proxying is not supported".
	// Instead we only set Endpoints (the apid proxies) and manage node targeting
	// ourselves via WithNodes on each request context.
	cfg, err := clientconfig.Open(configPath)
	if err != nil {
		return nil, fmt.Errorf("error loading Talos config from %s: %w", configPath, err)
	}

	contextName := ""
	if spcConfig.ContextName != nil {
		contextName = *spcConfig.ContextName
	}
	if contextName == "" {
		contextName = cfg.Context
	}

	configCtx, ok := cfg.Contexts[contextName]
	if !ok {
		return nil, fmt.Errorf("Talos config context %q not found in %s", contextName, configPath)
	}

	// Build the client with only TLS + endpoints. We deliberately avoid
	// WithConfigContext/WithConfigFromFile because those inject the context's
	// Nodes list into every gRPC request, which breaks COSI methods
	// ("one-2-many proxying is not supported for COSI methods").
	tlsConfig, err := tlsConfigFromContext(configCtx)
	if err != nil {
		return nil, fmt.Errorf("error building TLS config: %w", err)
	}

	endpoints := configCtx.Endpoints
	if len(spcConfig.Nodes) > 0 {
		endpoints = spcConfig.Nodes
	}

	// Use a single endpoint — the client dials this one apid proxy,
	// and we target specific nodes via WithNodes on each request context.
	rawClient, err := client.New(ctx,
		client.WithTLSConfig(tlsConfig),
		client.WithEndpoints(endpoints[0]),
	)
	if err != nil {
		return nil, fmt.Errorf("error creating Talos client: %w", err)
	}

	tc := &talosClient{
		Client: rawClient,
		nodes:  configCtx.Nodes,
	}

	d.ConnectionManager.Cache.Set(cacheKey, tc)

	return tc, nil
}

// tlsConfigFromContext builds a tls.Config from a Talos client config context.
func tlsConfigFromContext(configCtx *clientconfig.Context) (*tls.Config, error) {
	clientCert, err := client.CertificateFromConfigContext(configCtx)
	if err != nil {
		return nil, fmt.Errorf("error loading client certificate: %w", err)
	}

	tlsConfig := &tls.Config{
		Certificates: []tls.Certificate{*clientCert},
	}

	if configCtx.CA != "" {
		caBytes, err := base64.StdEncoding.DecodeString(configCtx.CA)
		if err != nil {
			return nil, fmt.Errorf("error decoding CA certificate: %w", err)
		}
		certPool := x509.NewCertPool()
		if !certPool.AppendCertsFromPEM(caBytes) {
			return nil, fmt.Errorf("failed to parse CA certificate")
		}
		tlsConfig.RootCAs = certPool
	}

	return tlsConfig, nil
}

// nodeContext returns a context with the given node set, or the original context
// if node is empty (using configured endpoints).
func nodeContext(ctx context.Context, d *plugin.QueryData) context.Context {
	node := d.EqualsQualString("node")
	if node != "" {
		return client.WithNodes(ctx, node)
	}
	return ctx
}

// getTargetNodes returns the list of nodes to query. If a node qualifier is set
// in the WHERE clause, only that node is returned. Otherwise, the nodes from the
// Talos config context are returned (these are the actual cluster nodes, not the
// apid endpoints).
func getTargetNodes(d *plugin.QueryData, c *talosClient) []string {
	node := d.EqualsQualString("node")
	if node != "" {
		return []string{node}
	}

	// Use nodes stashed from the config context
	if len(c.nodes) > 0 {
		return c.nodes
	}

	// Last resort: use the first endpoint (single node)
	if eps := c.GetEndpoints(); len(eps) > 0 {
		return []string{eps[0]}
	}

	return nil
}

// resolveResource returns the canonical type and default namespace for a given resource type.
// If ns is already provided, only the type is resolved. The type match is case-insensitive
// and also checks aliases, so users can query with "blockdevices" or "bd" etc.
func resolveResource(ctx context.Context, c *talosClient, ns, typ string) (resolvedNS, resolvedType string, err error) {
	// Try exact match first (fast path)
	md := resource.NewMetadata(meta.NamespaceName, meta.ResourceDefinitionType, typ, resource.VersionUndefined)
	rd, getErr := safe.StateGet[*meta.ResourceDefinition](ctx, c.COSI, &md)
	if getErr == nil {
		if ns == "" {
			ns = rd.TypedSpec().DefaultNamespace
		}
		return ns, rd.TypedSpec().Type, nil
	}

	// Fall back to listing all definitions and matching case-insensitively or by alias
	typLower := strings.ToLower(typ)

	list, listErr := safe.StateListAll[*meta.ResourceDefinition](ctx, c.COSI)
	if listErr != nil {
		return "", "", fmt.Errorf("could not resolve resource type %q (get: %v, list: %v)", typ, getErr, listErr)
	}

	for iter := list.Iterator(); iter.Next(); {
		spec := iter.Value().TypedSpec()
		if strings.ToLower(spec.Type) == typLower {
			if ns == "" {
				ns = spec.DefaultNamespace
			}
			return ns, spec.Type, nil
		}
		for _, alias := range spec.AllAliases {
			if strings.EqualFold(alias, typ) {
				if ns == "" {
					ns = spec.DefaultNamespace
				}
				return ns, spec.Type, nil
			}
		}
	}

	return "", "", fmt.Errorf("resource type %q not found (check talos_resource_definition for available types)", typ)
}
