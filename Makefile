GOLANGCI_LINT := mise x golangci-lint@2.15.0 -- golangci-lint

.PHONY: lint
# 代码检查
lint:
	$(GOLANGCI_LINT) run -c .golangci.yml --allow-parallel-runners --timeout=10m
.PHONY: fmt
# 代码检查
fmt:
	$(GOLANGCI_LINT) fmt -v -c .golangci.yml
