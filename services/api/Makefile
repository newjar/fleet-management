
build/fleet-management-api:
	@CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o build/fleet-management-api \
	./cmd/server-cli

build: build/fleet-management-api

clean:
	@rm -rf build

.PHONY: build clean
