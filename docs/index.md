# Microsoft SQL Server Provider

The SQL Server provider exposes resources used to manage the configuration of resources in a Microsoft SQL Server and an Azure SQL Database. It might also work for other Microsoft SQL Server products like Azure SQL Managed Instance, but it has not been tested against these resources.

-> The databases managed by the provider must have a compatibility level of 130 (SQL Server 2016) or higher, as the provider uses the `STRING_SPLIT` function.

## Example Usage

```hcl
terraform {
  required_providers {
    mssql = {
      source  = "ValeruS/mssql"
      version = "~> 0.10"
    }
  }
}

provider "mssql" {
  debug = false
}

resource "mssql_login" "example" {
  server {
    host = "localhost"
    login {
      username = "sa"
      password = "MySuperSecr3t!"
    }
  }

  login_name = "testlogin"
  password   = "NotSoS3cret?"
}

resource "mssql_user" "example" {
  server {
    host = "localhost"
    login {
      username = "sa"
      password = "MySuperSecr3t!"
    }
  }

  username   = "testuser"
  login_name = mssql_login.example.login_name
}
```

## Authentication

Every resource and data source takes a `server` block that configures how the provider connects to SQL Server. The `azuread_default_chain_auth` block uses the Azure Identity credential chain; its `use_oidc` and `credential_type` arguments are described below.

### OIDC environment variables

With `use_oidc = true`, the provider reads the following environment variables:

| Variable | Description |
|---|---|
| `ARM_TENANT_ID` | Tenant ID of the App Registration |
| `ARM_CLIENT_ID` | Client ID of the App Registration |
| `ARM_OIDC_TOKEN` | Signed JWT token (inline). Use this **or** `ARM_OIDC_TOKEN_FILE_PATH`. |
| `ARM_OIDC_TOKEN_FILE_PATH` | Path to a file containing the signed JWT. The file is re-read on every token refresh. |

### Credential types

`credential_type` selects a single credential instead of the default credential chain:

| Value | go-mssqldb `fedauth` | Notes |
|---|---|---|
| `az_cli` | `ActiveDirectoryAzCli` | Uses the identity signed in to the Azure CLI (`az login`). |
| `azure_developer_cli` | `ActiveDirectoryAzureDeveloperCli` | Uses the identity signed in to the Azure Developer CLI (`azd auth login`). |
| `azure_pipelines` | `ActiveDirectoryAzurePipelines` | Uses an Azure DevOps service connection (workload identity federation). Works with `TerraformTask@5` (reads `ARM_CLIENT_ID`, `ARM_TENANT_ID`, `ARM_OIDC_AZURE_SERVICE_CONNECTION_ID` and `ARM_OIDC_REQUEST_TOKEN`), or with `AzureCLI@2` / `AzurePowerShell@5` (reads `AZURESUBSCRIPTION_CLIENT_ID`, `AZURESUBSCRIPTION_TENANT_ID`, `AZURESUBSCRIPTION_SERVICE_CONNECTION_ID`, plus `SYSTEM_ACCESSTOKEN` mapped from `$(System.AccessToken)`). |
| `environment` | `ActiveDirectoryEnvironment` | Uses the `AZURE_TENANT_ID`, `AZURE_CLIENT_ID` and `AZURE_CLIENT_SECRET` / `AZURE_CLIENT_CERTIFICATE_PATH` environment variables. |
| `workload_identity` | `ActiveDirectoryWorkloadIdentity` | Uses Kubernetes workload identity (`AZURE_TENANT_ID`, `AZURE_CLIENT_ID`, `AZURE_FEDERATED_TOKEN_FILE`). |

When omitted, `ActiveDirectoryDefault` is used, so an empty `azuread_default_chain_auth {}` block keeps the default credential chain.

## Azure DevOps example with federated identity

In the Azure DevOps pipeline, export the OIDC token before the Terraform tasks:

```yaml
- task: AzureCLI@2
  displayName: 'Export OIDC token for MSSQL provider'
  inputs:
    azureSubscription: "${{ variables.serviceConnection }}"
    addSpnToEnvironment: true
    scriptType: bash
    scriptLocation: inlineScript
    inlineScript: |
      echo "##vso[task.setvariable variable=ARM_TENANT_ID]$tenantId"
      echo "##vso[task.setvariable variable=ARM_CLIENT_ID]$servicePrincipalId"
      echo "##vso[task.setvariable variable=ARM_OIDC_TOKEN]$idToken"
```

```hcl
resource "mssql_user" "example" {
  server {
    host = "example.database.windows.net"
    azuread_default_chain_auth {
      use_oidc = true
    }
  }

  database  = "dbName"
  username  = "myuser@example.com"
  object_id = "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx"
  roles     = ["db_datareader"]
}
```

## Azure DevOps example with the Azure Pipelines credential

`credential_type = "azure_pipelines"` uses an Azure DevOps service connection with workload identity federation. A new token is requested through the service connection for every new connection, so long runs are not affected by token expiry.

With `TerraformTask@5`, no extra setup is needed: for a workload identity federation service connection the task sets `ARM_CLIENT_ID`, `ARM_TENANT_ID`, `ARM_OIDC_AZURE_SERVICE_CONNECTION_ID` and `ARM_OIDC_REQUEST_TOKEN`, which the provider reads. Leave `environmentAzureRmUseIdTokenGeneration` unset (or `false`).

```yaml
- task: TerraformTask@5
  displayName: 'Terraform apply'
  inputs:
    provider: azurerm
    command: apply
    environmentServiceNameAzureRM: "${{ variables.serviceConnection }}"
```

Alternatively, run Terraform inside an `AzureCLI@2` (or `AzurePowerShell@5`) task, which sets the `AZURESUBSCRIPTION_*` variables, and map `SYSTEM_ACCESSTOKEN` explicitly:

```yaml
- task: AzureCLI@2
  displayName: 'Terraform apply'
  inputs:
    azureSubscription: "${{ variables.serviceConnection }}"
    scriptType: bash
    scriptLocation: inlineScript
    inlineScript: terraform apply -auto-approve
  env:
    SYSTEM_ACCESSTOKEN: $(System.AccessToken)
```

```hcl
resource "mssql_user" "example" {
  server {
    host = "example.database.windows.net"
    azuread_default_chain_auth {
      credential_type = "azure_pipelines"
    }
  }

  database  = "dbName"
  username  = "myuser@example.com"
  object_id = "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx"
  roles     = ["db_datareader"]
}
```

## Argument Reference

The following arguments are supported:

* `debug` - (Optional) Either `false` or `true`. Defaults to `false`. If `true`, the provider will write a debug log to `terraform-provider-mssql.log`. For Azure AD authentication the log also shows which credential was used to acquire the token (for example `DefaultAzureCredential authenticated with AzureCLICredential`); tokens are never logged.
