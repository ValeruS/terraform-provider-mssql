# mssql_database

The `mssql_database` resource allows you to create and manage databases on a SQL Server instance.

-> **Azure SQL Database note:** Although `CREATE DATABASE` can be executed via T-SQL on Azure SQL Database, doing so bypasses Azure Resource Manager entirely. That means you have no control over service tier, compute size (DTUs/vCores), elastic pool membership, backup retention, or geo-replication — all of which must be configured through the Azure API. Use `azurerm_mssql_database` for Azure SQL Database lifecycle management, then use this provider to manage objects *within* those databases (users, roles, permissions, schemas).

## Example Usage

### Basic usage

```hcl
resource "mssql_database" "example" {
  server {
    host = "localhost"
    login {
      username = "sa"
      password = "MySuperSecr3t!"
    }
  }

  database_name = "example-db"
}
```

### With explicit collation

```hcl
resource "mssql_database" "example" {
  server {
    host = "localhost"
    login {
      username = "sa"
      password = "MySuperSecr3t!"
    }
  }

  database_name = "example-db"
  collation     = "SQL_Latin1_General_CP1_CI_AS"
}
```

### With explicit data and log files

```hcl
resource "mssql_database" "example" {
  server {
    host = "localhost"
    login {
      username = "sa"
      password = "MySuperSecr3t!"
    }
  }

  database_name = "example-db"

  primary_file {
    name            = "example_data"
    filename        = "/var/opt/mssql/data/example_data.mdf"
    initial_size_mb = 100
    max_size_mb     = 1024
    file_growth_mb  = 64
  }

  log_file {
    name            = "example_log"
    filename        = "/var/opt/mssql/data/example_log.ldf"
    initial_size_mb = 50
    max_size_mb     = -1
    file_growth_mb  = 64
  }
}
```

## Argument Reference

The following arguments are supported:

* `server` - (Required) Server and login details for the SQL Server. The attributes supported in the `server` block are detailed below.
* `database_name` - (Required) The name of the database. Changing this resource property modifies the existing resource.
* `collation` - (Optional) The collation of the database, e.g. `SQL_Latin1_General_CP1_CI_AS`. If not specified, the server's default collation is used. Changing this resource property modifies the existing resource.
* `primary_file` - (Optional) The primary data file (`.mdf`) of the database. At most one block. The attributes supported in the `primary_file` block are detailed below. If not specified, SQL Server creates the file in its default data directory.
* `log_file` - (Optional) The first transaction log file of the database. At most one block. Requires `primary_file`. The attributes supported in the `log_file` block are detailed below. If not specified, SQL Server creates the file in its default log directory.

-> **Note:** More data files of the `PRIMARY` filegroup and more log files are added with the `mssql_database_file` resource.

-> **Note:** `primary_file` and `log_file` are not supported on Azure SQL Database and Azure SQL Managed Instance, where the files are managed by Azure. On AWS RDS use a path under `rdsdbdata\data`, e.g. `H:\rdsdbdata\data\example_data.mdf`. The directory must exist and the SQL Server service account must be able to write to it.

The `primary_file` and `log_file` blocks support the following arguments:

* `name` - (Required) The logical name of the file. Changing this resource property renames the file in place.
* `filename` - (Required) The path and file name used by the operating system. It cannot be changed after the database is created, because moving a file requires taking the database offline.
* `initial_size_mb` - (Optional) The size of the file in MB when the database is created. If not specified, the size of the corresponding file of the `model` database is used. It is not read back from the server: changing it later only changes the state, and the current size is exported as `size_mb`.
* `max_size_mb` - (Optional) The maximum size the file can grow to, in MB, or `-1` for `UNLIMITED`. If not specified, the value of the server is kept. It cannot be smaller than the current size of the file. A log file reports `UNLIMITED` as 2 TB, which is read as `-1`.
* `file_growth_mb` - (Optional) The growth of the file in MB, or `0` to turn off automatic growth. If not specified, the value of the server is kept. A file that grows by a percentage, set outside of Terraform, reads `-1`; setting a value changes it to a growth in MB.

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

The following attributes are exported:

* `database_id` - The internal numeric ID of the database.
* `collation` - The collation of the database. Populated from the server when not explicitly set.
* `compatibility_level` - Compatibility level.
* `primary_file` - The primary data file, populated from the server when not explicitly set. Besides the arguments, it exports `size_mb`, the current size of the file in MB.
* `log_file` - The first transaction log file, populated from the server when not explicitly set. Besides the arguments, it exports `size_mb`, the current size of the file in MB.

## Import

Before importing `mssql_database`, you must configure the authentication to your SQL Server:

1. Using `login`, add `auth=login` to the import ID, and set the `MSSQL_USERNAME` and `MSSQL_PASSWORD` environment variables.
2. Using `azure_login`, add `auth=azure_login` to the import ID, and set the `MSSQL_TENANT_ID`, `MSSQL_CLIENT_ID` and `MSSQL_CLIENT_SECRET` environment variables.
3. Using `azuread_default_chain_auth`, add `auth=default_chain` to the import ID, together with `credential_type=<value>` or `use_oidc=true` when the configuration sets them. The `MSSQL_*` environment variables are not used.
4. Using `azuread_managed_identity_auth`, add `auth=managed_identity` to the import ID, together with `user_id=<id>` for a user-assigned identity. The `MSSQL_*` environment variables are not used.

Without `auth`, the environment variables choose the block: `azure_login` when `MSSQL_TENANT_ID`, `MSSQL_CLIENT_ID` and `MSSQL_CLIENT_SECRET` are set, otherwise `login`.

The authentication in the import ID must match the `server` block of the configuration, otherwise the next plan shows a change to the `server` block.

After that you can import the database using the server URL and database name, e.g.

```shell
terraform import mssql_database.example 'sqlserver://localhost:1433/database/example-db'
```
