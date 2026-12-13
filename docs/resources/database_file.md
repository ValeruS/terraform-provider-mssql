# mssql_database_file

The `mssql_database_file` resource manages a secondary data file of the `PRIMARY` filegroup, or a secondary log file, of a database. The primary data file and the first log file are managed by the `primary_file` and `log_file` blocks of the [`mssql_database`](https://registry.terraform.io/providers/ValeruS/mssql/latest/docs/resources/database) resource.

Each file is a separate resource, so files can be added and removed with `for_each` without touching the other files.

~> **Note:** SQL Server removes only an empty file. A data file that holds data is emptied first, moving its data to the other files of the filegroup, only when `empty_file_on_destroy` is `true`. A log file that holds active log records cannot be removed until they are no longer active, for example after a log backup.

-> **Note:** This resource is not supported on Azure SQL Database and Azure SQL Managed Instance, where the files are managed by Azure. On AWS RDS use a path under `rdsdbdata\data`, e.g. `H:\rdsdbdata\data\example_data.mdf`. The directory must exist and the SQL Server service account must be able to write to it.

## Example Usage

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

resource "mssql_database_file" "data" {
  for_each = {
    example_data2 = "/var/opt/mssql/data/example_data2.ndf"
    example_data3 = "/var/opt/mssql/data/example_data3.ndf"
  }

  server {
    host = "localhost"
    login {
      username = "sa"
      password = "MySuperSecr3t!"
    }
  }

  database              = mssql_database.example.database_name
  name                  = each.key
  filename              = each.value
  initial_size_mb       = 100
  max_size_mb           = 1024
  file_growth_mb        = 64
  empty_file_on_destroy = true
}

resource "mssql_database_file" "log" {
  server {
    host = "localhost"
    login {
      username = "sa"
      password = "MySuperSecr3t!"
    }
  }

  database = mssql_database.example.database_name
  name     = "example_log2"
  filename = "/var/opt/mssql/data/example_log2.ldf"
  type     = "LOG"
}
```

## Argument Reference

The following arguments are supported:

* `server` - (Required) Server and login details for the SQL Server. The attributes supported in the `server` block are detailed below.
* `database` - (Required) The name of the database. Changing this forces a new resource to be created.
* `name` - (Required) The logical name of the file. Changing this resource property renames the file in place.
* `filename` - (Required) The path and file name used by the operating system. Changing this forces a new resource to be created: the file is removed and a new file is added.
* `type` - (Optional) The type of the file: `DATA` for a data file of the `PRIMARY` filegroup, or `LOG` for a log file. Defaults to `DATA`. Changing this forces a new resource to be created.
* `initial_size_mb` - (Optional) The size of the file in MB when the file is added. If not specified, the server default is used. It is not read back from the server: changing it later only changes the state, and the current size is exported as `size_mb`.
* `max_size_mb` - (Optional) The maximum size the file can grow to, in MB, or `-1` for `UNLIMITED`. If not specified, the value of the server is kept. It cannot be smaller than the current size of the file. A log file reports `UNLIMITED` as 2 TB, which is read as `-1`.
* `file_growth_mb` - (Optional) The growth of the file in MB, or `0` to turn off automatic growth. If not specified, the value of the server is kept. A file that grows by a percentage, set outside of Terraform, reads `-1`; setting a value changes it to a growth in MB.
* `empty_file_on_destroy` - (Optional) Move the data of the file to the other files of the filegroup with `DBCC SHRINKFILE (..., EMPTYFILE)` before the file is removed. Defaults to `false`: a file that is not empty cannot be removed. Moving the data can take a long time for a large file.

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

* `id` - The ID of the file, in the form `sqlserver://<host>:<port>/<database>/file/<name>`.
* `size_mb` - The current size of the file in MB.

## Import

Before importing `mssql_database_file`, you must configure the authentication to your SQL Server:

1. Using `login`, add `auth=login` to the import ID, and set the `MSSQL_USERNAME` and `MSSQL_PASSWORD` environment variables.
2. Using `azure_login`, add `auth=azure_login` to the import ID, and set the `MSSQL_TENANT_ID`, `MSSQL_CLIENT_ID` and `MSSQL_CLIENT_SECRET` environment variables.
3. Using `azuread_default_chain_auth`, add `auth=default_chain` to the import ID, together with `credential_type=<value>` or `use_oidc=true` when the configuration sets them. The `MSSQL_*` environment variables are not used.
4. Using `azuread_managed_identity_auth`, add `auth=managed_identity` to the import ID, together with `user_id=<id>` for a user-assigned identity. The `MSSQL_*` environment variables are not used.

Without `auth`, the environment variables choose the block: `azure_login` when `MSSQL_TENANT_ID`, `MSSQL_CLIENT_ID` and `MSSQL_CLIENT_SECRET` are set, otherwise `login`.

The authentication in the import ID must match the `server` block of the configuration, otherwise the next plan shows a change to the `server` block.

After that you can import a file using the server URL, database name and logical file name, e.g.

```shell
terraform import mssql_database_file.example 'sqlserver://localhost:1433/example-db/file/example_data2?auth=login'
```

`initial_size_mb` is not read back from the server and stays empty after the import.
