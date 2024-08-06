# Variables
GEN_DIR = gen

# Commands
BUF = buf

# Targets
.PHONY: all lint generate clean

all: lint generate

lint:
	$(BUF) lint

generate:
	$(BUF) generate

clean:
	rm -rf $(GEN_DIR)
