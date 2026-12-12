.PHONY: build test check install

build:
	cliamp plugins build .

test:
	go test ./...

check: test build
	cliamp plugins check ytmusic.wasm
	cliamp plugins test ytmusic.wasm

install: check
	cliamp plugins install ./ytmusic.wasm
