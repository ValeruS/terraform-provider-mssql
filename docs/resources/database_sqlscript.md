# mssql_database_sqlscript

The `mssql_database_sqlscript` resource runs a SQL script in a SQL Server database when it is created, runs it again when the script changes, and runs a second script when it is destroyed. Use it for objects that have no dedicated resource, such as tables, views, stored procedures, functions or reference data.

Terraform tracks the text of the scripts, not the objects they create: the provider cannot read back what a script did, so it does not detect changes made outside Terraform. Use a dedicated resource, such as `mssql_database_role` or `mssql_database_schema`, when the object has one.

~> **Note:** `create_script` runs again, in place, every time it changes. Write it so that it can run more than once, for example with `CREATE OR ALTER`, `IF NOT EXISTS` or `MERGE`.

## Example Usage

### Inline script

```hcl
resource "mssql_database_sqlscript" "users" {
  server {
    host = "example-sql-server.database.windows.net"
    azure_login {
      tenant_id     = "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx"
      client_id     = "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx"
      client_secret = "terriblySecretSecret"
    }
  }

  database      = "my-database"
  create_script = <<-SQL
    IF OBJECT_ID(N'dbo.Users', N'U') IS NULL
      CREATE TABLE dbo.Users (
        ID    INT PRIMARY KEY,
        Name  NVARCHAR(100),
        Email NVARCHAR(255)
      )
  SQL
  delete_script = "DROP TABLE IF EXISTS dbo.Users"
}
```

### Script from a file

Read the script with the [`file`](https://developer.hashicorp.com/terraform/language/functions/file) function, or with [`templatefile`](https://developer.hashicorp.com/terraform/language/functions/templatefile) to pass values into it. A change to the file is a change to `create_script`, so the script runs again.

```hcl
resource "mssql_database_sqlscript" "reporting" {
  server {
    host = "example-sql-server.database.windows.net"
    azuread_default_chain_auth {}
  }

  database      = "my-database"
  create_script = templatefile("${path.module}/sql/reporting.sql", { schema = "reporting" })
  delete_script = file("${path.module}/sql/reporting_drop.sql")
}
```

`sql/reporting.sql` can hold several batches separated by `GO` lines:

```sql
IF SCHEMA_ID(N'${schema}') IS NULL EXEC (N'CREATE SCHEMA [${schema}]')
GO
CREATE OR ALTER VIEW [${schema}].[ActiveUsers] AS
  SELECT ID, Name FROM dbo.Users WHERE Email IS NOT NULL
GO
CREATE OR ALTER PROCEDURE [${schema}].[GetUser] @ID INT AS
  SELECT ID, Name, Email FROM dbo.Users WHERE ID = @ID
```

### Running the script again with triggers

`create_script` also runs again when a value in `triggers` changes, for example when a user it grants permissions to is created again:

```hcl
resource "mssql_database_sqlscript" "grants" {
  server {
    host = "example-sql-server.database.windows.net"
    azuread_default_chain_auth {}
  }

  database      = "my-database"
  create_script = "GRANT EXECUTE ON SCHEMA::[reporting] TO [app_user]"
  delete_script = "REVOKE EXECUTE ON SCHEMA::[reporting] FROM [app_user]"

  triggers = {
    user = mssql_user.app.principal_id
  }
}
```

## Argument Reference

The following arguments are supported:

* `server` - (Required) Server and login details for the SQL Server. The attributes supported in the `server` block are detailed below.
* `database` - (Required) The database the scripts run in. Changing this forces a new resource to be created: `delete_script` runs in the old database, then `create_script` in the new one.
* `create_script` - (Required) The SQL script to run when the resource is created. Changing this runs the new script; the resource is updated in place.
* `delete_script` - (Optional) The SQL script to run when the resource is destroyed. The script stored in the state runs, so it still runs after the resource is removed from the configuration. Changing this only updates the state; no script runs.
* `triggers` - (Optional) A map of arbitrary values. Changing any value runs `create_script` again; the resource is updated in place.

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

* `id` - The ID of the resource, in the form `sqlserver://host:port/database/sqlscript/<name>`. The name is a unique ID generated on create, or the name given in the import ID.

## Running the scripts

* A script is split into batches on lines that hold only `GO`. `GO n` runs the preceding batch `n` times. The batches run in order on one connection, so `#temp` tables and `SET` options are kept between them. The first batch that fails stops the script.
* When `create_script` fails during an update, the previous `create_script` and `triggers` are kept in the state, so the next plan shows the change again and the script runs again.
* When the database no longer exists, the resource is removed from the state and is created again on the next apply.
* A script runs as the principal of the `server` block, so it needs the permissions for what it does.

## Import

Import brings a script whose objects already exist in the database under Terraform, without running it. The scripts cannot be read back from the database, so the import saves only the server and the database:

1. The plan after the import shows an in-place update that adds `create_script`, `delete_script` and `triggers`.
2. The apply saves them in the state **without running any script**, and shows the warning `Imported SQL script not run`.
3. From then on, a change to `create_script` or `triggers` runs `create_script`, as for a resource created by Terraform.

If the resource is destroyed before that first apply, no script runs, as `delete_script` is not in the state yet.

Before importing `mssql_database_sqlscript`, you must configure the authentication to your SQL Server:

1. Using `login`, add `auth=login` to the import ID, and set the `MSSQL_USERNAME` and `MSSQL_PASSWORD` environment variables.
2. Using `azure_login`, add `auth=azure_login` to the import ID, and set the `MSSQL_TENANT_ID`, `MSSQL_CLIENT_ID` and `MSSQL_CLIENT_SECRET` environment variables.
3. Using `azuread_default_chain_auth`, add `auth=default_chain` to the import ID, together with `credential_type=<value>` or `use_oidc=true` when the configuration sets them. The `MSSQL_*` environment variables are not used.
4. Using `azuread_managed_identity_auth`, add `auth=managed_identity` to the import ID, together with `user_id=<id>` for a user-assigned identity. The `MSSQL_*` environment variables are not used.

Without `auth`, the environment variables choose the block: `azure_login` when `MSSQL_TENANT_ID`, `MSSQL_CLIENT_ID` and `MSSQL_CLIENT_SECRET` are set, otherwise `login`.

The authentication in the import ID must match the `server` block of the configuration, otherwise the next plan shows a change to the `server` block.

After that you can import the SQL script using the server URL, the database name and a name of your choice, which becomes the last part of the ID, e.g.

```shell
terraform import mssql_database_sqlscript.example 'mssql://example-sql-server.database.windows.net/my-database/sqlscript/reporting'
```

Using `azuread_default_chain_auth` with `credential_type = "az_cli"`:

```shell
terraform import mssql_database_sqlscript.example 'mssql://example-sql-server.database.windows.net/my-database/sqlscript/reporting?auth=default_chain&credential_type=az_cli'
```
