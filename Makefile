# Makefile for Cosmo Image Metadata Tool

# Go build parameters
GOBUILD = go build -o
GOTEST = go test -v

# Project parameters
PROJECT_NAME = cosmo
PROJECT_DIR = $(shell pwd)
BUILD_DIR = $(PROJECT_DIR)/build
BIN_DIR = $(BUILD_DIR)/bin
SRC_DIR = $(PROJECT_DIR)

# Build parameters
BUILD_FLAGS =
TEST_FLAGS =

# Targets
all: build

build:
	$(GOBUILD) $(BIN_DIR)/$(PROJECT_NAME) $(BUILD_FLAGS) $(SRC_DIR)/main.go

test:
	$(GOTEST) $(TEST_FLAGS) ./...

clean:
	rm -rf $(BUILD_DIR)

install:
	go install ./...

run:
	$(BIN_DIR)/$(PROJECT_NAME)

# CLI commands
cli:
	$(BIN_DIR)/$(PROJECT_NAME) --help

run-cli:
	$(BIN_DIR)/$(PROJECT_NAME) $(ARGS)

run-cli-default:
	$(BIN_DIR)/$(PROJECT_NAME) rename ./testdata --ext=".jpg"

run-generate-metadata:
	$(BIN_DIR)/$(PROJECT_NAME) generate-metadata ./testdata --output=./testdata/generated_metadata.csv

run-update-metadata:
	$(BIN_DIR)/$(PROJECT_NAME) update-metadata ./testdata --input=./testdata/metadata.csv

run-generate:
	go run main.go generate-metadata ./testdata --output=./testdata/generated_metadata.csv
# Dependencies
depend:
	go get ./...


.PHONY: all build test clean install run cli run-cli run-cli-default run-generate-metadata run-update-metadata depend