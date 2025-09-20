# Makefile for the Football Match API

.PHONY: all build run migrate clean

all: build

build:
	go build -o football-api ./cmd/server

run: build
	./football-api

migrate:
	sh ./scripts/migrate.sh

clean:
	go clean
	rm -f football-api