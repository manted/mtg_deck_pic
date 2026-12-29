.PHONY: build test dist

build:
	go build -o deck_pic_generator .

test:
	go test ./...

dist:
	go run ./cmd/build
