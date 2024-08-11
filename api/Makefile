# Variables
GEN_DIR = gen

# Commands
BUF = buf

# Targets
.PHONY: all lint generate-go generate-js clean

all: lint generate

lint:
	$(BUF) lint

generate-go:
	$(BUF) generate --template buf.gen.go.yaml

generate-js:
	$(BUF) generate --template buf.gen.js.yaml --include-imports

clean:
	rm -rf $(GEN_DIR)
