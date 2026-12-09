# mssql_external_datasource

The `mssql_external_datasource` resource allows you to create and manage external data sources in SQL Server and Azure SQL Database.

The provider does not check the platform: an argument that the server does not support returns an error from the server.

~> **Note:** A database scoped credential needs a database master key, see `mssql_database_masterkey` and `mssql_database_credential`.

## Example Usage

### SQL Server: Azure Blob Storage

```hcl
resource "mssql_database_masterkey" "example" {
  server {
    host = "localhost"
    login {}
  }

  database = "example-db"
  password = var.masterkey_password
}

resource "mssql_database_credential" "example" {
  server {
    host = "localhost"
    login {}
  }

  database        = "example-db"
  credential_name = "blob-sas"
  identity_name   = "SHARED ACCESS SIGNATURE"
  secret          = var.sas_token

  depends_on = [mssql_database_masterkey.example]
}

resource "mssql_external_datasource" "abs" {
  server {
    host = "localhost"
    login {}
  }

  database         = "example-db"
  data_source_name = "example-abs"
  location         = "abs://container@account.blob.core.windows.net/"
  credential_name  = mssql_database_credential.example.credential_name
}
```

### Azure SQL Database: elastic query

```hcl
resource "mssql_database_masterkey" "example" {
  server {
    host = "example-sql-server.database.windows.net"
    azure_login {}
  }

  database = "example-db"
  password = var.masterkey_password
}

resource "mssql_database_credential" "example" {
  server {
    host = "example-sql-server.database.windows.net"
    azure_login {}
  }

  database        = "example-db"
  credential_name = "remote-login"
  identity_name   = "remote_user"
  secret          = var.remote_password

  depends_on = [mssql_database_masterkey.example]
}

resource "mssql_external_datasource" "rdbms" {
  server {
    host = "example-sql-server.database.windows.net"
    azure_login {}
  }

  database             = "example-db"
  data_source_name     = "example-rdbms"
  location             = "remote-sql-server.database.windows.net"
  credential_name      = mssql_database_credential.example.credential_name
  type                 = "RDBMS"
  remote_database_name = "remote-db"
}
```

## Argument Reference

The following arguments are supported:

* `server` - (Required) Server and login details for the SQL Server. The attributes supported in the `server` block are detailed below.
* `database` - (Required) The name of the database to operate on. Changing this forces a new resource to be created.
* `data_source_name` - (Required) The name of the external data source. Changing this forces a new resource to be created.
* `location` - (Required) The connectivity protocol and path to the external data source.
* `credential_name` - (Optional) The database scoped credential used to authenticate to the external data source. Removing it forces a new resource to be created, as a credential cannot be removed from an existing data source.
* `type` - (Optional) The type of the external data source. Valid values are `BLOB_STORAGE`, `RDBMS` and `SHARD_MAP_MANAGER`. Leave it out for a data source whose kind comes from the prefix of `location`. Changing this forces a new resource to be created.
* `remote_database_name` - (Optional) The name of the remote database. Required when `type` is `RDBMS` or `SHARD_MAP_MANAGER`, and can only be set for those types. Azure SQL Database only.
* `shard_map_name` - (Optional) The name of the shard map. Required when `type` is `SHARD_MAP_MANAGER`, and can only be set for that type. Azure SQL Database only. Changing this forces a new resource to be created.
* `connection_options` - (Optional) Additional options for the connection, such as `TrustServerCertificate=Yes`. SQL Server only.
* `pushdown` - (Optional) Whether computation can be pushed down to the external data source. When not set, the server default is used and exported. SQL Server only.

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

* `data_source_id` - The ID of the external data source.
* `credential_id` - The ID of the database scoped credential, or `0` when the data source has no credential.

## Import

Before importing `mssql_external_datasource`, you must configure the authentication to your SQL Server:

1. Using `login`, add `auth=login` to the import ID, and set the `MSSQL_USERNAME` and `MSSQL_PASSWORD` environment variables.
2. Using `azure_login`, add `auth=azure_login` to the import ID, and set the `MSSQL_TENANT_ID`, `MSSQL_CLIENT_ID` and `MSSQL_CLIENT_SECRET` environment variables.
3. Using `azuread_default_chain_auth`, add `auth=default_chain` to the import ID, together with `credential_type=<value>` or `use_oidc=true` when the configuration sets them. The `MSSQL_*` environment variables are not used.
4. Using `azuread_managed_identity_auth`, add `auth=managed_identity` to the import ID, together with `user_id=<id>` for a user-assigned identity. The `MSSQL_*` environment variables are not used.

Without `auth`, the environment variables choose the block: `azure_login` when `MSSQL_TENANT_ID`, `MSSQL_CLIENT_ID` and `MSSQL_CLIENT_SECRET` are set, otherwise `login`.

The authentication in the import ID must match the `server` block of the configuration, otherwise the next plan shows a change to the `server` block.

After that you can import the external data source using the server URL, database name and data source name, e.g.

```shell
terraform import mssql_external_datasource.example 'mssql://example-sql-server.database.windows.net/example-db/externaldatasource/data_source_name'
```

Using `azuread_default_chain_auth` with `credential_type = "az_cli"`:

```shell
terraform import mssql_external_datasource.example 'mssql://example-sql-server.database.windows.net/example-db/externaldatasource/data_source_name?auth=default_chain&credential_type=az_cli'
```
