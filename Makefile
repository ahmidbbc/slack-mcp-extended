BINARY=bin/slack-mcp-extended

build:
	go build -o $(BINARY) .

install: build
	cp $(BINARY) /usr/local/bin/slack-mcp-extended

tidy:
	go mod tidy
