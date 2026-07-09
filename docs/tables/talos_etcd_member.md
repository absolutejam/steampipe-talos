# Table: talos_etcd_member

Etcd cluster members as reported by Talos nodes. Returns member IDs, hostnames, peer/client URLs, and learner status.

The optional `node` column can be used in the WHERE clause to target a specific node.

## Examples

### List all etcd members

```sql
select
  node,
  id,
  hostname,
  peer_urls,
  client_urls,
  is_learner
from
  talos_etcd_member;
```

### List learner members

Learners are non-voting members that are catching up to the cluster state before being promoted.

```sql
select
  node,
  id,
  hostname,
  peer_urls
from
  talos_etcd_member
where
  is_learner;
```

### Count etcd members to verify quorum

A healthy etcd cluster should have an odd number of voting members (3 or 5).

```sql
select
  count(*) as total_members,
  count(*) filter (where not is_learner) as voting_members,
  count(*) filter (where is_learner) as learner_members
from
  talos_etcd_member;
```

### Find a member by hostname

```sql
select
  id,
  hostname,
  peer_urls,
  client_urls
from
  talos_etcd_member
where
  hostname = 'cp-1';
```

### List members with their client endpoints

Useful for verifying client connectivity configuration.

```sql
select
  hostname,
  client_urls,
  peer_urls,
  is_learner
from
  talos_etcd_member
order by
  hostname;
```
