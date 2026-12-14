package mssql

import (
	"fmt"

	"github.com/ValeruS/terraform-provider-mssql/mssql/model"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/rs/zerolog"
)

func getLoginID(data *schema.ResourceData) string {
	host := data.Get(serverProp + ".0.host").(string)
	port := data.Get(serverProp + ".0.port").(string)
	loginName := data.Get(loginNameProp).(string)
	return fmt.Sprintf("sqlserver://%s:%s/login/%s", host, port, loginName)
}

func getUserID(data *schema.ResourceData) string {
	host := data.Get(serverProp + ".0.host").(string)
	port := data.Get(serverProp + ".0.port").(string)
	database := data.Get(databaseProp).(string)
	username := data.Get(usernameProp).(string)
	return fmt.Sprintf("sqlserver://%s:%s/%s/user/%s", host, port, database, username)
}

func getDatabasePermissionsID(data *schema.ResourceData) string {
	host := data.Get(serverProp + ".0.host").(string)
	port := data.Get(serverProp + ".0.port").(string)
	database := data.Get(databaseProp).(string)
	username := data.Get(usernameProp).(string)
	return fmt.Sprintf("sqlserver://%s:%s/%s/permission/%s", host, port, database, username)
}

func getDatabaseRoleID(data *schema.ResourceData) string {
	host := data.Get(serverProp + ".0.host").(string)
	port := data.Get(serverProp + ".0.port").(string)
	database := data.Get(databaseProp).(string)
	roleName := data.Get(roleNameProp).(string)
	return fmt.Sprintf("sqlserver://%s:%s/%s/role/%s", host, port, database, roleName)
}

func getDatabaseSchemaID(data *schema.ResourceData) string {
	host := data.Get(serverProp + ".0.host").(string)
	port := data.Get(serverProp + ".0.port").(string)
	database := data.Get(databaseProp).(string)
	schemaName := data.Get(schemaNameProp).(string)
	return fmt.Sprintf("sqlserver://%s:%s/%s/schema/%s", host, port, database, schemaName)
}

func getDatabaseSchemaPermissionID(data *schema.ResourceData) string {
	host := data.Get(serverProp + ".0.host").(string)
	port := data.Get(serverProp + ".0.port").(string)
	database := data.Get(databaseProp).(string)
	schemaName := data.Get(schemaNameProp).(string)
	principalName := data.Get(principalNameProp).(string)
	return fmt.Sprintf("sqlserver://%s:%s/%s/schema_permission/%s/%s", host, port, database, schemaName, principalName)
}

func getDatabaseObjectPermissionID(data *schema.ResourceData) string {
	host := data.Get(serverProp + ".0.host").(string)
	port := data.Get(serverProp + ".0.port").(string)
	database := data.Get(databaseProp).(string)
	schemaName := data.Get(schemaNameProp).(string)
	objectName := data.Get(objectNameProp).(string)
	principalName := data.Get(principalNameProp).(string)
	id := fmt.Sprintf("sqlserver://%s:%s/%s/object_permission/%s/%s/%s", host, port, database, schemaName, objectName, principalName)
	if columnName := data.Get(columnNameProp).(string); columnName != "" {
		id += "/" + columnName
	}
	return id
}

func getDatabaseCredentialID(data *schema.ResourceData) string {
	host := data.Get(serverProp + ".0.host").(string)
	port := data.Get(serverProp + ".0.port").(string)
	database := data.Get(databaseProp).(string)
	credentialname := data.Get(credentialNameProp).(string)
	return fmt.Sprintf("sqlserver://%s:%s/%s/credential/%s", host, port, database, credentialname)
}

func getDatabaseMasterkeyID(data *schema.ResourceData) string {
	host := data.Get(serverProp + ".0.host").(string)
	port := data.Get(serverProp + ".0.port").(string)
	database := data.Get(databaseProp).(string)
	return fmt.Sprintf("sqlserver://%s:%s/%s/masterkey", host, port, database)
}

func getDatabaseOptionsID(data *schema.ResourceData) string {
	host := data.Get(serverProp + ".0.host").(string)
	port := data.Get(serverProp + ".0.port").(string)
	database := data.Get(databaseProp).(string)
	return fmt.Sprintf("sqlserver://%s:%s/%s/options", host, port, database)
}

func getDatabaseFileID(data *schema.ResourceData) string {
	host := data.Get(serverProp + ".0.host").(string)
	port := data.Get(serverProp + ".0.port").(string)
	database := data.Get(databaseProp).(string)
	name := data.Get(nameProp).(string)
	return fmt.Sprintf("sqlserver://%s:%s/%s/file/%s", host, port, database, name)
}

func getExternalDatasourceID(data *schema.ResourceData) string {
	host := data.Get(serverProp + ".0.host").(string)
	port := data.Get(serverProp + ".0.port").(string)
	database := data.Get(databaseProp).(string)
	datasourcename := data.Get(datasourcenameProp).(string)
	return fmt.Sprintf("sqlserver://%s:%s/%s/externaldatasource/%s", host, port, database, datasourcename)
}

func getAzureExternalDatasourceID(data *schema.ResourceData) string {
	host := data.Get(serverProp + ".0.host").(string)
	port := data.Get(serverProp + ".0.port").(string)
	database := data.Get(databaseProp).(string)
	datasourcename := data.Get(datasourcenameProp).(string)
	return fmt.Sprintf("sqlserver://%s:%s/%s/externaldatasource/%s", host, port, database, datasourcename)
}

func getDatabaseSQLScriptID(data *schema.ResourceData, name string) string {
	host := data.Get(serverProp + ".0.host").(string)
	port := data.Get(serverProp + ".0.port").(string)
	database := data.Get(databaseProp).(string)
	return fmt.Sprintf("sqlserver://%s:%s/%s/sqlscript/%s", host, port, database, name)
}

func getServerRoleID(data *schema.ResourceData) string {
	host := data.Get(serverProp + ".0.host").(string)
	port := data.Get(serverProp + ".0.port").(string)
	roleName := data.Get(roleNameProp).(string)
	return fmt.Sprintf("sqlserver://%s:%s/role/%s", host, port, roleName)
}

func getDatabaseID(data *schema.ResourceData) string {
	host := data.Get(serverProp + ".0.host").(string)
	port := data.Get(serverProp + ".0.port").(string)
	name := data.Get(databaseNameProp).(string)
	return fmt.Sprintf("sqlserver://%s:%s/database/%s", host, port, name)
}

func getServerRoleMemberID(data *schema.ResourceData) string {
	host := data.Get(serverProp + ".0.host").(string)
	port := data.Get(serverProp + ".0.port").(string)
	roleName := data.Get(roleNameProp).(string)
	return fmt.Sprintf("sqlserver://%s:%s/role_member/%s", host, port, roleName)
}

func getServerPermissionID(data *schema.ResourceData) string {
	host := data.Get(serverProp + ".0.host").(string)
	port := data.Get(serverProp + ".0.port").(string)
	principalName := data.Get(principalNameProp).(string)
	return fmt.Sprintf("sqlserver://%s:%s/server_permission/%s", host, port, principalName)
}

func getDatabaseRoleMemberID(data *schema.ResourceData) string {
	host := data.Get(serverProp + ".0.host").(string)
	port := data.Get(serverProp + ".0.port").(string)
	database := data.Get(databaseProp).(string)
	roleName := data.Get(roleNameProp).(string)
	return fmt.Sprintf("sqlserver://%s:%s/%s/role_member/%s", host, port, database, roleName)
}

func loggerFromMeta(meta interface{}, resource, function string) zerolog.Logger {
	return meta.(model.Provider).ResourceLogger(resource, function)
}

func toStringSlice(values []interface{}) []string {
	result := make([]string, len(values))
	for i, v := range values {
		result[i] = v.(string)
	}
	return result
}

func equal(a, b interface{}) bool {
	switch a.(type) {
	case []string:
		aa := a.([]string)
		bb := b.([]string)
		if len(aa) != len(bb) {
			return false
		}
		for i, v := range aa {
			if v != bb[i] {
				return false
			}
		}
		return true
	default:
		return a == b
	}
}

// stringSetDiff returns strings to add (in newSet only) and to remove (in oldSet only) for two *schema.Set string lists.
func stringSetDiff(oldSet, newSet *schema.Set) (toAdd, toRemove []string) {
	oldList := toStringSlice(oldSet.List())
	newList := toStringSlice(newSet.List())
	oldMap := make(map[string]struct{}, len(oldList))
	for _, s := range oldList {
		oldMap[s] = struct{}{}
	}
	newMap := make(map[string]struct{}, len(newList))
	for _, s := range newList {
		newMap[s] = struct{}{}
	}
	for _, s := range newList {
		if _, inOld := oldMap[s]; !inOld {
			toAdd = append(toAdd, s)
		}
	}
	for _, s := range oldList {
		if _, inNew := newMap[s]; !inNew {
			toRemove = append(toRemove, s)
		}
	}
	return toAdd, toRemove
}
