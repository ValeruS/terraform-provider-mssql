# mssql_database_sqlscript

The `mssql_database_sqlscript` resource allows you to execute SQL scripts against a Microsoft SQL Server database. This resource is useful for managing database objects through SQL scripts, such as creating tables, views, stored procedures, or any other database objects.

## Example Usage

```hcl
# Execute an inline SQL script
resource "mssql_database_sqlscript" "create_table" {
  server {
    host = "sqlserver.example.com"
    azure_login {
      tenant_id     = "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx"
      client_id     = "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx"
      client_secret = "terriblySecretSecret"
    }
  }

  database  = "MyDatabase"
  sqlscript = base64encode(<<-SQL
    CREATE TABLE Users (
      ID INT PRIMARY KEY,
      Name NVARCHAR(100),
      Email NVARCHAR(255)
    )
  SQL
  )
  verify_object = "TABLE Users"
}

# Execute a SQL script from a file
resource "mssql_database_sqlscript" "setup_stored_proc" {
  server {
    host = "sqlserver.example.com"
    login {
      username = "admin"
      password = "password123"
    }
  }

  database      = "MyDatabase"
  sqlscript     = filebase64("scripts/stored_procedure.sql")
  verify_object = "PROCEDURE GetUsers"
}
```

## Argument Reference

The following arguments are supported:

* `server` - (Required) Server and login details for the SQL Server. The attributes supported in the `server` block are detailed below.
* `database` - (Required) The name of the database where the script will be executed. Changing this forces a new resource to be created.
* `sqlscript` - (Required) The SQL script to execute. Must be in base64 format. Changing this resource property modifies the existing resource.
* `verify_object` - (Required) Object to verify existence after script execution. Format: 'TYPE NAME' (e.g., 'TABLE Users'). Supported types:
    * `TABLE`
    * `VIEW`
    * `PROCEDURE` or `PROC`
    * `FUNCTION` or `FUNC`
    * `SCHEMA`
    * `TRIGGER` or `TRG`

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

* `id` - The ID of the SQL script resource.

## Import

Before importing `mssql_database_sqlscript`, you must configure the authentication to your SQL Server:

1. Using Azure AD authentication, you must set the following environment variables: `MSSQL_TENANT_ID`, `MSSQL_CLIENT_ID` and `MSSQL_CLIENT_SECRET`.
2. Using SQL authentication, you must set the following environment variables: `MSSQL_USERNAME` and `MSSQL_PASSWORD`.
3. Using `azuread_default_chain_auth`, add `auth=default_chain` to the import ID, together with `credential_type=<value>` or `use_oidc=true` when the configuration sets them. The `MSSQL_*` environment variables are not used.
4. Using `azuread_managed_identity_auth`, add `auth=managed_identity` to the import ID, together with `user_id=<id>` for a user-assigned identity. The `MSSQL_*` environment variables are not used.

The authentication in the import ID must match the `server` block of the configuration, otherwise the next plan shows a change to the `server` block.

After that you can import the SQL script using the server URL and `base64(databasename:verify_object)`, e.g.

```shell
terraform import mssql_database_sqlscript.example 'mssql://example-sql-server.database.windows.net/MyDatabase/sqlscript/TXlEYXRhYmFzZTpUQUJMRSBVc2Vycw=='
```

Using `azuread_default_chain_auth` with `credential_type = "az_cli"`:

```shell
terraform import mssql_database_sqlscript.example 'mssql://example-sql-server.database.windows.net/MyDatabase/sqlscript/TXlEYXRhYmFzZTpUQUJMRSBVc2Vycw==?auth=default_chain&credential_type=az_cli'
```

Note: The base64 string in the example above represents "MyDatabase:TABLE Users"

## Notes

1. The script is executed exactly as provided, so ensure proper error handling and idempotency in your SQL scripts.
2. The `verify_object` field is used to check if the script execution was successful by verifying the existence of a specific database object.
3. On deletion, no action is taken as the script has already been executed and the objects created by it remain in the database.
4. The resource supports both inline scripts and file-based scripts.
