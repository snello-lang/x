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
#
# The benchmarks set each library beside its counterpart in Go, run on
# one machine whose numbers are named with it: make bench runs every
# package's rows in Snello and the same rows in Go, COUNT runs each, or
# the packages BENCHED names (make bench BENCHED="regexp url"), regexp's
# over the corpus its generator writes to REGEXP_CORPUS; make bench-http
# loads x/http, fasthttp and net/http with wrk, COUNT rounds; make
# bench-silesia SILESIA=DIRECTORY compresses the Silesia corpus, which is
# a download and not in this repository. Each needs go, and bench-http
# curl, wrk and python3.

SNELLO ?= snello
COUNT ?= 3
BENCHED ?= $(sort $(patsubst ./%/bench/snello/bench,%,$(shell find . -path '*/bench/snello/bench' -type d -not -path './.git/*')))
REGEXP_CORPUS ?= $(patsubst %/,%,$(or $(TMPDIR),/tmp))/x-regexp-corpus.txt
SILESIA_FILES ?= dickens,mozilla,mr,nci,ooffice,osdb,reymont,samba,sao,webster,x-ray,xml
SILESIA_LEVELS ?= 1,6,9
SILESIA_URL = https://sun.aei.polsl.pl/~sdeor/corpus/silesia.zip

PACKAGES = $(shell find . -name '*.snello' -not -path './.git/*' -exec dirname {} \; | sort -u)
TESTED = $(shell find . -name '*_test.snello' -not -path './.git/*' -exec dirname {} \; | sort -u)

.PHONY: test check fmt bench bench-http bench-silesia release-prepare release-dry-run

test:
	@status=0; for p in $(TESTED); do $(SNELLO) test $$p || status=1; done; exit $$status

check:
	@status=0; for p in $(PACKAGES); do $(SNELLO) check $$p || status=1; done; \
	unformatted="$$($(SNELLO) fmt -l .)"; \
	if [ -n "$$unformatted" ]; then echo "not laid out as snello fmt lays them out, make fmt fixes them:"; echo "$$unformatted"; status=1; fi; \
	exit $$status

fmt:
	$(SNELLO) fmt .

bench:
	@status=0; \
	for p in $(BENCHED); do \
		echo "== $$p"; \
		if [ "$$p" = regexp ]; then (cd regexp/bench/go && go run ./corpus "$(REGEXP_CORPUS)") || status=1; fi; \
		(cd $$p/bench/snello && REGEXP_CORPUS="$(REGEXP_CORPUS)" $(SNELLO) test -bench . -count $(COUNT) ./bench) || status=1; \
		(cd $$p/bench/go && REGEXP_CORPUS="$(REGEXP_CORPUS)" go test -run '^$$' -bench . -benchmem -count $(COUNT)) || status=1; \
	done; \
	exit $$status

bench-http:
	SNELLO=$(SNELLO) python3 -I http/bench/measure.py --rounds $(COUNT)

bench-silesia:
	@if [ -z "$(SILESIA)" ]; then echo "SILESIA names the directory of the Silesia corpus, unzipped from $(SILESIA_URL)"; exit 1; fi
	cd compress/bench/silesia/snello && $(SNELLO) run ./main "$(abspath $(SILESIA))" $(SILESIA_FILES) $(SILESIA_LEVELS) $(COUNT)
	cd compress/bench/silesia/go && go run . "$(abspath $(SILESIA))" $(SILESIA_FILES) $(SILESIA_LEVELS) $(COUNT)

release-prepare:
	sh _release/prepare.sh "$(VERSION)"

release-dry-run:
	SNELLO=$(SNELLO) sh _release/dry-run.sh $(VERSION)
