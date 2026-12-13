package mssql

import (
	"context"
	"strconv"
	"strings"

	"github.com/ValeruS/terraform-provider-mssql/mssql/model"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	"github.com/pkg/errors"
)

func resourceDatabaseFile() *schema.Resource {
	return &schema.Resource{
		CreateContext: resourceDatabaseFileCreate,
		ReadContext:   resourceDatabaseFileRead,
		UpdateContext: resourceDatabaseFileUpdate,
		DeleteContext: resourceDatabaseFileDelete,
		Importer: &schema.ResourceImporter{
			StateContext: resourceDatabaseFileImport,
		},
		Schema: map[string]*schema.Schema{
			serverProp: {
				Type:     schema.TypeList,
				MaxItems: 1,
				Required: true,
				Elem: &schema.Resource{
					Schema: getServerSchema(serverProp),
				},
			},
			databaseProp: {
				Type:         schema.TypeString,
				Required:     true,
				ForceNew:     true,
				ValidateFunc: validation.StringIsNotWhiteSpace,
			},
			nameProp: {
				Type:         schema.TypeString,
				Required:     true,
				ValidateFunc: validation.StringIsNotWhiteSpace,
			},
			filenameProp: {
				Type:         schema.TypeString,
				Required:     true,
				ForceNew:     true,
				ValidateFunc: validation.StringIsNotWhiteSpace,
			},
			typeStrProp: {
				Type:         schema.TypeString,
				Optional:     true,
				ForceNew:     true,
				Default:      "DATA",
				ValidateFunc: validation.StringInSlice([]string{"DATA", "LOG"}, false),
			},
			sizeMBProp: {
				Type:         schema.TypeInt,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validation.IntAtLeast(1),
				// The file grows by itself and cannot be shrunk with ALTER DATABASE: only a size larger
				// than the current one is applied
				DiffSuppressFunc: func(k, oldValue, newValue string, d *schema.ResourceData) bool {
					oldSize, err := strconv.Atoi(oldValue)
					if err != nil {
						return false
					}
					newSize, err := strconv.Atoi(newValue)
					return err == nil && newSize <= oldSize
				},
			},
			maxSizeMBProp: {
				Type:         schema.TypeInt,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validation.Any(validation.IntInSlice([]int{-1}), validation.IntAtLeast(1)),
			},
			fileGrowthMBProp: {
				Type:         schema.TypeInt,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validation.IntAtLeast(0),
			},
			emptyFileOnDestroyProp: {
				Type:     schema.TypeBool,
				Optional: true,
				Default:  true,
			},
		},
		Timeouts: &schema.ResourceTimeout{
			Create: defaultTimeout,
			Read:   defaultTimeout,
			Update: defaultTimeout,
			Delete: defaultTimeout,
		},
	}
}

type DatabaseFileConnector interface {
	AddDatabaseFile(ctx context.Context, databaseName string, file model.DatabaseFile, isLog bool) error
	GetDatabaseFile(ctx context.Context, databaseName string, fileName string) (*model.DatabaseFile, error)
	RenameLogicalDatabaseFile(ctx context.Context, databaseName string, fileName string, newFileName string) error
	ModifyDatabaseFile(ctx context.Context, databaseName string, file model.DatabaseFile) error
	RemoveDatabaseFile(ctx context.Context, databaseName string, fileName string, emptyFile bool) error
	DatabaseExists(ctx context.Context, databaseName string) (bool, error)
}

func resourceDatabaseFileCreate(ctx context.Context, data *schema.ResourceData, meta interface{}) diag.Diagnostics {
	logger := loggerFromMeta(meta, "databasefile", "create")
	logger.Debug().Msgf("Create %s", getDatabaseFileID(data))

	database := data.Get(databaseProp).(string)
	file := model.DatabaseFile{
		Name:     data.Get(nameProp).(string),
		Filename: data.Get(filenameProp).(string),
	}
	// A size that is not in the configuration uses the server default. The configuration is read directly, because a
	// file growth of 0 cannot be told apart from a file growth that is not set
	config := data.GetRawConfig()
	for attr, target := range map[string]**int{sizeMBProp: &file.SizeMB, maxSizeMBProp: &file.MaxSizeMB, fileGrowthMBProp: &file.FileGrowthMB} {
		if value := config.GetAttr(attr); !value.IsNull() {
			size := data.Get(attr).(int)
			*target = &size
		}
	}

	connector, err := getDatabaseFileConnector(meta, data)
	if err != nil {
		return diag.FromErr(err)
	}

	if err = connector.AddDatabaseFile(ctx, database, file, data.Get(typeStrProp).(string) == "LOG"); err != nil {
		return diag.FromErr(errors.Wrapf(err, "unable to add file [%s] to database [%s]", file.Name, database))
	}

	data.SetId(getDatabaseFileID(data))

	logger.Info().Msgf("added file [%s] to database [%s]", file.Name, database)

	return resourceDatabaseFileRead(ctx, data, meta)
}

func resourceDatabaseFileRead(ctx context.Context, data *schema.ResourceData, meta interface{}) diag.Diagnostics {
	logger := loggerFromMeta(meta, "databasefile", "read")
	logger.Debug().Msgf("Read %s", data.Id())

	database := data.Get(databaseProp).(string)
	name := data.Get(nameProp).(string)

	connector, err := getDatabaseFileConnector(meta, data)
	if err != nil {
		return diag.FromErr(err)
	}

	// Check if database exists
	exists, err := connector.DatabaseExists(ctx, database)
	if err != nil {
		return diag.FromErr(errors.Wrapf(err, "unable to check if database [%s] exists", database))
	}
	if !exists {
		logger.Info().Msgf("Database [%s] does not exist", database)
		data.SetId("")
		return nil
	}

	file, err := connector.GetDatabaseFile(ctx, database, name)
	if err != nil {
		return diag.FromErr(errors.Wrapf(err, "unable to read file [%s] of database [%s]", name, database))
	}
	if file == nil {
		logger.Info().Msgf("file [%s] of database [%s] does not exist", name, database)
		data.SetId("")
		return nil
	}

	if err = data.Set(filenameProp, file.Filename); err != nil {
		return diag.FromErr(err)
	}
	fileType := "DATA"
	if file.IsLog {
		fileType = "LOG"
	}
	if err = data.Set(typeStrProp, fileType); err != nil {
		return diag.FromErr(err)
	}
	if err = data.Set(maxSizeMBProp, *file.MaxSizeMB); err != nil {
		return diag.FromErr(err)
	}
	if err = data.Set(fileGrowthMBProp, *file.FileGrowthMB); err != nil {
		return diag.FromErr(err)
	}
	if err = data.Set(sizeMBProp, *file.SizeMB); err != nil {
		return diag.FromErr(err)
	}

	logger.Info().Msgf("read file [%s] of database [%s]", name, database)

	return nil
}

func resourceDatabaseFileUpdate(ctx context.Context, data *schema.ResourceData, meta interface{}) diag.Diagnostics {
	logger := loggerFromMeta(meta, "databasefile", "update")
	logger.Debug().Msgf("Update %s", data.Id())

	database := data.Get(databaseProp).(string)

	connector, err := getDatabaseFileConnector(meta, data)
	if err != nil {
		return diag.FromErr(err)
	}

	if data.HasChange(nameProp) {
		oldName, newName := data.GetChange(nameProp)
		if err = connector.RenameLogicalDatabaseFile(ctx, database, oldName.(string), newName.(string)); err != nil {
			if setErr := data.Set(nameProp, oldName); setErr != nil {
				logger.Error().Err(setErr).Msg("Failed to revert name state after update error")
			}
			return diag.FromErr(errors.Wrapf(err, "unable to rename file [%s] of database [%s]", oldName, database))
		}
		data.SetId(getDatabaseFileID(data))
	}

	// The size, the maximum size and the growth are changed in place. The size only shows a difference when it is
	// larger than the current size
	file := model.DatabaseFile{Name: data.Get(nameProp).(string)}
	for attr, target := range map[string]**int{sizeMBProp: &file.SizeMB, maxSizeMBProp: &file.MaxSizeMB, fileGrowthMBProp: &file.FileGrowthMB} {
		if data.HasChange(attr) {
			value := data.Get(attr).(int)
			*target = &value
		}
	}
	if file.SizeMB != nil || file.MaxSizeMB != nil || file.FileGrowthMB != nil {
		if err = connector.ModifyDatabaseFile(ctx, database, file); err != nil {
			return append(resourceDatabaseFileRead(ctx, data, meta), diag.FromErr(errors.Wrapf(err, "unable to modify file [%s] of database [%s]", file.Name, database))...)
		}
	}

	logger.Info().Msgf("updated file [%s] of database [%s]", file.Name, database)

	return resourceDatabaseFileRead(ctx, data, meta)
}

func resourceDatabaseFileDelete(ctx context.Context, data *schema.ResourceData, meta interface{}) diag.Diagnostics {
	logger := loggerFromMeta(meta, "databasefile", "delete")
	logger.Debug().Msgf("Delete %s", data.Id())

	database := data.Get(databaseProp).(string)
	name := data.Get(nameProp).(string)

	connector, err := getDatabaseFileConnector(meta, data)
	if err != nil {
		return diag.FromErr(err)
	}

	if err = connector.RemoveDatabaseFile(ctx, database, name, data.Get(emptyFileOnDestroyProp).(bool)); err != nil {
		return diag.FromErr(errors.Wrapf(err, "unable to remove file [%s] of database [%s]", name, database))
	}

	data.SetId("")

	logger.Info().Msgf("removed file [%s] of database [%s]", name, database)

	return nil
}

func resourceDatabaseFileImport(ctx context.Context, data *schema.ResourceData, meta interface{}) ([]*schema.ResourceData, error) {
	logger := loggerFromMeta(meta, "databasefile", "import")
	// The query string of the import ID can hold credentials
	logger.Debug().Msgf("Import %s", strings.SplitN(data.Id(), "?", 2)[0])

	server, u, err := serverFromId(data.Id())
	if err != nil {
		return nil, err
	}
	if err = data.Set(serverProp, server); err != nil {
		return nil, err
	}

	parts := strings.Split(u.Path, "/")
	if len(parts) != 4 || parts[1] == "" || parts[2] != "file" || parts[3] == "" {
		return nil, errors.Errorf("invalid ID format. Expected 'mssql://server:port/databasename/file/filename', got: %s", strings.SplitN(data.Id(), "?", 2)[0])
	}
	if err = data.Set(databaseProp, parts[1]); err != nil {
		return nil, err
	}
	if err = data.Set(nameProp, parts[3]); err != nil {
		return nil, err
	}
	if err = data.Set(emptyFileOnDestroyProp, true); err != nil {
		return nil, err
	}

	data.SetId(getDatabaseFileID(data))

	database := data.Get(databaseProp).(string)
	name := data.Get(nameProp).(string)

	connector, err := getDatabaseFileConnector(meta, data)
	if err != nil {
		return nil, err
	}

	file, err := connector.GetDatabaseFile(ctx, database, name)
	if err != nil {
		return nil, errors.Wrapf(err, "unable to read file [%s] of database [%s]", name, database)
	}
	if file == nil {
		return nil, errors.Errorf("file [%s] of database [%s] does not exist", name, database)
	}

	return []*schema.ResourceData{data}, nil
}

func getDatabaseFileConnector(meta interface{}, data *schema.ResourceData) (DatabaseFileConnector, error) {
	provider := meta.(model.Provider)
	connector, err := provider.GetConnector(serverProp, data)
	if err != nil {
		return nil, err
	}
	return connector.(DatabaseFileConnector), nil
}
