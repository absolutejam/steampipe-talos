---
organization: Upmind
category: operating system
brand_color: "#FF6C00"
display_name: Talos Linux
name: talos
description: Steampipe plugin to query services, disks, volumes, routes, and more from Talos Linux.
og_description: Query Talos Linux with SQL! Open source CLI. No DB required.
---

# Talos Linux + Steampipe

[Talos Linux](https://www.talos.dev/) is the secure, immutable, and minimal operating system for running Kubernetes.

[Steampipe](https://steampipe.io) is an open-source zero-ETL engine to instantly query cloud APIs using SQL.

List the services running on your Talos nodes:

```sql
select
  id,
  phase,
  spec -> 'running' as running,
  spec -> 'healthy' as healthy
from
  talos_resource
where
  namespace = 'runtime'
  and type = 'services.v1alpha1.talos.dev';
```

```
+-------------------+---------+---------+---------+
| id                | phase   | running | healthy |
+-------------------+---------+---------+---------+
| apid              | running | true    | true    |
| containerd        | running | true    | true    |
| cri               | running | true    | true    |
| etcd              | running | true    | true    |
| kubelet           | running | true    | true    |
| machined          | running | true    | <null>  |
| trustd            | running | true    | true    |
+-------------------+---------+---------+---------+
```

## Documentation

- **[Table definitions & examples →](https://hub.steampipe.io/plugins/upmind/talos/tables)**

## Getting started

### Install

Download and install the latest Talos plugin:

```bash
steampipe plugin install upmind/talos
```

### Credentials

The plugin uses the same Talos client configuration as `talosctl`. No additional credentials are required beyond a valid Talos config file (typically `~/.talos/config`).

### Configuration

Connection configurations are defined in files ending in `.spc` within the `~/.steampipe/config` directory.

```hcl
connection "talos" {
  plugin = "upmind/talos"

  # Path to the Talos client configuration file.
  # Can also be set with the TALOSCONFIG environment variable.
  # Defaults to ~/.talos/config.
  # config_path = "~/.talos/config"

  # The name of the context to use from the Talos config file.
  # If not set, the current context from the config file is used.
  # context_name = "prd-fra1"

  # List of node addresses to query.
  # If not set, the endpoints from the Talos config context are used.
  # nodes = ["10.0.0.1", "10.0.0.2", "10.0.0.3"]
}
```

#### Configuration Arguments

| Argument       | Description |
|----------------|-------------|
| `config_path`  | Path to the Talos client configuration file. Can also be set with the `TALOSCONFIG` environment variable. Defaults to `~/.talos/config`. |
| `context_name` | The name of the context to use from the Talos config file. If not set, the current context is used. |
| `nodes`        | List of node addresses to query. If not set, the endpoints from the Talos config context are used. |

## Tables

- [talos_etcd_member](https://hub.steampipe.io/plugins/upmind/talos/tables/talos_etcd_member)
- [talos_resource](https://hub.steampipe.io/plugins/upmind/talos/tables/talos_resource)
- [talos_resource_definition](https://hub.steampipe.io/plugins/upmind/talos/tables/talos_resource_definition)
- [talos_version](https://hub.steampipe.io/plugins/upmind/talos/tables/talos_version)
