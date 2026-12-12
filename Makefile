# Copyright 2026 The Snello Programming Language. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# The commands every package of the module is tested and checked with,
# each over every package, found as the directories that hold Snello
# files: snello test and snello check take one package at a time.
# make release-prepare VERSION=X.Y.Z writes a release's changelog for
# the pull request that prepares it, and make release-dry-run does what
# the release workflow does on a tag, publishing nothing; _release/README.md
# is the procedure.

SNELLO ?= snello

PACKAGES = $(shell find . -name '*.snello' -not -path './.git/*' -exec dirname {} \; | sort -u)
TESTED = $(shell find . -name '*_test.snello' -not -path './.git/*' -exec dirname {} \; | sort -u)

.PHONY: test check fmt release-prepare release-dry-run

test:
	@status=0; for p in $(TESTED); do $(SNELLO) test $$p || status=1; done; exit $$status

check:
	@status=0; for p in $(PACKAGES); do $(SNELLO) check $$p || status=1; done; \
	unformatted="$$($(SNELLO) fmt -l .)"; \
	if [ -n "$$unformatted" ]; then echo "not laid out as snello fmt lays them out, make fmt fixes them:"; echo "$$unformatted"; status=1; fi; \
	exit $$status

fmt:
	$(SNELLO) fmt .

release-prepare:
	sh _release/prepare.sh "$(VERSION)"

release-dry-run:
	SNELLO=$(SNELLO) sh _release/dry-run.sh $(VERSION)
