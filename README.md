# Steampipe Plugin for Talos

Use SQL to query services, disks, volumes, network routes, and more from [Talos Linux](https://www.talos.dev/) nodes.

- **[Get started →](https://hub.steampipe.io/plugins/upmind/talos)**
- Documentation: [Table definitions & examples](https://hub.steampipe.io/plugins/upmind/talos/tables)
- Community: [Join #steampipe on Slack →](https://turbot.com/community/join)

## Quick start

Install the plugin:

```bash
steampipe plugin install upmind/talos
```

Configure your connection in `~/.steampipe/config/talos.spc`:

```hcl
connection "talos" {
  plugin       = "upmind/talos"
  config_path  = "~/.talos/config"
  context_name = "prd-fra1"
}
```

Run a query:

```sql
select
  node,
  tag,
  arch,
  platform_name
from
  talos_version;
```

## Engines

This plugin is available for the following engines:

| Engine        | Description
|---------------|-------------------------------------------
| [Steampipe](https://steampipe.io/docs) | The Steampipe CLI exposes APIs and services as a high-performance relational database, giving you the ability to write SQL-based queries to explore dynamic data.
| [SQLite](https://steampipe.io/docs/steampipe_sqlite/overview) | Steampipe SQLite Extension, exposing APIs as SQLite virtual tables.
| [Export](https://steampipe.io/docs/steampipe_export/overview) | Steampipe Plugin Exporter, exporting data from plugins to various formats.

## Developing

Prerequisites:

- [Steampipe](https://steampipe.io/downloads)
- [Golang](https://golang.org/doc/install)

Clone:

```bash
git clone https://github.com/upmind/steampipe-plugin-talos.git
cd steampipe-plugin-talos/plugins/talos
```

Build, which automatically installs the new version to your `~/.steampipe/plugins` directory:

```bash
make install
```

Inspect the installed plugin:

```bash
steampipe inspect talos
```

Further reading:

- [Writing plugins](https://steampipe.io/docs/develop/writing-plugins)
- [Writing your first table](https://steampipe.io/docs/develop/writing-your-first-table)

## Open source & contributing

This repository is published under the [Apache 2.0](https://www.apache.org/licenses/LICENSE-2.0) license. Please see our [code of conduct](https://github.com/turbot/.github/blob/main/CODE_OF_CONDUCT.md). Contributions are welcome!
