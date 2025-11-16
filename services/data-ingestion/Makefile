
build/fleet-management-data-ingestion:
	@CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o build/fleet-management-data-ingestion \
	./cmd/server-cli

build: build/fleet-management-data-ingestion

clean:
	@rm -rf build

.PHONY: build clean
