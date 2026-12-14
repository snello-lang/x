-- Copyright 2026 The Snello Programming Language. All rights reserved.
-- Use of this source code is governed by a BSD-style
-- license that can be found in the LICENSE file.

-- The database x/sql/postgres's tests run in and a role for each login
-- the driver speaks, each with the password the setup's connection
-- strings give: snello_scram, kept as SCRAM-SHA-256, which owns the
-- database; snello_md5, kept as MD5, so the server asks for MD5;
-- snello_password, asked for in cleartext; and snello_trust, asked for
-- none. None is a superuser, so the tests run as a program does.
CREATE ROLE snello_scram LOGIN PASSWORD 'secret';
SET password_encryption = 'md5';
CREATE ROLE snello_md5 LOGIN PASSWORD 'secret';
RESET password_encryption;
CREATE ROLE snello_password LOGIN PASSWORD 'secret';
CREATE ROLE snello_trust LOGIN;
CREATE DATABASE snello_test OWNER snello_scram;
