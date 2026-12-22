VERSION ?= dev
LDFLAGS := -ldflags "-X main.version=$(VERSION)"
SIGN_IDENTITY ?= Developer ID Application: Mark Sjurseth (RR3C36U9G4)

generate:
	go generate ./internal/manpage/

build: generate
	go build $(LDFLAGS) -o runbook ./cmd/runbook

run:
	go run ./cmd/runbook

test:
	go test -v ./...

release: clean generate test
	@mkdir -p dist
	cp runbook.1 dist/
	cp _runbook dist/
	GOOS=linux   GOARCH=amd64 go build $(LDFLAGS) -o dist/runbook ./cmd/runbook && \
		tar -czf dist/runbook-$(VERSION)-linux-amd64.tar.gz -C dist runbook runbook.1 _runbook && rm dist/runbook
	GOOS=linux   GOARCH=arm64 go build $(LDFLAGS) -o dist/runbook ./cmd/runbook && \
		tar -czf dist/runbook-$(VERSION)-linux-arm64.tar.gz -C dist runbook runbook.1 _runbook && rm dist/runbook
	GOOS=darwin  GOARCH=amd64 go build $(LDFLAGS) -o dist/runbook ./cmd/runbook && \
		tar -czf dist/runbook-$(VERSION)-darwin-amd64.tar.gz -C dist runbook runbook.1 _runbook && rm dist/runbook
	GOOS=darwin  GOARCH=arm64 go build $(LDFLAGS) -o dist/runbook ./cmd/runbook && \
		tar -czf dist/runbook-$(VERSION)-darwin-arm64.tar.gz -C dist runbook runbook.1 _runbook && rm dist/runbook
	GOOS=windows GOARCH=amd64 go build $(LDFLAGS) -o dist/runbook.exe ./cmd/runbook && \
		cd dist && zip runbook-$(VERSION)-windows-amd64.zip runbook.exe runbook.1 _runbook && rm runbook.exe
	rm dist/runbook.1 dist/_runbook

clean:
	rm -rf dist/
	rm -f runbook

deploy: build install-man install-completion
	cp runbook ~/.local/bin/
	@if security find-identity -v -p codesigning 2>/dev/null | grep -q "$(SIGN_IDENTITY)"; then \
		codesign --force --sign "$(SIGN_IDENTITY)" --identifier com.msjurset.runbook --options runtime ~/.local/bin/runbook; \
	fi

install-man:
	install -d /usr/local/share/man/man1
	install -m 644 runbook.1 /usr/local/share/man/man1/runbook.1

install-completion:
	install -d ~/.oh-my-zsh/custom/completions
	install -m 644 _runbook ~/.oh-my-zsh/custom/completions/_runbook
	@echo "Refreshing zsh completions..."
	@zsh -c 'autoload -U compinit && rm -f ~/.zcompdump* && compinit' 2>/dev/null || true

.PHONY: generate build run test release clean deploy install-man install-completion
