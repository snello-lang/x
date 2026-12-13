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
# package's rows in Snello and the same rows in Go, COUNT runs each (a
# run of snello test for each, since its -count repeats tests only), or
# the packages BENCHED names (make bench BENCHED="regexp url"), regexp's
# over the corpus its generator writes to REGEXP_CORPUS; make bench-http
# loads x/http, fasthttp and net/http with wrk, COUNT rounds; make
# bench-silesia SILESIA=DIRECTORY compresses the Silesia corpus, which is
# a download and not in this repository. Each needs go, and bench-http
# curl and wrk.
#
# make xml-suite fetches the W3C XML Conformance Test Suite into
# XML_SUITE, its archive checked by its SHA-256 and kept beside it: the
# suite's licence lets it be passed on only as its own archive, so it is
# not in this repository. make test runs x/xml's test of it once it is
# there, and skips it otherwise.
#
# make examples builds and runs each program of _examples, a module of
# its own that uses x's packages as a program does, and holds what each
# prints to its expected.txt. make generate runs each package's
# generate program, which writes its table.snello from the data pinned
# beside it.

SNELLO ?= snello
COUNT ?= 3
BENCHED ?= $(sort $(patsubst ./%/bench/snello/bench,%,$(shell find . -path '*/bench/snello/bench' -type d -not -path './.git/*')))
REGEXP_CORPUS ?= $(patsubst %/,%,$(or $(TMPDIR),/tmp))/x-regexp-corpus.txt
SILESIA_FILES ?= dickens,mozilla,mr,nci,ooffice,osdb,reymont,samba,sao,webster,x-ray,xml
SILESIA_LEVELS ?= 1,6,9
SILESIA_URL = https://sun.aei.polsl.pl/~sdeor/corpus/silesia.zip
XML_SUITE ?= $(patsubst %/,%,$(or $(TMPDIR),/tmp))/x-xml-suite/xmlconf
XML_SUITE_URL = https://www.w3.org/XML/Test/xmlts20130923.tar.gz
XML_SUITE_SHA256 = 9b61db9f5dbffa545f4b8d78422167083a8568c59bd1129f94138f936cf6fc1f
GENERATED = $(sort $(patsubst ./%/generate,%,$(shell find . -path '*/generate' -type d -not -path './.git/*')))

PACKAGES = $(shell find . -name '*.snello' -not -path './.git/*' -exec dirname {} \; | sort -u)
TESTED = $(shell find . -name '*_test.snello' -not -path './.git/*' -exec dirname {} \; | sort -u)

.PHONY: test check fmt examples generate bench bench-http bench-silesia xml-suite release-prepare release-dry-run

test:
	@status=0; suite=""; if [ -f "$(XML_SUITE)/xmlconf.xml" ]; then suite="$(XML_SUITE)"; fi; \
	for p in $(TESTED); do XML_SUITE="$$suite" $(SNELLO) test $$p || status=1; done; exit $$status

xml-suite:
	@set -e; directory="$$(dirname "$(XML_SUITE)")"; mkdir -p "$$directory"; cd "$$directory"; \
	curl -fsSL -o xmlts20130923.tar.gz "$(XML_SUITE_URL)"; \
	echo "$(XML_SUITE_SHA256)  xmlts20130923.tar.gz" | shasum -a 256 -c -; \
	tar -xzf xmlts20130923.tar.gz; \
	echo "the W3C XML Conformance Test Suite is in $(XML_SUITE)"

check:
	@status=0; for p in $(PACKAGES); do $(SNELLO) check $$p || status=1; done; \
	unformatted="$$($(SNELLO) fmt -l .)"; \
	if [ -n "$$unformatted" ]; then echo "not laid out as snello fmt lays them out, make fmt fixes them:"; echo "$$unformatted"; status=1; fi; \
	exit $$status

fmt:
	$(SNELLO) fmt .

generate:
	@status=0; \
	for dir in $(GENERATED); do \
		(cd "$$dir" && $(SNELLO) run ./generate) || status=1; \
	done; \
	exit $$status

examples:
	@status=0; \
	for dir in _examples/*/; do \
		name=$$(basename "$$dir"); \
		if (cd _examples && $(SNELLO) run "./$$name" 2>&1) | cmp -s - "$$dir/expected.txt"; then echo "ok   _examples/$$name"; \
		else echo "FAIL _examples/$$name printed:"; (cd _examples && $(SNELLO) run "./$$name" 2>&1); status=1; fi; \
	done; \
	exit $$status

bench:
	@status=0; \
	for p in $(BENCHED); do \
		echo "== $$p"; \
		if [ "$$p" = regexp ]; then (cd regexp/bench/go && go run ./corpus "$(REGEXP_CORPUS)") || status=1; fi; \
		for round in $$(seq $(COUNT)); do (cd $$p/bench/snello && REGEXP_CORPUS="$(REGEXP_CORPUS)" $(SNELLO) test -bench . ./bench) || status=1; done; \
		(cd $$p/bench/go && REGEXP_CORPUS="$(REGEXP_CORPUS)" go test -run '^$$' -bench . -benchmem -count $(COUNT)) || status=1; \
	done; \
	exit $$status

bench-http:
	cd http/bench/snello && SNELLO=$(SNELLO) $(SNELLO) run ./measure --rounds $(COUNT)

bench-silesia:
	@if [ -z "$(SILESIA)" ]; then echo "SILESIA names the directory of the Silesia corpus, unzipped from $(SILESIA_URL)"; exit 1; fi
	cd compress/bench/silesia/snello && $(SNELLO) run ./main "$(abspath $(SILESIA))" $(SILESIA_FILES) $(SILESIA_LEVELS) $(COUNT)
	cd compress/bench/silesia/go && go run . "$(abspath $(SILESIA))" $(SILESIA_FILES) $(SILESIA_LEVELS) $(COUNT)

release-prepare:
	sh _release/prepare.sh "$(VERSION)"

release-dry-run:
	SNELLO=$(SNELLO) sh _release/dry-run.sh $(VERSION)
