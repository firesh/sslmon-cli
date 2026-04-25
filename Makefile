NAME := sslmon
VERSION := 1.0.0
DIST := dist
LDFLAGS := -s -w

PLATFORMS := \
	darwin/amd64 \
	darwin/arm64 \
	linux/amd64 \
	linux/arm64 \
	windows/amd64

.PHONY: build build-all test clean

build:
	go build -ldflags "$(LDFLAGS)" -o $(NAME) .

build-all:
	@mkdir -p $(DIST)
	@for p in $(PLATFORMS); do \
		os=$$(echo $$p | cut -d/ -f1); \
		arch=$$(echo $$p | cut -d/ -f2); \
		out=$(DIST)/$(NAME)-$$os-$$arch; \
		if [ "$$os" = "windows" ]; then out="$$out.exe"; fi; \
		echo "Building $$os/$$arch..."; \
		GOOS=$$os GOARCH=$$arch go build -ldflags "$(LDFLAGS)" -o $$out .; \
		if [ "$$os" = "windows" ]; then \
			cd $(DIST) && zip -q $(NAME)-$$os-$$arch.zip $$(basename $$out) && rm -f $$(basename $$out); \
		else \
			tar -czf $$out.tar.gz -C $(DIST) $$(basename $$out) && rm -f $$out; \
		fi; \
	done
	@echo "Done. Artifacts in $(DIST)/"

test:
	go test ./... -v -count=1

clean:
	rm -rf $(DIST) $(NAME) $(NAME).exe
