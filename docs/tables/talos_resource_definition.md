# Table: talos_resource_definition

Resource definitions available on Talos nodes. Each row describes a resource type, its default namespace, and aliases. Use this table to discover what resource types can be queried via the `talos_resource` table.

The optional `node` column can be used in the WHERE clause to target a specific node. The `type` column can be used in the WHERE clause to get a specific resource definition.

## Examples

### List all resource definitions

```sql
select
  type,
  display_type,
  default_namespace
from
  talos_resource_definition
order by
  type;
```

### Find the namespace and type for a specific resource

Use this to get the correct `namespace` and `type` values for querying `talos_resource`.

```sql
select
  type,
  default_namespace,
  aliases
from
  talos_resource_definition
where
  display_type = 'Service';
```

### List all network-related resource types

```sql
select
  type,
  display_type,
  default_namespace
from
  talos_resource_definition
where
  type like '%net.talos.dev';
```

### List resource types grouped by default namespace

Useful for understanding how resources are organized.

```sql
select
  default_namespace,
  count(*) as resource_type_count
from
  talos_resource_definition
group by
  default_namespace
order by
  resource_type_count desc;
```

### Find sensitive resource types

Sensitive resources contain secrets or credentials.

```sql
select
  type,
  display_type,
  default_namespace,
  sensitivity
from
  talos_resource_definition
where
  sensitivity != '';
```

### Discover a resource type then query it

First find the type and namespace:

```sql
select type, default_namespace
from talos_resource_definition
where type like '%volume%';
```

Then use those values to query the actual resources:

```sql
select id, phase, spec
from talos_resource
where namespace = 'block'
  and type = 'volumestatuses.block.talos.dev';
```
