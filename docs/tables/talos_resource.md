# Table: talos_resource

Generic COSI resources from Talos nodes. This table provides access to all ~120 resource types in the Talos resource API, including services, volumes, routes, addresses, hardware info, and more.

The `type` column is **required** in the WHERE clause. The `namespace` column is optional — when omitted, the default namespace for the resource type is resolved automatically from the resource definition. Use the `talos_resource_definition` table to discover available types and their namespaces.

## Common Resource Types

| Namespace | Type | Description |
|-----------|------|-------------|
| `runtime` | `services.v1alpha1.talos.dev` | System services |
| `runtime` | `machinestatuses.runtime.talos.dev` | Machine status |
| `runtime` | `mountstatuses.runtime.talos.dev` | Mount points |
| `runtime` | `extensionstatuses.runtime.talos.dev` | System extensions |
| `runtime` | `kernelparamstatuses.runtime.talos.dev` | Kernel parameters (sysctls) |
| `runtime` | `diagnostics.runtime.talos.dev` | Diagnostics |
| `runtime` | `metakeys.runtime.talos.dev` | META partition keys |
| `block` | `disks.block.talos.dev` | Block devices |
| `block` | `discoveredvolumes.block.talos.dev` | Discovered volumes |
| `block` | `volumestatuses.block.talos.dev` | Volume statuses |
| `block` | `systemdisks.block.talos.dev` | System disk |
| `network` | `addressstatuses.net.talos.dev` | Network addresses |
| `network` | `linkstatuses.net.talos.dev` | Network links/interfaces |
| `network` | `routestatuses.net.talos.dev` | Network routes |
| `network` | `hostnamestatuses.net.talos.dev` | Hostname |
| `network` | `resolverstatuses.net.talos.dev` | DNS resolvers |
| `network` | `nodeaddresses.net.talos.dev` | Node addresses |
| `network` | `probestatuses.net.talos.dev` | Network probes |
| `hardware` | `processors.hardware.talos.dev` | CPU information |
| `hardware` | `memorymodules.hardware.talos.dev` | RAM modules |
| `hardware` | `systeminformations.hardware.talos.dev` | System information |
| `hardware` | `pcidevices.hardware.talos.dev` | PCI devices |
| `cluster` | `members.cluster.talos.dev` | Cluster members |
| `cluster` | `affiliates.cluster.talos.dev` | Cluster affiliates |
| `cluster` | `identities.cluster.talos.dev` | Cluster identity |
| `cluster` | `infos.cluster.talos.dev` | Cluster info |
| `etcd` | `etcdmembers.etcd.talos.dev` | Etcd members |
| `k8s` | `nodenames.kubernetes.talos.dev` | Kubernetes node names |
| `k8s` | `nodestatuses.kubernetes.talos.dev` | Kubernetes node statuses |
| `k8s` | `staticpodstatuses.kubernetes.talos.dev` | Static pod statuses |
| `perf` | `cpustats.perf.talos.dev` | CPU stats |
| `perf` | `memorystats.perf.talos.dev` | Memory stats |

## Examples

### List all services

The namespace is resolved automatically from the resource definition.

```sql
select
  id,
  phase,
  spec -> 'running' as running,
  spec -> 'healthy' as healthy
from
  talos_resource
where
  type = 'services.v1alpha1.talos.dev';
```

### List all disks

```sql
select
  id,
  spec -> 'size' as size_bytes,
  spec -> 'model' as model,
  spec -> 'type' as disk_type,
  spec -> 'systemDisk' as system_disk
from
  talos_resource
where
  namespace = 'block'
  and type = 'disks.block.talos.dev';
```

### List all network addresses

```sql
select
  id,
  spec -> 'address' as address,
  spec -> 'linkName' as link_name,
  spec -> 'family' as family
from
  talos_resource
where
  namespace = 'network'
  and type = 'addressstatuses.net.talos.dev';
```

### List network routes

```sql
select
  id,
  spec -> 'destination' as destination,
  spec -> 'gateway' as gateway,
  spec -> 'outLinkName' as interface,
  spec -> 'table' as routing_table
from
  talos_resource
where
  namespace = 'network'
  and type = 'routestatuses.net.talos.dev';
```

### List volume statuses

```sql
select
  id,
  phase,
  spec -> 'size' as size_bytes,
  spec -> 'filesystem' as filesystem,
  spec -> 'mountLocation' as mount_location
from
  talos_resource
where
  namespace = 'block'
  and type = 'volumestatuses.block.talos.dev';
```

### List cluster members

```sql
select
  id,
  spec -> 'addresses' as addresses,
  spec -> 'hostname' as hostname,
  spec -> 'machineType' as machine_type,
  spec -> 'operatingSystem' as os
from
  talos_resource
where
  namespace = 'cluster'
  and type = 'members.cluster.talos.dev';
```

### Get CPU info

```sql
select
  id,
  spec -> 'manufacturer' as manufacturer,
  spec -> 'productName' as product_name,
  spec -> 'coreCount' as core_count,
  spec -> 'threadCount' as thread_count
from
  talos_resource
where
  namespace = 'hardware'
  and type = 'processors.hardware.talos.dev';
```

### Get a specific resource by ID

```sql
select
  id,
  version,
  phase,
  labels,
  spec
from
  talos_resource
where
  namespace = 'runtime'
  and type = 'services.v1alpha1.talos.dev'
  and id = 'kubelet';
```

### List resources with specific labels

```sql
select
  id,
  labels,
  spec
from
  talos_resource
where
  namespace = 'network'
  and type = 'addressstatuses.net.talos.dev'
  and labels is not null;
```
