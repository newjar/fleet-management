
build/fleet-management-geofence:
	@CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o build/fleet-management-geofence \
	./cmd/server-cli

build: build/fleet-management-geofence

clean:
	@rm -rf build

.PHONY: build clean
