# Services for the tests in CI

A package whose tests need a service, a database or a broker, has a directory here that provisions it on the runner of a GitHub Actions job: `<service>/setup.sh` installs the service, configures it for the tests, and writes the variables the package's tests read to `$GITHUB_ENV`, the job's environment for the steps after it. The workflow runs it before the package's tests, over each version the package supports.

In every job without the service those variables are not set, and the tests that need it skip, each saying which variable to set. Locally, a service is run in Docker by a target of the Makefile from the same configuration: `make test-postgres POSTGRES_VERSION=17` runs PostgreSQL's in a container, with the database and the roles `postgres/` makes, and the tests in another.

| Directory | Service | Variables |
|---|---|---|
| `postgres/` | PostgreSQL, a major version given by `POSTGRES_VERSION`, from the PostgreSQL Global Development Group's apt repository | `POSTGRES_TEST_DATABASE`, a role logging in with SCRAM-SHA-256; `POSTGRES_TEST_MD5_DATABASE`, `POSTGRES_TEST_PASSWORD_DATABASE` and `POSTGRES_TEST_TRUST_DATABASE`, a role for each other login; `POSTGRES_TEST_SOCKET`, the server's Unix socket directory |

A service's setup runs on Ubuntu, the runner `ubuntu-latest` names, as root through `sudo`, and is written for `sh`, as every script of the repository is.
