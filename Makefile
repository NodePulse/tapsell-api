BUILD_FOLDER=bin/api

.PHONY: build run

build:
	@go build -o .\$(BUILD_FOLDER) .\cmd\api

run: build
	@.\$(BUILD_FOLDER)

clean:
	@if exist $(BUILD_FOLDER) rmdir /s /q $(BUILD_FOLDER)

migrate-up:
	@go run .\cmd\migrate up

migrate-down:
	@go run .\cmd\migrate down