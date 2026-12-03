GO ?= /usr/local/go/bin/go
ADMIN_DIST ?= ../bomaos-admin-plus-template/dist
ADMIN_EMBED_DIR ?= internal/adminui/dist

.PHONY: build sync-admin run test vet fmt tidy migrate clean

# Refresh the embedded admin build. Missing source dist (e.g. Docker build
# context) keeps the copy already committed under internal/adminui/dist.
sync-admin:
	@if [ -d "$(ADMIN_DIST)" ]; then \
		rm -rf "$(ADMIN_EMBED_DIR)"; \
		mkdir -p "$(ADMIN_EMBED_DIR)"; \
		cp -R "$(ADMIN_DIST)/." "$(ADMIN_EMBED_DIR)/"; \
		find "$(ADMIN_EMBED_DIR)" -name .DS_Store -delete 2>/dev/null || true; \
		echo "admin dist synced from $(ADMIN_DIST)"; \
	else \
		echo "admin dist not found at $(ADMIN_DIST); using existing embedded copy"; \
	fi

build: sync-admin
	$(GO) build -trimpath -ldflags="-s -w" -o bin/bomaos-admin-api ./cmd/server

run:
	$(GO) run ./cmd/server -env-file .env

test:
	$(GO) test ./...

vet:
	$(GO) vet ./...

fmt:
	$(GO) fmt ./...

tidy:
	$(GO) mod tidy

migrate:
	$(GO) run ./cmd/server -env-file .env -migrate

clean:
	rm -rf bin
