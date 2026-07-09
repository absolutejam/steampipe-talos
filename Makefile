STEAMPIPE_INSTALL_DIR ?= ~/.steampipe
BUILD_TAGS = netgo

install:
	go build -o $(STEAMPIPE_INSTALL_DIR)/plugins/hub.steampipe.io/plugins/upmind/talos@latest/steampipe-plugin-talos.plugin -tags "${BUILD_TAGS}" *.go

dev:
	go build -o $(STEAMPIPE_INSTALL_DIR)/plugins/hub.steampipe.io/plugins/upmind/talos@latest/steampipe-plugin-talos.plugin -tags "dev ${BUILD_TAGS}" *.go
