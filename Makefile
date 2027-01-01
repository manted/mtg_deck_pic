.PHONY: build test dist bundled

build:
	go build -o deck_pic_generator .

test:
	go test ./...

dist:
	go run ./cmd/build

bundled:
	go run ./cmd/build -update-bundled
