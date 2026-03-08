.PHONY: build run clean test

build:
	go build -o bin/hotreload ./cmd/hotreload

run:
	
	go run ./cmd/hotreload
test:
	./bin/hotreload --root ./myproject --build "go build -o ./bin/server ./cmd/server" --exec "./bin/server"

clean:
	rm -rf bin