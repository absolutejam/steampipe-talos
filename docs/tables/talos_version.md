# Table: talos_version

Version information for Talos nodes. Returns the Talos version, platform, and build details for each targeted node.

The optional `node` column can be used in the WHERE clause to target a specific node.

## Examples

### List version info for all configured nodes

```sql
select
  node,
  tag,
  arch,
  platform_name,
  platform_mode
from
  talos_version;
```

### Get version for a specific node

```sql
select
  node,
  tag,
  sha,
  built,
  go_version,
  os,
  arch
from
  talos_version
where
  node = '10.0.0.1';
```

### Find nodes running a specific Talos version

Useful during rolling upgrades to track progress.

```sql
select
  node,
  tag,
  platform_name
from
  talos_version
where
  tag = 'v1.7.0';
```

### Identify nodes with mismatched versions

```sql
select
  tag,
  count(*) as node_count
from
  talos_version
group by
  tag;
```

### Show platform breakdown across the cluster

```sql
select
  platform_name,
  platform_mode,
  count(*) as node_count
from
  talos_version
group by
  platform_name,
  platform_mode;
```
