# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.16.1]

### Fixed

- `mssql_database` and the `mssql_database` data source work again on Azure SQL Database: reading the data and log
  files failed there with `Invalid object name 'sys.master_files'`. The files are skipped on Azure SQL Database, where
  Azure manages them

### Changed

- `mssql_login` `sid` and `mssql_database` `collation` are checked by the validators of the provider, and the error
  names the argument and the value given

## [0.16.0]

### Added

- `mssql_database` `primary_file` and `log_file`: at most one block each, with `name`, `filename`, `size_mb`,
  `max_size_mb` (`-1` for `UNLIMITED`) and `file_growth_mb` (`0` for no growth, read as `-1` when the growth is in
  percent). They set the primary data file and the log file at create. `name`, `size_mb`, `max_size_mb` and
  `file_growth_mb` are changed in place; changing `filename` on an existing database is an error. The file grows by
  itself, so a `size_mb` smaller than or equal to the current size shows no difference in the plan. Not supported on
  Azure SQL Database and Azure SQL Managed Instance
- `mssql_database_file` resource: add more data files to the `PRIMARY` filegroup and more log files of a database,
  with `type` (`DATA` or `LOG`), `size_mb`, `max_size_mb` and `file_growth_mb`. `name` is renamed in place. On destroy
  the file is emptied with `DBCC SHRINKFILE ... EMPTYFILE` before it is removed; set `empty_file_on_destroy` to
  `false` to skip it. Import with `.../<database>/file/<name>`
- `mssql_database` data source returns `primary_file` and `log_file` with all the data files of the `PRIMARY`
  filegroup and all the log files

### Changed

- `mssql_user` reads the user and its login in one query, matching the login by SID
- `mssql_user` sets `default_language` only for users without a login in a contained database
- `mssql_entraid_login` applies `object_id` on every server and reads only Microsoft Entra ID logins
- Azure SQL Database is detected with `SERVERPROPERTY('EngineEdition')` instead of `@@VERSION`

## [0.15.0]

### Added

- `mssql_login` `check_policy` (default `true`) and `check_expiration` (default `false`): set `CHECK_POLICY` and
  `CHECK_EXPIRATION` of the login. `check_expiration` can only be `true` when `check_policy` is `true`. They do not
  apply to Azure SQL Database. The `mssql_login` data source returns both

### Changed

- `mssql_login` renames the login in place when `login_name` changes, instead of creating it again, so its SID and the
  database users mapped to it are kept
- `mssql_login` `sid` is checked at plan time to be `0x` followed by hexadecimal digits

### Fixed

- `mssql_login` `default_database` and `default_language` are applied on Azure SQL Managed Instance; they were skipped
  as on Azure SQL Database

## [0.14.0]

### Added

- `mssql_external_datasource` resource and data source: manage and read the external data sources of a database on
  SQL Server and Azure SQL Database. `type` is optional (`BLOB_STORAGE`, `RDBMS` or `SHARD_MAP_MANAGER`): leave it out
  for a data source whose kind comes from the prefix of `location`, such as `abs://` or `s3://`. `credential_name` is
  optional, and removing it creates the data source again. `remote_database_name` and `shard_map_name` are supported
  on Azure SQL Database only, `connection_options` and `pushdown` on SQL Server only. Import with
  `.../<database>/externaldatasource/<name>`

### Changed

- `mssql_azure_external_datasource` resource and data source are deprecated; use `mssql_external_datasource` instead

## [0.13.0]

### Added

- `mssql_database_options` resource and data source: manage and read the `ALTER DATABASE ... SET` options of a
  database: `recovery_model`, `compatibility_level`, `allow_snapshot_isolation`, `auto_close`, `auto_shrink`,
  `auto_create_statistics`, `auto_update_statistics`, `auto_update_statistics_async`, `page_verify`,
  `target_recovery_time`, `delayed_durability`, `parameterization` and `trustworthy`. An option that is not set keeps
  its value on the database. The values the options have before the resource is created are saved in
  `original_values` and set back on destroy; import with `.../<database>/options` saves the values at import instead.
  `recovery_model`, `auto_close` and `target_recovery_time` are supported on SQL Server only

## [0.12.0]

### Added

- `mssql_server_permission` resource and data source: grant and read the server-level permissions of a login or a
  server role (SQL Server and Azure SQL Managed Instance)
- `mssql_database_role_member` resource and data source: manage and read the members of a database role. The resource
  manages only the members listed in `members`; import with `.../<database>/role_member/<role>`

### Changed

- **Breaking:** `mssql_user` `roles` is no longer managed when it is not set: the role membership of the user is left
  untouched instead of being removed. Set `roles = []` to remove the user from all roles
- `mssql_user` `roles` is deprecated; use `mssql_database_role_member` instead
- `mssql_user` adds and removes only the changed roles.
- The databases must have a compatibility level of 130 (SQL Server 2016) or higher; the provider no longer creates its
  own `String_Split` function

## [0.11.0]

### Added

- `mssql_database_masterkey` import: `.../<database>/masterkey/password` reads the password from the
  `MSSQL_MASTERKEY_PASSWORD` environment variable, checks that it decrypts the master key and saves it in the state;
  `.../<database>/masterkey/password_wo_version/<n>` imports a key managed with `password_wo` and sets
  `password_wo_version` to `<n>`
- `mssql_login` import with the password: `.../login/<login_name>/password` reads the password from the
  `MSSQL_LOGIN_PASSWORD` environment variable, checks it against the login and saves it in the state;
  `.../login/<login_name>/password_wo_version/<n>` imports a login managed with `password_wo`. The import ID without a
  password is still accepted
- `auth=login` and `auth=azure_login` in the import ID, next to `auth=default_chain` and `auth=managed_identity`, to
  choose the `server` block of the imported resource

### Changed

- **Breaking:** `mssql_database_sqlscript` is redesigned. `sqlscript` and `verify_object` are replaced by
  `create_script`, a plain-text script (use `file()` or `templatefile()` for a script in a file), and `delete_script`,
  which runs on destroy. `create_script` runs again, in place, when it or `triggers` change. The batches of a script,
  separated by `GO` or `GO <n>`, run on one connection. Import with `.../<database>/sqlscript/<name>`: the first apply
  after the import stores the scripts without running them
- **Breaking:** `azure=true` and `azure=false` in the import ID are replaced by `auth=azure_login` and `auth=login`.
  Without `auth`, credentials in the import ID choose the `server` block; otherwise `azure_login` is used when its
  environment variables are set, then `login`
- The default connection timeout is 5 minutes instead of 30 seconds
- SQL identifiers can contain spaces (not leading or trailing) and `$`
- `mssql_database_credential`: `secret` and `secret_wo` accept up to 4000 characters, so that a
  `SHARED ACCESS SIGNATURE` token fits

### Fixed

- Role, member, schema, owner and user names with special characters are quoted in the generated T-SQL; the login
  `sid` is validated instead of being concatenated
- `mssql_database_permissions` detects a dropped user, reads permissions granted `WITH GRANT OPTION` and revokes them
  with `CASCADE`
- A user whose login was dropped (orphaned user) no longer fails to read
- Server role members and login SIDs are compared case-insensitively, so a different case no longer shows a change
- `mssql_azure_external_datasource` no longer fails validation while values are unknown during plan
- The credentials in the query string of an import ID no longer appear in error messages or in the debug log; the
  debug log file is readable by its owner only
- The Azure credential and its token are reused for the connections of a resource, and getting a token is bounded by
  the connection timeout
- Import ID error messages show the expected ID format
- Documentation wording, formatting and examples

## [0.10.0]

### Added

- `mssql_database_schema_permission` resource and data source: grant and revoke permissions on a schema for a database
  principal, a user or a role (`GRANT ... ON SCHEMA::`), with in-place updates and import
  (`.../<database>/schema_permission/<schema_name>/<principal_name>`)
- `mssql_database_object_permission` resource and data source: grant and revoke permissions on a database object
  (table, view, procedure, function, sequence or synonym), or on one of its columns with `column_name`, for a database
  principal, a user or a role (`GRANT ... ON OBJECT::`), with in-place updates and import
  (`.../<database>/object_permission/<schema_name>/<object_name>/<principal_name>[/<column_name>]`)

## [0.9.2]

### Fixed

- Changing the `server` block from `login` or `azure_login` to another authentication method now connects with the new
  method on update; previously the update still used the removed block, with empty credentials, and failed

## [0.9.1]

### Fixed

- `mssql_database_permissions` now reads only database-level permissions; previously permissions granted on a schema
  or an object were read as database permissions and the next plan tried to change them

## [0.9.0]

### Added

- Import with `azuread_default_chain_auth` and `azuread_managed_identity_auth`: add `auth=default_chain` (with optional
  `credential_type` or `use_oidc`) or `auth=managed_identity` (with optional `user_id`) to the import ID, so the
  imported `server` block matches the configuration
- `password_wo` and `password_wo_version` arguments on `mssql_login`, `mssql_user` and `mssql_database_masterkey`: a
  write-only password that is never stored in the plan or state (requires Terraform 1.11 or later); increment
  `password_wo_version` to apply a new password. On `mssql_login` and `mssql_database_masterkey`, exactly one of
  `password` and `password_wo` must be specified; `mssql_login` sets the password on update only when `password` or
  `password_wo_version` changes
- `secret_wo` and `secret_wo_version` arguments on `mssql_database_credential`: a write-only secret that is never stored
  in the plan or state (requires Terraform 1.11 or later); increment `secret_wo_version` to apply a new secret
- `mssql_entraid_login`: import a login created with `object_id` by adding the Object ID after the login name in the
  import ID (`.../login/<login_name>/<object_id>`); previously `object_id` was not imported and the next plan replaced
  the login
- `mssql_user`: import a user created with `object_id` by adding it after the user name in the import ID
  (`.../<database>/user/<username>/<object_id>`); previously `object_id` was not imported and the next plan replaced the
  user

### Changed

- Make minimum terraform version 1.11, required for the write-only arguments
- `mssql_entraid_login` and `mssql_user`: `object_id` must be a valid UUID

### Fixed

- An empty `azuread_managed_identity_auth {}` block now uses the system-assigned managed identity; previously it was
  ignored and the connection fell back to `ActiveDirectoryDefault`, which could authenticate as a different identity
  (for example from `AZURE_*` environment variables or `az login`)
- `server` is no longer marked `ForceNew` on `mssql_azure_external_datasource`, `mssql_database_credential`,
  `mssql_database_masterkey`, `mssql_database_permissions` and `mssql_entraid_login`, as on the other resources. It had
  no effect: changing `host` or `port` still forces a new resource, and the other `server` attributes are updated in place

## [0.8.0]

### Added

- `credential_type` argument in the `azuread_default_chain_auth` block to select the credential (`az_cli`,
  `azure_developer_cli`, `azure_pipelines`, `environment`, `workload_identity`); defaults to `ActiveDirectoryDefault` when omitted.
  `azure_pipelines` works with both `TerraformTask@5` (`ARM_*` variables) and `AzureCLI@2` / `AzurePowerShell@5`
- With `debug = true`, Azure AD authentication events (which credential acquired the token, never the token itself) are
  written to the provider log

### Changed

- Upgraded to Go 1.26 and updated Go module dependencies (`go-mssqldb` v1.11.2, `azidentity` v1.15.0, `azcore` v1.24.0)

### Fixed

- Connection errors are returned immediately with the real cause (e.g. `missing environment variable AZURE_TENANT_ID`)
  instead of `db connection failed after 30s timeout`; only transient network and server start-up errors are retried
- Resources no longer require access to `master` to check that the database exists, so an Azure AD identity with a user
  only in the target database can manage it

## [0.7.3]

### Fixed

- Documentation examples: fix resource examples and HCL formatting

## [0.7.2]

### Changed

- Updated Go module dependencies to address Dependabot security alerts

## [0.7.1]

### Fixed

- Documentation for `mssql_database` resource: use `database_name` instead of `name` in argument reference

## [0.7.0]

### Added

- New resource `mssql_database` for creating and managing databases (not supported on Azure SQL Database; use `azurerm_mssql_database` there) (thanks to [@evonz-mx](https://github.com/evonz-mx))
- New data source `mssql_database` for reading database metadata from `sys.databases` (collation, `database_id`, compatibility level) (thanks to [@evonz-mx](https://github.com/evonz-mx))

### Fixed

- Fixed formatting in test cases

## [0.6.0]

### Added

- New resource `mssql_server_role_member` for managing membership in fixed and user-defined server roles
- New data source `mssql_server_role_member` for listing members of a server role
- Login-related test cases

### Changed

- Improved database permissions
- Updated module versions

### Fixed

- Fixed formatting in test cases

## [0.5.2]

### Changed

- OIDC documentation improvements thanks to [@fzavalloni](https://github.com/fzavalloni)
- Updated GitHub Actions task versions for test and release workflows

## [0.5.1]

### Added

- Native OIDC/federated identity support via `use_oidc = true` in the `azuread_default_chain_auth` block, enabling Azure DevOps
  pipelines using federated Service Connections (workload identity federation) without a client secret (thanks to [@fzavalloni](https://github.com/fzavalloni))

## [0.5.0]

### Added

- New resource `mssql_server_role` for creating and managing server-level roles in SQL Server
- New data source `mssql_server_role` for retrieving server role information

### Changed

- Improved `database_role` update logic and error handling on update
- Improved `mssql_entraid_login` resource and datasource acceptance tests
- Updated dependencies

### Fixed

- Fixed import for `mssql_entraid_login`

## [0.4.1]

### Fixed

- Improved clarity and consistency of error messages in various datasource modules to provide better context and information.

## [0.4.0]

### Added

- New resource `mssql_entraid_login` for managing Entra ID (formerly Azure AD) logins
- New data source `mssql_entraid_login` for retrieving Entra ID login information

### Changed

- Optimized resource creation and update operations

## [0.3.9]

### Changed

- Upgraded to go version 1.23
- Upgraded dependencies

### Fixed

- Minor fixes in acceptance tests

## [0.3.8]

### Added

- New resource `mssql_database_sqlscript` for executing and managing SQL scripts within databases

### Changed

- Added optional parameter `type` ('E'|'X') when creating database users from Entra ID (formerly Azure AD) when object_id is specified
- Improved resource handling to trigger recreation
- Password updates for users (contained database) are now performed in-place instead of requiring resource recreation
- Migrated authentication from ADAL (Azure Active Directory Authentication Library) to MSAL (Microsoft Authentication Library)

### Fixed

- Fixed issue where resource property updates were not properly triggering resource recreation when the SQL Server-side update operation failed

## [0.3.7]

### Fixed

- Removed unused docs

## [0.3.6] - 2024-08-26

### Added

- Added import for `mssql_azure_external_datasource`
- Added AccTest for Validation Password

### Changed

- Renamed `mssql_external_datasource` to `mssql_azure_external_datasource`
- Improve `mssql_azure_external_datasource` to check mssql version

## [0.3.5] - 2024-03-25

### Added

- Support to create the mssql login with SID
- New resource mssql_database_permissions
- New resource mssql_database_role
- New resource mssql_database_schema
- New resource mssql_database_masterkey
- New resource mssql_database_credential
- New resource mssql_external_datasource
- New datasource mssql_login
- New datasource mssql_user
- New datasource mssql_database_permissions
- New datasource mssql_database_role
- New datasource mssql_database_schema
- New datasource mssql_database_credential
- New datasource mssql_external_datasource

## [0.3.0] - 2023-12-29

### Changed

- Make minimum terraform version 1.5. Versions less than this are no longer supported ([endoflife.date](https://endoflife.date/terraform))
- Upgraded to go version 1.21.
- Upgraded dependencies.
- Replaced github.com/denisenkom/go-mssqldb with github.com/microsoft/go-mssqldb.
- Upgraded terraform dependencies.
- Improve Makefile.

## [0.2.7] - 2022-12-16

### Fixed

- Fix concurrency issue on user create/update. [PR #52](https://github.com/betr-io/terraform-provider-mssql/pull/52). Closes [#31](https://github.com/betr-io/terraform-provider-mssql/issues/31]. Thanks to [Isabel Andrade](https://github.com/beandrad) for the PR.
- Fix role reorder update issue. [PR #53](https://github.com/betr-io/terraform-provider-mssql/pull/53). Closes [#46](https://github.com/betr-io/terraform-provider-mssql/issues/46). Thanks to [Paul Brittain](https://github.com/paulbrittain) for the PR.

## [0.2.6] - 2022-11-25

### Added

- Support two of the auth forms available through the new [fedauth](https://github.com/denisenkom/go-mssqldb#azure-active-directory-authentication): `ActiveDirectoryDefault` and `ActiveDirectoryManagedIdentity` (because user-assigned identity) as these are the most useful variants. [PR #42](https://github.com/betr-io/terraform-provider-mssql/pull/42). Closes [#30](https://github.com/betr-io/terraform-provider-mssql/issues/30). Thanks to [Bittrance](https://github.com/bittrance) for the PR.
- Improve docs on managed identities. [PR #39](https://github.com/betr-io/terraform-provider-mssql/pull/36). Thanks to [Alexander Guth](https://github.com/alxy) for the PR.

## [0.2.5] - 2022-06-03

### Added

- Add SID as output attribute to the `mssql_user` resource. [PR #36](https://github.com/betr-io/terraform-provider-mssql/pull/36). Closes [#35](https://github.com/betr-io/terraform-provider-mssql/issues/35). Thanks to [rjbell](https://github.com/rjbell) for the PR.

### Changed

- Treat `password` attribute of `mssql_user` as sensitive. Closes [#37](https://github.com/betr-io/terraform-provider-mssql/issues/37).
- Fully qualify package name with Github repository. [PR #38](https://github.com/betr-io/terraform-provider-mssql/pull/38). Thanks to [Ewan Noble](https://github.com/EwanNoble) for the PR.
- Upgraded to go version 1.18
- Upgraded dependencies.
- Upgraded dependencies in test fixtures.

### Fixed

- Only get sql logins if user is not external. [PR #33](https://github.com/betr-io/terraform-provider-mssql/pull/33). Closes [#32](https://github.com/betr-io/terraform-provider-mssql/issues/32). Thanks to [Alexander Guth](https://github.com/alxy) for the PR.

## [0.2.4] - 2021-11-15

Thanks to [Richard Lavey](https://github.com/rlaveycal) ([PR #24](https://github.com/betr-io/terraform-provider-mssql/pull/24)).

### Fixed

- Race condition with String_Split causes failure ([#23](https://github.com/betr-io/terraform-provider-mssql/issues/23))

## [0.2.3] - 2021-09-16

Thanks to [Matthis Holleville](https://github.com/matthisholleville) ([PR #17](https://github.com/betr-io/terraform-provider-mssql/pull/17)), and [bruno-motacardoso](https://github.com/bruno-motacardoso) ([PR #14](https://github.com/betr-io/terraform-provider-mssql/pull/14)).

### Changed

- Add string split function, which should allow the provider to work on SQL Server 2014 (#17).
- Improved documentation (#14).

## [0.2.2] - 2021-08-24

### Changed

- Upgraded to go version 1.17.
- Upgraded dependencies.
- Upgraded dependencies in test fixtures.

## [0.2.1] - 2021-04-30

Thanks to [Anders Båtstrand](https://github.com/anderius) ([PR #8](https://github.com/betr-io/terraform-provider-mssql/pull/8), [PR #9](https://github.com/betr-io/terraform-provider-mssql/pull/9))

### Changed

- Upgrade go-mssqldb to support go version 1.16.

### Fixed

- Cannot create user because of conflicting collation. ([#6](https://github.com/betr-io/terraform-provider-mssql/issues/6))

## [0.2.0] - 2021-04-06

When it is not possible to give AD role: _Directory Readers_ to the Sql Server Identity or an AD Group, use *object_id* to add external user.

Thanks to [Brice Messeca](https://github.com/smag-bmesseca) ([PR #1](https://github.com/betr-io/terraform-provider-mssql/pull/1))

### Added

- Optional object_id attribute to mssql_user

## [0.1.1] - 2020-11-17

Update documentation and examples.

## [0.1.0] - 2020-11-17

Initial release.

### Added

- Resource `mssql_login` to manipulate logins to a SQL Server.
- Resource `mssql_user` to manipulate users in a SQL Server database.

### Fixed
- Fixed issue where resource property updates (including password, secrets, default_language, default_database) were not properly triggering resource recreation when the SQL Server-side update operation failed

[Unreleased]: https://github.com/ValeruS/terraform-provider-mssql/compare/v0.16.1...HEAD
[0.16.1]: https://github.com/ValeruS/terraform-provider-mssql/compare/v0.16.0...v0.16.1
[0.16.0]: https://github.com/ValeruS/terraform-provider-mssql/compare/v0.15.0...v0.16.0
[0.15.0]: https://github.com/ValeruS/terraform-provider-mssql/compare/v0.14.0...v0.15.0
[0.14.0]: https://github.com/ValeruS/terraform-provider-mssql/compare/v0.13.0...v0.14.0
[0.13.0]: https://github.com/ValeruS/terraform-provider-mssql/compare/v0.12.0...v0.13.0
[0.12.0]: https://github.com/ValeruS/terraform-provider-mssql/compare/v0.11.0...v0.12.0
[0.11.0]: https://github.com/ValeruS/terraform-provider-mssql/compare/v0.10.0...v0.11.0
[0.10.0]: https://github.com/ValeruS/terraform-provider-mssql/compare/v0.9.2...v0.10.0
[0.9.2]: https://github.com/ValeruS/terraform-provider-mssql/compare/v0.9.1...v0.9.2
[0.9.1]: https://github.com/ValeruS/terraform-provider-mssql/compare/v0.9.0...v0.9.1
[0.9.0]: https://github.com/ValeruS/terraform-provider-mssql/compare/v0.8.0...v0.9.0
[0.8.0]: https://github.com/ValeruS/terraform-provider-mssql/compare/v0.7.3...v0.8.0
[0.7.3]: https://github.com/ValeruS/terraform-provider-mssql/compare/v0.7.2...v0.7.3
[0.7.2]: https://github.com/ValeruS/terraform-provider-mssql/compare/v0.7.1...v0.7.2
[0.7.1]: https://github.com/ValeruS/terraform-provider-mssql/compare/v0.7.0...v0.7.1
[0.7.0]: https://github.com/ValeruS/terraform-provider-mssql/compare/v0.6.0...v0.7.0
[0.6.0]: https://github.com/ValeruS/terraform-provider-mssql/compare/v0.5.2...v0.6.0
[0.5.2]: https://github.com/ValeruS/terraform-provider-mssql/compare/v0.5.1...v0.5.2
[0.5.1]: https://github.com/ValeruS/terraform-provider-mssql/compare/v0.5.0...v0.5.1
[0.5.0]: https://github.com/ValeruS/terraform-provider-mssql/compare/v0.4.1...v0.5.0
[0.4.1]: https://github.com/ValeruS/terraform-provider-mssql/compare/v0.4.0...v0.4.1
[0.4.0]: https://github.com/ValeruS/terraform-provider-mssql/compare/v0.3.9...v0.4.0
[0.3.9]: https://github.com/ValeruS/terraform-provider-mssql/compare/v0.3.8...v0.3.9
[0.3.8]: https://github.com/ValeruS/terraform-provider-mssql/compare/v0.3.7...v0.3.8
[0.3.7]: https://github.com/ValeruS/terraform-provider-mssql/compare/v0.3.6...v0.3.7
[0.3.6]: https://github.com/ValeruS/terraform-provider-mssql/compare/v0.3.5...v0.3.6
[0.3.5]: https://github.com/ValeruS/terraform-provider-mssql/releases/tag/v0.3.5
[0.2.7]: https://github.com/betr-io/terraform-provider-mssql/compare/v0.2.6...v0.2.7
[0.2.6]: https://github.com/betr-io/terraform-provider-mssql/compare/v0.2.5...v0.2.6
[0.2.5]: https://github.com/betr-io/terraform-provider-mssql/compare/v0.2.4...v0.2.5
[0.2.4]: https://github.com/betr-io/terraform-provider-mssql/compare/v0.2.3...v0.2.4
[0.2.3]: https://github.com/betr-io/terraform-provider-mssql/compare/v0.2.2...v0.2.3
[0.2.2]: https://github.com/betr-io/terraform-provider-mssql/compare/v0.2.1...v0.2.2
[0.2.1]: https://github.com/betr-io/terraform-provider-mssql/compare/v0.2.0...v0.2.1
[0.2.0]: https://github.com/betr-io/terraform-provider-mssql/compare/v0.1.1...v0.2.0
[0.1.1]: https://github.com/betr-io/terraform-provider-mssql/compare/v0.1.0...v0.1.1
[0.1.0]: https://github.com/betr-io/terraform-provider-mssql/releases/tag/v0.1.0
