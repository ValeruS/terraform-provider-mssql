package sql

import (
	"context"
	"database/sql"

	"github.com/ValeruS/terraform-provider-mssql/mssql/model"
)

func (c *Connector) GetDatabaseMasterkey(ctx context.Context, database string) (*model.DatabaseMasterkey, error) {
	var masterkey model.DatabaseMasterkey
	err := c.
		setDatabase(&database).
		QueryRowContext(ctx,
			"SELECT name, principal_id, symmetric_key_id, key_length, key_algorithm, algorithm_desc, CONVERT(VARCHAR(85), [key_guid], 1) FROM [sys].[symmetric_keys] WHERE name = '##MS_DatabaseMasterKey##'",
			func(r *sql.Row) error {
				return r.Scan(&masterkey.KeyName, &masterkey.PrincipalID, &masterkey.SymmetricKeyID, &masterkey.KeyLength, &masterkey.KeyAlgorithm, &masterkey.AlgorithmDesc, &masterkey.KeyGuid)
			},
		)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &masterkey, nil
}

func (c *Connector) CreateDatabaseMasterkey(ctx context.Context, database, password string) error {
	cmd := `DECLARE @stmt nvarchar(max)
			SET @stmt = 'CREATE MASTER KEY ENCRYPTION BY PASSWORD = ' + QuoteName(@password, '''')
			EXEC (@stmt)`
	return c.
		setDatabase(&database).
		ExecContext(ctx, cmd,
			sql.Named("password", password),
		)
}

// CheckDatabaseMasterkeyPassword reports whether the password decrypts the master key of the database,
// by opening and closing the key with it.
func (c *Connector) CheckDatabaseMasterkeyPassword(ctx context.Context, database, password string) (bool, error) {
	// 15313: the key is not encrypted using the specified decryptor, i.e. a wrong password
	cmd := `DECLARE @stmt nvarchar(max)
			SET @stmt = 'OPEN MASTER KEY DECRYPTION BY PASSWORD = ' + QuoteName(@password, '''') + '; CLOSE MASTER KEY'
			BEGIN TRY
				EXEC (@stmt)
				SELECT 1
			END TRY
			BEGIN CATCH
				IF ERROR_NUMBER() <> 15313 THROW;
				SELECT 0
			END CATCH`
	var valid int
	err := c.
		setDatabase(&database).
		QueryRowContext(ctx, cmd,
			func(r *sql.Row) error {
				return r.Scan(&valid)
			},
			sql.Named("password", password),
		)
	return valid == 1, err
}

func (c *Connector) UpdateDatabaseMasterkey(ctx context.Context, database, password string) error {
	cmd := `DECLARE @stmt nvarchar(max)
			SET @stmt = 'ALTER MASTER KEY REGENERATE WITH ENCRYPTION BY PASSWORD = ' + QuoteName(@password, '''')
			EXEC (@stmt)`
	return c.
		setDatabase(&database).
		ExecContext(ctx, cmd,
			sql.Named("password", password),
		)
}

func (c *Connector) DeleteDatabaseMasterkey(ctx context.Context, database string) error {
	cmd := `DECLARE @stmt nvarchar(max)
			SET @stmt = 'IF EXISTS (SELECT 1 FROM [sys].[symmetric_keys] WHERE name = ' + QuoteName('##MS_DatabaseMasterKey##', '''') + ') ' +
						'DROP MASTER KEY'
			EXEC (@stmt)`
	return c.
		setDatabase(&database).
		ExecContext(ctx, cmd)
}
