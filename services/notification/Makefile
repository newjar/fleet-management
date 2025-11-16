
build/fleet-management-notification:
	@CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o build/fleet-management-notification \
	./cmd/server-cli

build: build/fleet-management-notification

clean:
	@rm -rf build

.PHONY: build clean
