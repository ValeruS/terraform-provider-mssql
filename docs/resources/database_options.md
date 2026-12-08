# mssql_database_options

The `mssql_database_options` resource manages a set of `ALTER DATABASE ... SET` options of a database.

An option that is not set in the configuration is not changed: it keeps the value it has on the database, and that value is exported. Only the options whose value differs from the database are altered.

When the resource is created, the values that all the options of this resource have on the database are saved in `original_values`, including the options that are not set in the configuration, so that an option added to the configuration later is also set back to the value it had before the resource was created. They are not changed by later updates, and when the resource is destroyed the options are set back to them. When the resource is imported, the values at import are saved instead, since the values the options had before cannot be known.

~> **Note:** `recovery_model`, `auto_close` and `target_recovery_time` are supported on SQL Server only. On Azure SQL Database, setting them returns an error from the server.

## Example Usage

```hcl
resource "mssql_database_options" "example" {
  server {
    host = "localhost"
    login {
      username = "sa"
      password = "MySuperSecr3t!"
    }
  }

  database                     = "example-db"
  recovery_model               = "SIMPLE"
  allow_snapshot_isolation     = true
  auto_update_statistics_async = true
  parameterization             = "FORCED"
}
```

## Argument Reference

The following arguments are supported:

* `server` - (Required) Server and login details for the SQL Server. The attributes supported in the `server` block are detailed below.
* `database` - (Required) The name of the database to operate on. Changing this forces a new resource to be created.
* `recovery_model` - (Optional) The recovery model of the database. Valid values are `FULL`, `BULK_LOGGED` and `SIMPLE`. SQL Server only.
* `compatibility_level` - (Optional) The compatibility level of the database, for example `160` or `170`. The levels supported depend on the version of the server, which returns an error for a level it does not support.
* `allow_snapshot_isolation` - (Optional) Allows transactions to use the `SNAPSHOT` isolation level.
* `auto_close` - (Optional) Shuts the database down after the last user exits. SQL Server only.
* `auto_shrink` - (Optional) Shrinks the database files periodically.
* `auto_create_statistics` - (Optional) Creates missing statistics on columns used in query predicates.
* `auto_update_statistics` - (Optional) Updates out-of-date statistics used by a query.
* `auto_update_statistics_async` - (Optional) Updates statistics asynchronously, without making the query wait. Has no effect unless `auto_update_statistics` is `true`.
* `page_verify` - (Optional) How damaged database pages are detected. Valid values are `CHECKSUM`, `TORN_PAGE_DETECTION` and `NONE`.
* `target_recovery_time` - (Optional) The target recovery time of the database, in seconds. `0` uses automatic checkpoints. SQL Server only.
* `delayed_durability` - (Optional) The delayed durability of transactions. Valid values are `DISABLED`, `ALLOWED` and `FORCED`.
* `parameterization` - (Optional) The parameterization of queries. Valid values are `SIMPLE` and `FORCED`.
* `trustworthy` - (Optional) Allows modules that use an impersonation context to access resources outside the database.

The `server` block supports the following arguments:

* `host` - (Required) The host of the SQL Server. Changing this forces a new resource to be created.
* `port` - (Optional) The port of the SQL Server. Defaults to `1433`. Changing this forces a new resource to be created.
* `login` - (Optional) SQL Server login for managing the database resources. The attributes supported in the `login` block are detailed below.
* `azure_login` - (Optional) Azure AD login for managing the database resources. The attributes supported in the `azure_login` block are detailed below.
* `azuread_default_chain_auth` - (Optional) Use a chain of strategies for authenticating when managing the database resources. This auth strategy is very similar to how the Azure CLI authenticates. For more information, see [DefaultAzureCredential](https://github.com/Azure/azure-sdk-for-go/wiki/Set-up-Your-Environment-for-Authentication#configure-defaultazurecredential). The attributes supported in the `azuread_default_chain_auth` block are detailed below.
* `azuread_managed_identity_auth` - (Optional) Use a managed identity for authenticating when managing the database resources. This is mainly useful for specifying a user-assigned managed identity. The attributes supported in the `azuread_managed_identity_auth` block are detailed below.

The `login` block supports the following arguments:

* `username` - (Required) The username of the SQL Server login. Can also be sourced from the `MSSQL_USERNAME` environment variable.
* `password` - (Required) The password of the SQL Server login. Can also be sourced from the `MSSQL_PASSWORD` environment variable.

The `azure_login` block supports the following arguments:

* `tenant_id` - (Required) The tenant ID of the principal used to log in to the SQL Server. Can also be sourced from the `MSSQL_TENANT_ID` environment variable.
* `client_id` - (Required) The client ID of the principal used to log in to the SQL Server. Can also be sourced from the `MSSQL_CLIENT_ID` environment variable.
* `client_secret` - (Required) The client secret of the principal used to log in to the SQL Server. Can also be sourced from the `MSSQL_CLIENT_SECRET` environment variable.

The `azuread_default_chain_auth` block supports the following arguments:

* `use_oidc` - (Optional) Use a federated/OIDC credential (workload identity federation) instead of the default credential chain. Defaults to `false`. Conflicts with `credential_type`. See [OIDC environment variables](https://registry.terraform.io/providers/ValeruS/mssql/latest/docs#oidc-environment-variables) for the required environment variables.
* `credential_type` - (Optional) Use a single credential instead of the default credential chain. Conflicts with `use_oidc`. Valid values are `az_cli`, `azure_developer_cli`, `azure_pipelines`, `environment` and `workload_identity`. When omitted, the default credential chain is used. See [Credential types](https://registry.terraform.io/providers/ValeruS/mssql/latest/docs#credential-types) for details.

The `azuread_managed_identity_auth` block supports the following arguments:

* `user_id` - (Optional) ID of a user-assigned managed identity to assume. Omitting this property instructs the provider to assume a system-assigned managed identity.

-> Only one of `login`, `azure_login`, `azuread_default_chain_auth` and `azuread_managed_identity_auth` can be specified.

## Attribute Reference

All the options are exported with the value they have on the database, including the options that are not set in the configuration.

* `original_values` - The values all the options of this resource had when the resource was created or imported, as strings, including the options that are not set in the configuration. The options are set back to these values when the resource is destroyed.

## Import

Before importing `mssql_database_options`, you must configure the authentication to your SQL Server:

1. Using `login`, add `auth=login` to the import ID, and set the `MSSQL_USERNAME` and `MSSQL_PASSWORD` environment variables.
2. Using `azure_login`, add `auth=azure_login` to the import ID, and set the `MSSQL_TENANT_ID`, `MSSQL_CLIENT_ID` and `MSSQL_CLIENT_SECRET` environment variables.
3. Using `azuread_default_chain_auth`, add `auth=default_chain` to the import ID, together with `credential_type=<value>` or `use_oidc=true` when the configuration sets them. The `MSSQL_*` environment variables are not used.
4. Using `azuread_managed_identity_auth`, add `auth=managed_identity` to the import ID, together with `user_id=<id>` for a user-assigned identity. The `MSSQL_*` environment variables are not used.

Without `auth`, the environment variables choose the block: `azure_login` when `MSSQL_TENANT_ID`, `MSSQL_CLIENT_ID` and `MSSQL_CLIENT_SECRET` are set, otherwise `login`.

The authentication in the import ID must match the `server` block of the configuration, otherwise the next plan shows a change to the `server` block.

After that you can import the options of a database using the server URL and database name, e.g.

```shell
terraform import mssql_database_options.example 'mssql://example-sql-server.database.windows.net/example-db/options'
```

Using `azuread_default_chain_auth` with `credential_type = "az_cli"`:

```shell
terraform import mssql_database_options.example 'mssql://example-sql-server.database.windows.net/example-db/options?auth=default_chain&credential_type=az_cli'
```
