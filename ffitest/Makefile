.PHONY: all
all: clean build test

.PHONY: test
test: lib_test
	@./lib_test

.PHONY: build
build: lib_test

.PHONY: clean
clean:
	@rm -f libfarmfa.h libfarmfa.so lib_test

lib_test: lib.c libfarmfa.so
	@$(CC) lib.c -Wl,-rpath,. -L. -lfarmfa -o lib_test

# cgocheck2 checks every pointer passed between Go and C
libfarmfa.so: export GOEXPERIMENT=cgocheck2
libfarmfa.so: $(wildcard ../libfarmfa/*.go)
	@go build -buildmode=c-shared -ldflags="-s -w" -o libfarmfa.so ../libfarmfa
