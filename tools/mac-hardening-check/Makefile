build:
	go mod tidy
	GOOS=darwin GOARCH=arm64 go build -o dist/mac-hardening-check ./cmd/mac-hardening-check

run: build
	./dist/mac-hardening-check
