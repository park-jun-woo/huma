.PHONY: install build test vet
install:
	yongl gen yongol artifacts
	cd artifacts/backend && GOWORK=off go install ./cmd/huma

build:
	yongl gen yongol artifacts
	cd artifacts/backend && GOWORK=off go build -o ../../huma ./cmd/huma

vet:
	go vet ./...

test:
	go test ./...
