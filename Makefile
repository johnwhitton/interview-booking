.PHONY: test test-base test-solution test-codesignal

test: test-base test-solution test-codesignal

test-base:
	cd base && go test ./...

test-solution:
	cd solution && go test ./...

test-codesignal:
	cd codesignal && go test ./...
