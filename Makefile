GO ?= go
GOOS ?= $(shell $(GO) env GOOS)
GOARCH ?= $(shell $(GO) env GOARCH)
CED_ARCH = $(if $(filter amd64,$(GOARCH)),x86_64,$(if $(filter 386,$(GOARCH)),i686,$(GOARCH)))
PLATFORM = $(GOOS)-$(CED_ARCH)
EXE = $(if $(filter windows,$(GOOS)),.exe,)
PACKAGE = dist/$(PLATFORM)
LICENSES = $(wildcard licenses/*.txt)

.PHONY: build test
build:
	mkdir -p "$(PACKAGE)/bin" "$(PACKAGE)/licenses"
	GOOS="$(GOOS)" GOARCH="$(GOARCH)" CGO_ENABLED=1 $(GO) build -trimpath -o "$(PACKAGE)/bin/agentic-solutions$(EXE)" .
	sed -e "s/@PLATFORM@/$(PLATFORM)/g" -e "s/@EXE@/$(EXE)/g" ced-extension.json.in > "$(PACKAGE)/ced-extension.json"
	install -m 644 $(LICENSES) "$(PACKAGE)/licenses"
	rm -f "$(PACKAGE)/licenses/golang-x-image.txt"

test:
	CGO_ENABLED=1 $(GO) test ./...
