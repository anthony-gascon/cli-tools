INSTALLER_NAME := cli-tools-installer
BUILD_DIR      := bin
INST_LDFLAGS   := -s -w -X 'main.InstallerName=$(INSTALLER_NAME)'
TOOLS          := $(notdir $(wildcard tools/*))
PAYLOAD_DIR    := installer/bundle/payload
COMP_STAGE_DIR := installer/bundle/completions

.PHONY: all build cross clean

all: build

# 1. Compila cada herramienta usando su propio Makefile y empaqueta el instalador
build:
	@mkdir -p $(BUILD_DIR)
	@rm -rf $(PAYLOAD_DIR)/* $(COMP_STAGE_DIR)/*
	@touch $(PAYLOAD_DIR)/.gitkeep $(COMP_STAGE_DIR)/.gitkeep
	@for tool in $(TOOLS); do \
		if [ -f "tools/$$tool/Makefile" ]; then \
			echo "==> Compiling $$tool..."; \
			$(MAKE) -C tools/$$tool build OUT_DIR=$(abspath $(PAYLOAD_DIR)) || exit 1; \
			if [ -d "tools/$$tool/completion" ]; then \
				mkdir -p $(COMP_STAGE_DIR)/$$tool; \
				cp -r tools/$$tool/completion/* $(COMP_STAGE_DIR)/$$tool/; \
			fi; \
		fi; \
	done
	@echo "==> Packaging $(BUILD_DIR)/$(INSTALLER_NAME)..."
	@CGO_ENABLED=0 go build -a -ldflags="$(INST_LDFLAGS)" -o $(BUILD_DIR)/$(INSTALLER_NAME) ./installer
	@rm -rf $(PAYLOAD_DIR)/* $(COMP_STAGE_DIR)/*
	@touch $(PAYLOAD_DIR)/.gitkeep $(COMP_STAGE_DIR)/.gitkeep

# 2. Compila instaladores multiplataforma llamando al Makefile de cada tool con GOOS/GOARCH
cross:
	@mkdir -p $(BUILD_DIR)
	@for target in linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64; do \
		os=$${target%/*}; \
		arch=$${target#*/}; \
		ext=""; \
		[ "$$os" = "windows" ] && ext=".exe"; \
		rm -rf $(PAYLOAD_DIR)/* $(COMP_STAGE_DIR)/*; \
		touch $(PAYLOAD_DIR)/.gitkeep $(COMP_STAGE_DIR)/.gitkeep; \
		for tool in $(TOOLS); do \
			if [ -f "tools/$$tool/Makefile" ]; then \
				echo "==> [$$os/$$arch] Compiling $$tool..."; \
				$(MAKE) -C tools/$$tool build GOOS=$$os GOARCH=$$arch OUT_DIR=$(abspath $(PAYLOAD_DIR)); \
				if [ -d "tools/$$tool/completion" ]; then \
					mkdir -p $(COMP_STAGE_DIR)/$$tool; \
					cp -r tools/$$tool/completion/* $(COMP_STAGE_DIR)/$$tool/; \
				fi; \
			fi; \
		done; \
		out="$(BUILD_DIR)/$(INSTALLER_NAME)-$$os-$$arch$$ext"; \
		echo "==> Packaging $$out..."; \
		CGO_ENABLED=0 GOOS=$$os GOARCH=$$arch go build -a -ldflags="$(INST_LDFLAGS)" -o $$out ./installer; \
	done
	@rm -rf $(PAYLOAD_DIR)/* $(COMP_STAGE_DIR)/*
	@touch $(PAYLOAD_DIR)/.gitkeep $(COMP_STAGE_DIR)/.gitkeep

clean:
	@for tool in $(TOOLS); do \
		if [ -f "tools/$$tool/Makefile" ]; then \
			$(MAKE) -C tools/$$tool clean; \
		fi; \
	done
	rm -rf $(BUILD_DIR) $(PAYLOAD_DIR)/* $(COMP_STAGE_DIR)/*
	@touch $(PAYLOAD_DIR)/.gitkeep $(COMP_STAGE_DIR)/.gitkeep
