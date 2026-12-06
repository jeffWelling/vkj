BINARY=vkj
VERSION=$(shell grep 'Version   =' version/version.go | cut -d'"' -f2)
GIT_COMMIT=$(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")
BUILD_DATE=$(shell date -u +"%Y-%m-%dT%H:%M:%SZ")
LDFLAGS=-ldflags "-X github.com/jeffWelling/vkj/version.Version=$(VERSION) \
	-X github.com/jeffWelling/vkj/version.GitCommit=$(GIT_COMMIT) \
	-X github.com/jeffWelling/vkj/version.BuildDate=$(BUILD_DATE)"

.PHONY: build test test-integration lint clean version-bump release install test-setup test-teardown

build:
	go build $(LDFLAGS) -o $(BINARY) .

test:
	go test ./... -short -v

test-integration:
	bash testdata/setup.sh go test -tags=integration,e2e ./... -v

lint:
	golangci-lint run ./...

clean:
	rm -f $(BINARY)
	rm -rf dist/

version-bump:
	@TYPE=$${TYPE:-patch}; \
	CURRENT=$(VERSION); \
	MAJOR=$$(echo $$CURRENT | cut -d. -f1); \
	MINOR=$$(echo $$CURRENT | cut -d. -f2); \
	PATCH=$$(echo $$CURRENT | cut -d. -f3); \
	if [ "$$TYPE" = "major" ]; then MAJOR=$$((MAJOR+1)); MINOR=0; PATCH=0; \
	elif [ "$$TYPE" = "minor" ]; then MINOR=$$((MINOR+1)); PATCH=0; \
	else PATCH=$$((PATCH+1)); fi; \
	NEW="$$MAJOR.$$MINOR.$$PATCH"; \
	sed -i '' "s/Version   = \".*\"/Version   = \"$$NEW\"/" version/version.go; \
	echo "Bumped version: $$CURRENT -> $$NEW"

release: version-bump build

install: build
	cp $(BINARY) $(GOPATH)/bin/

test-setup:
	bash testdata/setup.sh

test-teardown:
	podman compose -f testdata/docker-compose.yml down -v
