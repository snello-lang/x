# What the tests in CI run against

A package whose tests need a service, a database or a broker, has a directory here that provisions it on the runner of a GitHub Actions job: `<service>/setup.sh` installs the service, configures it for the tests, and writes the variables the package's tests read to `$GITHUB_ENV`, the job's environment for the steps after it. The workflow runs it before the package's tests, over each version the package supports.

In every job without the service those variables are not set, and the tests that need it skip, each saying which variable to set. Locally, a service is run in Docker by a target of the Makefile from the same configuration: `make test-postgres POSTGRES_VERSION=17` runs PostgreSQL's in a container, with the database and the roles `postgres/` makes, and the tests in another.

| Directory | Service | Variables |
|---|---|---|
| `postgres/` | PostgreSQL, a major version given by `POSTGRES_VERSION`, from the PostgreSQL Global Development Group's apt repository | `POSTGRES_TEST_DATABASE`, a role logging in with SCRAM-SHA-256; `POSTGRES_TEST_MD5_DATABASE`, `POSTGRES_TEST_PASSWORD_DATABASE` and `POSTGRES_TEST_TRUST_DATABASE`, a role for each other login; `POSTGRES_TEST_SOCKET`, the server's Unix socket directory |

`crypto/` is no service: it is a module of its own with the programs that check `x/crypto` from outside, and `run.sh`, which runs them on each processor CI has and in Docker through `make test-crypto`.

| Program | What it does |
|---|---|
| `compare/` | asks random questions about every function and holds the answers to those of OpenSSL, Python and the system's `crypt`; it prints its seed, and `SEED` repeats a run |
| `memcheck/` | runs every function with its secrets marked as undefined memory, for valgrind to report a branch or an address made of one |
| `wiped/` | searches the program's own memory for a key after its use |
| `timing/` | measures whether the time taken tells of a secret; it needs a quiet machine, and CI does not run it |

`vectors.sh` fetches the test vectors that the packages' own tests read and the repository does not hold, Wycheproof's and those of NIST's ACVP, and `vectors.sha256` holds the sum of each. CI runs it before the tests, and `make crypto-vectors` runs it elsewhere.

`secret/` marks the memory, which takes valgrind's C header: it is the one C file of the repository, no library uses it, and no release holds it.

A service's setup runs on Ubuntu, the runner `ubuntu-latest` names, as root through `sudo`, and is written for `sh`, as every script of the repository is.
