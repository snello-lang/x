#!/bin/sh
# Copyright 2026 The Snello Programming Language. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# Provisions PostgreSQL for x/sql/postgres's tests on an Ubuntu runner:
# the major version POSTGRES_VERSION names, from the PostgreSQL Global
# Development Group's apt repository, in place of any the runner has;
# configured by pg_hba.conf and postgresql.conf beside this script; and
# given the database and the roles setup.sql makes, a role for each
# login the driver speaks. The connection strings the tests read are
# written to GITHUB_ENV, or printed where it is not set.
#
#   POSTGRES_VERSION=17 sh .github/ci/postgres/setup.sh
set -eu

version=${POSTGRES_VERSION:?set POSTGRES_VERSION to a major version of PostgreSQL, 17}
here=$(cd "$(dirname "$0")" && pwd)
port=5432
host=127.0.0.1
database=snello_test
password=secret
socket=/var/run/postgresql
keyring=/usr/share/postgresql-common/pgdg/apt.postgresql.org.asc

# The runner's own PostgreSQL would take the port: it goes first.
sudo systemctl stop postgresql >/dev/null 2>&1 || true
sudo apt-get purge -y -qq 'postgresql*' >/dev/null 2>&1 || true
sudo rm -rf /etc/postgresql /var/lib/postgresql

codename=$(. /etc/os-release && echo "$VERSION_CODENAME")
sudo install -d "$(dirname "$keyring")"
sudo curl -fsSL -o "$keyring" https://www.postgresql.org/media/keys/ACCC4CF8.asc
echo "deb [signed-by=$keyring] https://apt.postgresql.org/pub/repos/apt $codename-pgdg main $version" |
	sudo tee /etc/apt/sources.list.d/pgdg.list >/dev/null
sudo apt-get update -qq
sudo apt-get install -y -qq "postgresql-$version" >/dev/null

configuration=/etc/postgresql/$version/main
sudo cp "$here/pg_hba.conf" "$configuration/pg_hba.conf"
sudo cp "$here/postgresql.conf" "$configuration/conf.d/snello.conf"
sudo pg_ctlcluster "$version" main restart
# The runner's home is closed to the postgres user, so the file is read
# here and given to psql on its input.
sudo -u postgres psql -q -v ON_ERROR_STOP=1 -f - <"$here/setup.sql"

variables="POSTGRES_TEST_DATABASE=postgres://snello_scram:$password@$host:$port/$database
POSTGRES_TEST_MD5_DATABASE=postgres://snello_md5:$password@$host:$port/$database
POSTGRES_TEST_PASSWORD_DATABASE=postgres://snello_password:$password@$host:$port/$database
POSTGRES_TEST_TRUST_DATABASE=postgres://snello_trust@$host:$port/$database
POSTGRES_TEST_SOCKET=$socket"

if [ -n "${GITHUB_ENV:-}" ]; then
	echo "$variables" >>"$GITHUB_ENV"
fi

echo "$variables"
sudo -u postgres psql -At -c 'SELECT version()'
