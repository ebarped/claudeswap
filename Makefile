############## TARGETS SECTION ##############
.PHONY: build test test-real lint snapshot release clean help

build: # @HELP builds for current GOOS/GOARCH
build:
	@goreleaser build --snapshot --single-target --skip=validate

test: # @HELP runs unit + e2e tests (fake claude, real fish/bash/zsh if installed)
test:
	@go test ./...

test-real: # @HELP also runs the e2e test against the real claude CLI (2 tiny API calls)
test-real:
	@CLAUDESWAP_E2E_REAL=1 go test -count=1 -run TestRealClaude -v ./test/e2e/

lint: # @HELP runs go vet and checks formatting
lint:
	@go vet ./...
	@test -z "$$(gofmt -l .)" || (gofmt -l . && exit 1)

snapshot: # @HELP generate a snapshot for all OS_ARCH combinations
snapshot:
	@goreleaser --snapshot --skip=publish

release: # @HELP releases a new version for all OS_ARCH combinations
release:
	@goreleaser release

clean: # @HELP removes built binaries
clean:
	@rm -rf dist

help: # @HELP prints this message
help:
	@echo "TARGETS:"
	@grep -E '^.*: *# *@HELP' Makefile            \
	    | awk '                                   \
	        BEGIN {FS = ": *# *@HELP"};           \
	        { printf "  %-30s %s\n", $$1, $$2 };  \
	    '
