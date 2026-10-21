.PHONY: dev generate build test check setup-media setup-security hooks security

generate:
	go tool templ generate

dev: generate
	PATH="$(CURDIR)/.tools/media/bin:$$PATH" go run ./cmd/vodly

build: generate
	go build -trimpath -o bin/vodly ./cmd/vodly

test:
	go test ./...

check: generate
	go vet ./...
	go test -race ./...
	python3 -m unittest discover -s scripts -p "test_*.py"

setup-media:
	python3 -m venv .tools/media
	.tools/media/bin/pip install --disable-pip-version-check yt-dlp==2026.8.19

setup-security:
	sh scripts/setup-security.sh

hooks:
	git config core.hooksPath .githooks

security:
	python3 scripts/check-tracked.py
	.tools/bin/gitleaks git --redact --no-banner
