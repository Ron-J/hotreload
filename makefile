.PHONY: build run clean

build:
	go build -o bin/hotreload ./cmd/hotreload

run:
	go run ./cmd/hotreload

clean:
	rm -rf bin