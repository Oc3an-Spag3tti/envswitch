BINARY := envswitch
PACKAGE := ./cmd
GO := go

.PHONY: all build test fmt vet tidy clean

all: build

build:
	$(GO) build -o $(BINARY) $(PACKAGE)

fmt:
	$(GO) fmt ./...

vet:
	$(GO) vet ./...

test:
	$(GO) test ./...

tidy:
	$(GO) mod tidy

clean:
	rm -f $(BINARY)
