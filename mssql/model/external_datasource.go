package model

type ExternalDatasource struct {
	DataSourceName    string
	DataSourceId      int
	Location          string
	TypeStr           string
	CredentialName    string
	CredentialId      int
	RDatabaseName     string
	ShardMapName      string
	ConnectionOptions string
	Pushdown          string
}
