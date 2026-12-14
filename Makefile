BIN=bin/pmgr

.PHONY: build test-fixtures clean-fixtures

build:
	mkdir -p bin
	go build -o $(BIN) ./cmd/pmgr

clean-fixtures:
	-$(BIN) stop single-docs 2>/dev/null || true
	-$(BIN) stop multi-shop 2>/dev/null || true
	-$(BIN) stop crashy 2>/dev/null || true
	rm -rf /workspace/pmgr-test-home
