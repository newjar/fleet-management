
build/fleet-management-storage:
	@CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o build/fleet-management-storage \
	./cmd/server-cli

build: build/fleet-management-storage

clean:
	@rm -rf build

.PHONY: build clean
