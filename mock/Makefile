
build/fleet-management-mock:
	@CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o build/fleet-management-mock \
	./cmd/publisher

build: build/fleet-management-mock

clean:
	@rm -rf build

.PHONY: build clean
