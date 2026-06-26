BINARY     := docker-vals
PLUGIN_DIR := $(HOME)/.docker/cli-plugins
GOOS       := $(shell uname -s | tr A-Z a-z)
GOARCH     := $(shell uname -m | sed 's/x86_64/amd64/' | sed 's/aarch64/arm64/')

.PHONY: build test e2e install uninstall clean

build:
	DOCKER_BUILDKIT=1 docker build \
		--build-arg GOOS=$(GOOS) \
		--build-arg GOARCH=$(GOARCH) \
		--output type=local,dest=. \
		.

test:
	docker build --target test .

e2e: install
	./e2e_test.sh

install: build
	@mkdir -p $(PLUGIN_DIR)
	install -m 755 $(BINARY) $(PLUGIN_DIR)/$(BINARY)

uninstall:
	rm -f $(PLUGIN_DIR)/$(BINARY)

clean:
	rm -f $(BINARY)
	rm -rf out
