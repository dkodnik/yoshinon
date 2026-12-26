GOLANG ?= go
GOFMT ?= gofmt
PREFIX ?= /usr/local
BINDIR ?= $(PREFIX)/bin
MANDIR ?= $(PREFIX)/share/man
BASHCOMPDIR ?= $(PREFIX)/share/bash-completion/completions
ZSHCOMPDIR ?= $(PREFIX)/share/zsh/site-functions
FISHCOMPDIR ?= $(PREFIX)/share/fish/vendor_completions.d
SYSCONFDIR ?= /etc
DESTDIR ?=

VERSION ?= $(shell sed -n 's/^var Version_code = "\([^"]*\)".*/\1/p' main.go)
COMMIT ?= $(shell git rev-parse --short HEAD 2>/dev/null || cat version/commit.txt 2>/dev/null)
DISTDIR ?= .
DISTNAME = yoshinon-$(VERSION)
DISTFILE = $(DISTDIR)/$(DISTNAME).tar.gz

LDFLAGS ?= "-s -w -X main.Version_code=$(VERSION) -X main.Commit_id=$(COMMIT)"

.PHONY: all format test vet check format-check dist install install-compat install-aliases uninstall

all:
	$(GOLANG) mod download
	$(GOLANG) build -ldflags $(LDFLAGS) -o yoshinon main.go

format:
	$(GOFMT) -s -d -w `find . -name '*.go' -not -path './.git/*'`

format-check:
	@unformatted="$$($(GOFMT) -s -l .)"; \
	if [ -n "$$unformatted" ]; then \
		echo "The following files are not formatted with gofmt -s:"; \
		echo "$$unformatted"; \
		exit 1; \
	fi

test:
	$(GOLANG) test ./...

vet:
	$(GOLANG) vet ./...

check: format-check vet test

# Create a source tarball that builds without the repository's .git directory.
# The current commit is stored in version/commit.txt inside the archive so
# both "make" and plain "go build" still report it via --version.
dist:
	@set -eu; \
	commit="$(COMMIT)"; \
	if [ -z "$$commit" ]; then commit=unknown; fi; \
	distdir="$(DISTDIR)"; \
	name="$(DISTNAME)"; \
	archive="$(DISTFILE)"; \
	if [ "$(VERSION)" = "" ]; then \
		echo "cannot determine VERSION from main.go"; \
		exit 1; \
	fi; \
	mkdir -p "$$distdir"; \
	stage="$$(mktemp -d "$${TMPDIR:-/tmp}/yoshinon-dist.XXXXXX")"; \
	trap 'rm -rf "$$stage"' EXIT HUP INT TERM; \
	mkdir "$$stage/$$name"; \
	tar -cf - \
		--exclude='./.git' \
		--exclude='./yoshinon' \
		--exclude='./dist' \
		--exclude='*.tar.gz' \
		--exclude='./tmpfile' \
		. | tar -xf - -C "$$stage/$$name"; \
	printf '%s\n' "$$commit" > "$$stage/$$name/version/commit.txt"; \
	tar -czf "$$archive" -C "$$stage" "$$name"; \
	echo "created $$archive (commit $$commit)"

install: all
	install -d $(DESTDIR)$(BINDIR)
	install -m 0755 yoshinon $(DESTDIR)$(BINDIR)/yoshinon
	install -d $(DESTDIR)$(MANDIR)/man1
	install -m 0644 man/yoshinon.1 $(DESTDIR)$(MANDIR)/man1/yoshinon.1
	install -m 0644 man/yoshinon-wrapper.1 $(DESTDIR)$(MANDIR)/man1/yoshinon-wrapper.1
	install -d $(DESTDIR)$(BASHCOMPDIR)
	install -m 0644 contrib/completions/yoshinon.bash $(DESTDIR)$(BASHCOMPDIR)/yoshinon
	install -d $(DESTDIR)$(ZSHCOMPDIR)
	install -m 0644 contrib/completions/_yoshinon $(DESTDIR)$(ZSHCOMPDIR)/_yoshinon
	install -d $(DESTDIR)$(FISHCOMPDIR)
	install -m 0644 contrib/completions/yoshinon.fish $(DESTDIR)$(FISHCOMPDIR)/yoshinon.fish

# Install the optional dialog/whiptail compatibility tools.  /usr/local/bin
# usually comes before /usr/bin in PATH, so "dialog" and "whiptail" resolve to
# the wrapper.  This also affects non-interactive scripts.
install-compat: install
	install -m 0755 contrib/whiptail/yoshinon-wrapper.sh $(DESTDIR)$(BINDIR)/yoshinon-wrapper
	ln -sf yoshinon-wrapper $(DESTDIR)$(BINDIR)/dialog
	ln -sf yoshinon-wrapper $(DESTDIR)$(BINDIR)/whiptail

# Safer alternative: keep the system commands untouched and only add aliases
# for interactive shells.
install-aliases: install
	install -d $(DESTDIR)$(SYSCONFDIR)/profile.d
	install -m 0755 contrib/whiptail/yoshinon-wrapper.sh $(DESTDIR)$(BINDIR)/yoshinon-wrapper
	install -m 0644 contrib/whiptail/aliases.sh $(DESTDIR)$(SYSCONFDIR)/profile.d/yoshinon.sh

uninstall:
	rm -f $(DESTDIR)$(BINDIR)/yoshinon
	rm -f $(DESTDIR)$(MANDIR)/man1/yoshinon.1
	rm -f $(DESTDIR)$(MANDIR)/man1/yoshinon-wrapper.1
	rm -f $(DESTDIR)$(BASHCOMPDIR)/yoshinon
	rm -f $(DESTDIR)$(ZSHCOMPDIR)/_yoshinon
	rm -f $(DESTDIR)$(FISHCOMPDIR)/yoshinon.fish
	@for name in dialog whiptail; do \
		link="$(DESTDIR)$(BINDIR)/$$name"; \
		if [ -L "$$link" ] && [ "$$(readlink "$$link")" = "yoshinon-wrapper" ]; then \
			rm -f "$$link"; \
		fi; \
	done
	rm -f $(DESTDIR)$(BINDIR)/yoshinon-wrapper
	rm -f $(DESTDIR)$(SYSCONFDIR)/profile.d/yoshinon.sh
