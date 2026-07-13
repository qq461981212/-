GO_VERSION ?= 1.26.2
ROOT_DIR := $(abspath $(dir $(lastword $(MAKEFILE_LIST)))/..)
GO_BIN := $(ROOT_DIR)/.tools/go/$(GO_VERSION)/go/bin/go
GOFMT := $(ROOT_DIR)/.tools/go/$(GO_VERSION)/go/bin/gofmt

.PHONY: tools-go fmt test tidy vendor test-vendor

tools-go:
	@GO_VERSION=$(GO_VERSION) bash $(ROOT_DIR)/scripts/bootstrap_go.sh >/dev/null
	@$(GO_BIN) version

fmt: tools-go
	@$(GOFMT) -w $$(find $(ROOT_DIR)/backend -name '*.go')

tidy: tools-go
	@cd $(ROOT_DIR)/backend && GOPROXY=$${GOPROXY:-https://goproxy.cn,direct} GOSUMDB=$${GOSUMDB:-off} $(GO_BIN) mod tidy

test: tools-go tidy
	@cd $(ROOT_DIR)/backend && GOPROXY=$${GOPROXY:-https://goproxy.cn,direct} GOSUMDB=$${GOSUMDB:-off} $(GO_BIN) test ./...

# 如你希望后续断网也能构建，可先 vendor 一次（会生成 backend/vendor）
vendor: tools-go tidy
	@cd $(ROOT_DIR)/backend && GOPROXY=$${GOPROXY:-https://goproxy.cn,direct} GOSUMDB=$${GOSUMDB:-off} $(GO_BIN) mod vendor
	@echo "已生成 vendor，可用 test-vendor 断网构建"

test-vendor: tools-go
	@cd $(ROOT_DIR)/backend && $(GO_BIN) test -mod=vendor ./...

