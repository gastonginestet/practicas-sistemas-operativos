# CONTAINER_TOOL is set to podman, but you can change it to docker if you prefer.
CONTAINER_TOOL=podman
GO=$(CONTAINER_TOOL) run --rm -v $(PWD):/usr/src/app -w /usr/src/app docker.io/golang:1.24-alpine3.21 go
GORUN=$(CONTAINER_TOOL) run --rm -p 8080:8080 -v $(PWD):/usr/src/app -w /usr/src/app docker.io/golang:1.24-alpine3.21 go run

SOURCES = $(wildcard *.go) $(wildcard handlers/*.go)
APP = insecure_service

all: $(APP)

go.mod: $(SOURCES)
	if [ ! -f go.mod ]; then \
		$(GO) mod init app; \
	fi

mod_tidy: go.mod
	$(GO) mod tidy

dep_errors:
	$(GO) list -f '{{join .DepsErrors "\n"}}'

run:
	$(GORUN) insecure_service.go

$(APP): $(SOURCES) mod_tidy
	@echo "Compiling $<"
	$(GO) build -v -o $@ $<
	@echo "Output: $@"

clean:
	rm -f $(APP) go.mod

.PHONY: all clean run dep_errors mod_tidy
