# Copyright 2026 The Snello Programming Language. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# The commands every package of the module is tested and checked with,
# each over every package, found as the directories that hold Snello
# files: snello test and snello check take one package at a time.
# make release-prepare VERSION=X.Y.Z writes a release's changelog for
# the pull request that prepares it, and make release-dry-run does what
# the release workflow does on a tag, publishing nothing; scripts/README.md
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
# make crypto-vectors fetches the test vectors of x/crypto that are too many
# to keep in this repository, Wycheproof's and those of NIST's ACVP, into
# CRYPTO_VECTORS, each at a pinned commit and checked by its SHA-256. make
# test runs the tests that read them once they are there, and skips them
# otherwise.
#
# make test-postgres runs x/sql's tests against a real PostgreSQL, all
# in Docker: the server, the major version POSTGRES_VERSION names, in a
# container of the official image, a download the first time, given
# the database and the roles of .github/ci/postgres, a role for each
# login, as CI has them; and the tests in a container of SNELLO_IMAGE,
# Snello's development image, which make image in Snello's repository
# builds, with the compiler built from the checkout SNELLO_SOURCE names,
# every variable the tests read set, and a test that skips failing the
# run, as in CI. The server, its network and its socket's volume are
# removed when the tests end; the volume x-test-postgres-cache keeps
# the builds' caches.
#
# make test-crypto checks x/crypto from outside in a container of
# SNELLO_IMAGE, as CI does on its runners: against OpenSSL on random
# questions, under valgrind for a branch or an address that depends on a
# secret, and for a key left in memory. CHECKS names some of them alone,
# and timing, which measures whether the time taken tells of a secret and
# which CI does not run (make test-crypto CHECKS=timing).
#
# make examples builds and runs each program of examples, a module of
# its own that uses x's packages as a program does, and holds what each
# prints to its expected.txt. make generate runs each package's
# generate program, which writes its table.snello from the data pinned
# beside it, or from the constants of a standard that it holds.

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
CRYPTO_VECTORS ?= $(patsubst %/,%,$(or $(TMPDIR),/tmp))/x-crypto-vectors
POSTGRES_VERSION ?= 17
POSTGRES_TEST = x-test-postgres
CHECKS ?=
SNELLO_SOURCE ?= ../snello
SNELLO_IMAGE ?= snello-dev
GENERATED = $(sort $(patsubst ./%/generate,%,$(shell find . -path '*/generate' -type d -not -path './.git/*')))

PACKAGES = $(shell find . -name '*.snello' -not -path './.git/*' -exec dirname {} \; | sort -u)
TESTED = $(shell find . -name '*_test.snello' -not -path './.git/*' -exec dirname {} \; | sort -u)

.PHONY: test test-postgres test-crypto check fmt examples generate bench bench-http bench-silesia xml-suite crypto-vectors release-prepare release-dry-run

test:
	@status=0; suite=""; if [ -f "$(XML_SUITE)/xmlconf.xml" ]; then suite="$(XML_SUITE)"; fi; \
	vectors=""; if [ -d "$(CRYPTO_VECTORS)/wycheproof" ]; then vectors="$(CRYPTO_VECTORS)"; fi; \
	for p in $(TESTED); do XML_SUITE="$$suite" CRYPTO_VECTORS="$$vectors" $(SNELLO) test $$p || status=1; done; exit $$status

test-postgres:
	@set -e; server=$(POSTGRES_TEST)-$(POSTGRES_VERSION); network=$(POSTGRES_TEST); socket=$(POSTGRES_TEST)-socket; \
	docker rm -f $$server >/dev/null 2>&1 || true; \
	docker volume rm $$socket >/dev/null 2>&1 || true; \
	docker network create $$network >/dev/null 2>&1 || true; \
	trap "docker rm -f $$server >/dev/null; docker volume rm $$socket >/dev/null; docker network rm $$network >/dev/null" EXIT; \
	docker run -d --name $$server --network $$network --memory 1g -v $$socket:/var/run/postgresql \
		-e POSTGRES_PASSWORD=secret postgres:$(POSTGRES_VERSION)-alpine >/dev/null; \
	until docker exec $$server pg_isready -q -h 127.0.0.1; do sleep 1; done; \
	docker exec -i -u postgres $$server psql -q -v ON_ERROR_STOP=1 -f - < .github/ci/postgres/setup.sql; \
	sed -e 's|127.0.0.1/32|0.0.0.0/0|' -e 's|::1/128 |::/0    |' .github/ci/postgres/pg_hba.conf | \
		docker exec -i $$server sh -c 'cat > "$$PGDATA/pg_hba.conf"'; \
	docker exec -u postgres $$server psql -q -c 'SELECT pg_reload_conf()' >/dev/null; \
	database=$$server:5432/snello_test; \
	docker run --rm --network $$network --memory 4g -v $$socket:/var/run/postgresql \
		-v "$(CURDIR)":/x -v "$(abspath $(SNELLO_SOURCE))":/snello:ro -v $(POSTGRES_TEST)-cache:/cache \
		-e HOME=/cache -e GOCACHE=/cache/go -e POSTGRES_TEST_SOCKET=/var/run/postgresql \
		-e POSTGRES_TEST_DATABASE=postgres://snello_scram:secret@$$database \
		-e POSTGRES_TEST_MD5_DATABASE=postgres://snello_md5:secret@$$database \
		-e POSTGRES_TEST_PASSWORD_DATABASE=postgres://snello_password:secret@$$database \
		-e POSTGRES_TEST_TRUST_DATABASE=postgres://snello_trust@$$database \
		$(SNELLO_IMAGE) sh -c 'cd /snello && go build -buildvcs=false -o /cache/bin/snello ./cmd/snello && cd /x && \
			status=0; /cache/bin/snello test -v ./sql/... > /cache/sql.txt 2>&1 || status=1; cat /cache/sql.txt; \
			if grep -q -- "--- SKIP" /cache/sql.txt; then echo "a test skipped: its server was not reached"; status=1; fi; exit $$status'

test-crypto:
	docker run --rm --memory 4g -v "$(CURDIR)":/x -v "$(abspath $(SNELLO_SOURCE))":/snello:ro \
		-v x-test-crypto-cache:/cache -e HOME=/cache -e GOCACHE=/cache/go -e ASKED -e SEED \
		$(SNELLO_IMAGE) sh -c 'cd /snello && go build -buildvcs=false -o /cache/bin/snello ./cmd/snello && \
			SNELLO=/cache/bin/snello sh /x/.github/ci/crypto/run.sh $(CHECKS)'

xml-suite:
	@set -e; directory="$$(dirname "$(XML_SUITE)")"; mkdir -p "$$directory"; cd "$$directory"; \
	curl -fsSL -o xmlts20130923.tar.gz "$(XML_SUITE_URL)"; \
	echo "$(XML_SUITE_SHA256)  xmlts20130923.tar.gz" | shasum -a 256 -c -; \
	tar -xzf xmlts20130923.tar.gz; \
	echo "the W3C XML Conformance Test Suite is in $(XML_SUITE)"

crypto-vectors:
	@sh .github/ci/crypto/vectors.sh "$(CRYPTO_VECTORS)"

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
	for dir in examples/*/; do \
		name=$$(basename "$$dir"); \
		if (cd examples && $(SNELLO) run "./$$name" 2>&1) | cmp -s - "$$dir/expected.txt"; then echo "ok   examples/$$name"; \
		else echo "FAIL examples/$$name printed:"; (cd examples && $(SNELLO) run "./$$name" 2>&1); status=1; fi; \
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
	sh scripts/prepare.sh "$(VERSION)"

release-dry-run:
	SNELLO=$(SNELLO) sh scripts/dry-run.sh $(VERSION)
