APP_NAME := rmd
OUT_DIR  ?= bin
GOOS     ?= $(shell go env GOOS)
GOARCH   ?= $(shell go env GOARCH)
LDFLAGS  := -s -w

EXT :=
ifeq ($(GOOS),windows)
	EXT := .exe
endif

.PHONY: build clean

build:
	@mkdir -p $(OUT_DIR)
	CGO_ENABLED=0 GOOS=$(GOOS) GOARCH=$(GOARCH) go build -ldflags="$(LDFLAGS)" -o $(OUT_DIR)/$(APP_NAME)$(EXT) .

clean:
	rm -rf $(OUT_DIR)
