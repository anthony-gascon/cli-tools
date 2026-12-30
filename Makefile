INSTALLER_NAME := cli-tools-installer
BUILD_DIR      := bin
BASE_LDFLAGS   := -s -w
INST_LDFLAGS   := $(BASE_LDFLAGS) -X 'main.InstallerName=$(INSTALLER_NAME)'
TOOLS          := $(notdir $(wildcard tools/*))
PAYLOAD_DIR    := installer/bundle/payload

.PHONY: all build cross clean

all: build

# Compila las herramientas directamente en el payload temporal, empaqueta el instalador en bin/ y limpia
build:
	@mkdir -p $(BUILD_DIR)
	@rm -f $(PAYLOAD_DIR)/* && touch $(PAYLOAD_DIR)/.gitkeep
	@for tool in $(TOOLS); do \
		echo "Building payload $$tool..."; \
		CGO_ENABLED=0 go build -ldflags="$(BASE_LDFLAGS)" -o $(PAYLOAD_DIR)/$$tool ./tools/$$tool; \
	done
	@echo "Packaging $(BUILD_DIR)/$(INSTALLER_NAME)..."
	@CGO_ENABLED=0 go build -ldflags="$(INST_LDFLAGS)" -o $(BUILD_DIR)/$(INSTALLER_NAME) ./installer
	@rm -f $(PAYLOAD_DIR)/* && touch $(PAYLOAD_DIR)/.gitkeep

# Compila instaladores auto-contenidos para Linux, macOS y Windows en bin/
cross:
	@mkdir -p $(BUILD_DIR)
	@for target in linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64; do \
		os=$${target%/*}; \
		arch=$${target#*/}; \
		ext=""; \
		[ "$$os" = "windows" ] && ext=".exe"; \
		rm -f $(PAYLOAD_DIR)/* && touch $(PAYLOAD_DIR)/.gitkeep; \
		for tool in $(TOOLS); do \
			echo "  [$$os/$$arch] Building payload $$tool$$ext..."; \
			CGO_ENABLED=0 GOOS=$$os GOARCH=$$arch go build -ldflags="$(BASE_LDFLAGS)" -o $(PAYLOAD_DIR)/$$tool$$ext ./tools/$$tool; \
		done; \
		out="$(BUILD_DIR)/$(INSTALLER_NAME)-$$os-$$arch$$ext"; \
		echo "Packaging $$out..."; \
		CGO_ENABLED=0 GOOS=$$os GOARCH=$$arch go build -ldflags="$(INST_LDFLAGS)" -o $$out ./installer; \
	done
	@rm -f $(PAYLOAD_DIR)/* && touch $(PAYLOAD_DIR)/.gitkeep

clean:
	rm -rf $(BUILD_DIR) $(PAYLOAD_DIR)/*
	@touch $(PAYLOAD_DIR)/.gitkeep
