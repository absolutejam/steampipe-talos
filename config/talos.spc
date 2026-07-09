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
