.PHONY: test
test: test/go test/ffi

.PHONY: test/go
test/go:
	@go test ./...

.PHONY: test/ffi
test/ffi:
	@$(MAKE) -C ffitest test

# Docs site (Zensical -> site/), from the flake's nixpkgs. Every `$ farmfa` command in docs/
# and README.md is parsed by cmd/docs_test.go, so `make test/go` guards the content.
.PHONY: docs
docs:
	@zensical build --clean --strict

.PHONY: docs-serve
docs-serve:
	@zensical serve

# Regenerate the terminal recordings in docs/assets/ from media/*.tape: see media/generate.sh.
.PHONY: media
media:
	@./media/generate.sh
