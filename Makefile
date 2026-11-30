export CGO_ENABLED := 0

BINARY     := docker-vals
EXT        := $(if $(filter windows,$(shell go env GOOS)),.exe,)
PLUGIN_DIR := $(HOME)/.docker/cli-plugins

.PHONY: build test e2e install uninstall clean

build:
	go build -ldflags="-s -w" -trimpath -o $(BINARY)$(EXT) ./cmd/docker-vals

test:
	go test ./...

e2e: install
	./e2e_test.sh

install: build
	@mkdir -p $(PLUGIN_DIR)
	install -m 755 $(BINARY)$(EXT) $(PLUGIN_DIR)/$(BINARY)$(EXT)

uninstall:
	rm -f $(PLUGIN_DIR)/$(BINARY)$(EXT)

clean:
	rm -f $(BINARY)$(EXT)
	rm -rf out
