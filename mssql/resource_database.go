package mssql

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/ValeruS/terraform-provider-mssql/mssql/model"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	"github.com/pkg/errors"
)

func resourceDatabase() *schema.Resource {
	return &schema.Resource{
		CreateContext: resourceDatabaseCreate,
		ReadContext:   resourceDatabaseRead,
		UpdateContext: resourceDatabaseUpdate,
		DeleteContext: resourceDatabaseDelete,
		Importer: &schema.ResourceImporter{
			StateContext: resourceDatabaseImport,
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
			databaseNameProp: {
				Type:         schema.TypeString,
				Required:     true,
				ValidateFunc: validation.StringIsNotWhiteSpace,
			},
			collationProp: {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				ValidateFunc: validation.StringMatch(
					regexp.MustCompile(`^[a-zA-Z0-9_]+$`),
					"collation must only contain letters, numbers, and underscores",
				),
			},
			databaseIdProp: {
				Type:     schema.TypeInt,
				Computed: true,
			},
			compatibilityLevelProp: {
				Type:     schema.TypeInt,
				Computed: true,
			},
			primaryFileProp: {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						nameProp: {
							Type:         schema.TypeString,
							Required:     true,
							ValidateFunc: validation.StringIsNotWhiteSpace,
						},
						filenameProp: {
							Type:         schema.TypeString,
							Required:     true,
							ValidateFunc: validation.StringIsNotWhiteSpace,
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
					},
				},
			},
			logFileProp: {
				Type:         schema.TypeList,
				Optional:     true,
				Computed:     true,
				RequiredWith: []string{primaryFileProp},
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						nameProp: {
							Type:         schema.TypeString,
							Required:     true,
							ValidateFunc: validation.StringIsNotWhiteSpace,
						},
						filenameProp: {
							Type:         schema.TypeString,
							Required:     true,
							ValidateFunc: validation.StringIsNotWhiteSpace,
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
					},
				},
			},
		},
		CustomizeDiff: func(ctx context.Context, data *schema.ResourceDiff, m interface{}) error {
			// The first data file and the first log file of an existing database cannot be removed, and a physical
			// file cannot be changed without taking the database offline and moving the file
			if data.Id() == "" {
				return nil
			}
			for _, prop := range []string{primaryFileProp, logFileProp} {
				key := prop + ".0." + filenameProp
				if !data.NewValueKnown(key) {
					continue
				}
				oldFilename, newFilename := data.GetChange(key)
				if oldFilename.(string) != "" && oldFilename.(string) != newFilename.(string) {
					return fmt.Errorf("the first file in %q cannot be changed or removed on an existing database (from %q to %q)", prop, oldFilename, newFilename)
				}
			}
			return nil
		},
		Timeouts: &schema.ResourceTimeout{
			Create: defaultTimeout,
			Read:   defaultTimeout,
			Update: defaultTimeout,
			Delete: defaultTimeout,
		},
	}
}

type DatabaseConnector interface {
	CreateDatabase(ctx context.Context, databaseName string, collation string, primaryFiles []model.DatabaseFile, logFiles []model.DatabaseFile) error
	GetDatabase(ctx context.Context, databaseName string) (*model.Database, error)
	UpdateDatabase(ctx context.Context, databaseName string, newDatabaseName string, collation string) error
	RenameLogicalDatabaseFile(ctx context.Context, databaseName string, fileName string, newFileName string) error
	AddDatabaseFile(ctx context.Context, databaseName string, file model.DatabaseFile, isLog bool) error
	ModifyDatabaseFile(ctx context.Context, databaseName string, file model.DatabaseFile) error
	RemoveDatabaseFile(ctx context.Context, databaseName string, fileName string) error
	DeleteDatabase(ctx context.Context, databaseName string) error
	DatabaseExists(ctx context.Context, databaseName string) (bool, error)
}

func resourceDatabaseCreate(ctx context.Context, data *schema.ResourceData, meta interface{}) diag.Diagnostics {
	logger := loggerFromMeta(meta, "database", "create")
	logger.Debug().Msgf("Create %s", getDatabaseID(data))

	databaseName := data.Get(databaseNameProp).(string)
	collationName := data.Get(collationProp).(string)
	// Sizes are taken from the configuration: a size that is not set uses the server default
	files := map[string][]model.DatabaseFile{primaryFileProp: make([]model.DatabaseFile, 0), logFileProp: make([]model.DatabaseFile, 0)}
	for prop := range files {
		rawFiles := data.GetRawConfig().GetAttr(prop)
		if rawFiles.IsNull() {
			continue
		}
		for _, rawFile := range rawFiles.AsValueSlice() {
			file := model.DatabaseFile{Name: rawFile.GetAttr(nameProp).AsString(), Filename: rawFile.GetAttr(filenameProp).AsString()}
			for attr, target := range map[string]**int{sizeMBProp: &file.SizeMB, maxSizeMBProp: &file.MaxSizeMB, fileGrowthMBProp: &file.FileGrowthMB} {
				if value := rawFile.GetAttr(attr); !value.IsNull() {
					number, _ := value.AsBigFloat().Int64()
					size := int(number)
					*target = &size
				}
			}
			files[prop] = append(files[prop], file)
		}
	}

	connector, err := getDatabaseConnector(meta, data)
	if err != nil {
		return diag.FromErr(err)
	}

	if err = connector.CreateDatabase(ctx, databaseName, collationName, files[primaryFileProp], files[logFileProp]); err != nil {
		return diag.FromErr(errors.Wrapf(err, "unable to create database [%s]", databaseName))
	}

	data.SetId(getDatabaseID(data))

	logger.Info().Msgf("created database [%s]", databaseName)

	return resourceDatabaseRead(ctx, data, meta)
}

func resourceDatabaseRead(ctx context.Context, data *schema.ResourceData, meta interface{}) diag.Diagnostics {
	logger := loggerFromMeta(meta, "database", "read")
	logger.Debug().Msgf("Read %s", data.Id())

	databaseName := data.Get(databaseNameProp).(string)

	connector, err := getDatabaseConnector(meta, data)
	if err != nil {
		return diag.FromErr(err)
	}

	// Check if database exists
	exists, err := connector.DatabaseExists(ctx, databaseName)
	if err != nil {
		return diag.FromErr(errors.Wrapf(err, "unable to check if database [%s] exists", databaseName))
	}
	if !exists {
		logger.Info().Msgf("Database [%s] does not exist", databaseName)
		data.SetId("")
		return nil
	}

	db, err := connector.GetDatabase(ctx, databaseName)
	if err != nil {
		return diag.FromErr(errors.Wrapf(err, "unable to get database [%s]", databaseName))
	}

	if db == nil {
		logger.Info().Msgf("database [%s] does not exist", databaseName)
		data.SetId("")
	} else {
		if err = data.Set(databaseIdProp, db.DatabaseID); err != nil {
			return diag.FromErr(err)
		}
		if err = data.Set(databaseNameProp, db.DatabaseName); err != nil {
			return diag.FromErr(err)
		}
		if err = data.Set(collationProp, db.Collation); err != nil {
			return diag.FromErr(err)
		}
		if err = data.Set(compatibilityLevelProp, db.CompatibilityLevel); err != nil {
			return diag.FromErr(err)
		}
		// Keep the order of the files in state: the server orders them by file_id, which is reused after a file is removed
		for prop, serverFiles := range map[string][]model.DatabaseFile{primaryFileProp: db.PrimaryFiles, logFileProp: db.LogFiles} {
			remaining := make(map[string]model.DatabaseFile)
			for _, file := range serverFiles {
				remaining[file.Filename] = file
			}
			files := make([]map[string]interface{}, 0, len(serverFiles))
			for _, item := range data.Get(prop).([]interface{}) {
				filename := item.(map[string]interface{})[filenameProp].(string)
				if file, ok := remaining[filename]; ok {
					files = append(files, map[string]interface{}{nameProp: file.Name, filenameProp: file.Filename, sizeMBProp: *file.SizeMB, maxSizeMBProp: *file.MaxSizeMB, fileGrowthMBProp: *file.FileGrowthMB})
					delete(remaining, filename)
				}
			}
			for _, file := range serverFiles {
				if _, ok := remaining[file.Filename]; ok {
					files = append(files, map[string]interface{}{nameProp: file.Name, filenameProp: file.Filename, sizeMBProp: *file.SizeMB, maxSizeMBProp: *file.MaxSizeMB, fileGrowthMBProp: *file.FileGrowthMB})
				}
			}
			if err = data.Set(prop, files); err != nil {
				return diag.FromErr(err)
			}
		}
	}

	logger.Info().Msgf("read database [%s]", databaseName)

	return nil
}

func resourceDatabaseUpdate(ctx context.Context, data *schema.ResourceData, meta interface{}) diag.Diagnostics {
	logger := loggerFromMeta(meta, "database", "update")
	logger.Debug().Msgf("Update %s", data.Id())

	oldValue, newValue := data.GetChange(databaseNameProp)
	databaseName := oldValue.(string)
	newDatabaseName := newValue.(string)

	// Store old values for all properties that might change
	oldValues := make(map[string]interface{})
	for _, prop := range []string{databaseNameProp, collationProp} {
		if data.HasChange(prop) {
			oldValue, _ := data.GetChange(prop)
			oldValues[prop] = oldValue
		}
	}

	connector, err := getDatabaseConnector(meta, data)
	if err != nil {
		return diag.FromErr(err)
	}

	if data.HasChange(databaseNameProp) {
		oldDatabaseName := oldValues[databaseNameProp].(string)
		if err = connector.UpdateDatabase(ctx, oldDatabaseName, newDatabaseName, ""); err != nil {
			if setErr := data.Set(databaseNameProp, oldDatabaseName); setErr != nil {
				logger.Error().Err(setErr).Msg("Failed to revert databaseName state after update error")
			}
			return diag.FromErr(errors.Wrapf(err, "unable to update database [%s]", databaseName))
		}
		databaseName = newDatabaseName
	}

	if data.HasChange(collationProp) {
		collationName := data.Get(collationProp).(string)
		oldCollationName := oldValues[collationProp].(string)
		if err = connector.UpdateDatabase(ctx, databaseName, "", collationName); err != nil {
			if setErr := data.Set(collationProp, oldCollationName); setErr != nil {
				logger.Error().Err(setErr).Msg("Failed to revert collation state after update error")
			}
			return diag.FromErr(errors.Wrapf(err, "unable to update database [%s] collation", databaseName))
		}
	}

	// Files are matched by their physical file name: a file whose filename is not in state is added, a file whose
	// filename is no longer in the configuration is removed, and a changed name renames the logical file. Sizes are
	// taken from the configuration, because a suppressed size difference keeps the value of the file that was at the
	// same position in state
	for _, prop := range []string{primaryFileProp, logFileProp} {
		if !data.HasChange(prop) {
			continue
		}
		oldValue, newValue := data.GetChange(prop)
		oldFiles := make(map[string]map[string]interface{})
		for _, item := range oldValue.([]interface{}) {
			file := item.(map[string]interface{})
			oldFiles[file[filenameProp].(string)] = file
		}
		newFiles := make(map[string]bool)
		for _, item := range newValue.([]interface{}) {
			newFiles[item.(map[string]interface{})[filenameProp].(string)] = true
		}

		for filename, file := range oldFiles {
			if newFiles[filename] {
				continue
			}
			if err = connector.RemoveDatabaseFile(ctx, databaseName, file[nameProp].(string)); err != nil {
				return append(resourceDatabaseRead(ctx, data, meta), diag.FromErr(errors.Wrapf(err, "unable to remove file [%s] of database [%s]", file[nameProp], databaseName))...)
			}
		}

		for _, rawFile := range data.GetRawConfig().GetAttr(prop).AsValueSlice() {
			file := model.DatabaseFile{Name: rawFile.GetAttr(nameProp).AsString(), Filename: rawFile.GetAttr(filenameProp).AsString()}
			for attr, target := range map[string]**int{sizeMBProp: &file.SizeMB, maxSizeMBProp: &file.MaxSizeMB, fileGrowthMBProp: &file.FileGrowthMB} {
				if value := rawFile.GetAttr(attr); !value.IsNull() {
					number, _ := value.AsBigFloat().Int64()
					size := int(number)
					*target = &size
				}
			}

			oldFile, ok := oldFiles[file.Filename]
			if !ok {
				if err = connector.AddDatabaseFile(ctx, databaseName, file, prop == logFileProp); err != nil {
					return append(resourceDatabaseRead(ctx, data, meta), diag.FromErr(errors.Wrapf(err, "unable to add file [%s] to database [%s]", file.Name, databaseName))...)
				}
				continue
			}

			if oldName := oldFile[nameProp].(string); oldName != file.Name {
				if err = connector.RenameLogicalDatabaseFile(ctx, databaseName, oldName, file.Name); err != nil {
					return append(resourceDatabaseRead(ctx, data, meta), diag.FromErr(errors.Wrapf(err, "unable to rename file [%s] of database [%s]", oldName, databaseName))...)
				}
			}

			// Only a size larger than the current one is applied; the other values only when they differ
			if file.SizeMB != nil && *file.SizeMB <= oldFile[sizeMBProp].(int) {
				file.SizeMB = nil
			}
			if file.MaxSizeMB != nil && *file.MaxSizeMB == oldFile[maxSizeMBProp].(int) {
				file.MaxSizeMB = nil
			}
			if file.FileGrowthMB != nil && *file.FileGrowthMB == oldFile[fileGrowthMBProp].(int) {
				file.FileGrowthMB = nil
			}
			if file.SizeMB == nil && file.MaxSizeMB == nil && file.FileGrowthMB == nil {
				continue
			}
			if err = connector.ModifyDatabaseFile(ctx, databaseName, file); err != nil {
				return append(resourceDatabaseRead(ctx, data, meta), diag.FromErr(errors.Wrapf(err, "unable to modify file [%s] of database [%s]", file.Name, databaseName))...)
			}
		}
	}

	data.SetId(getDatabaseID(data))

	logger.Info().Msgf("updated database [%s]", databaseName)

	return resourceDatabaseRead(ctx, data, meta)
}

func resourceDatabaseDelete(ctx context.Context, data *schema.ResourceData, meta interface{}) diag.Diagnostics {
	logger := loggerFromMeta(meta, "database", "delete")
	logger.Debug().Msgf("Delete %s", data.Id())

	databaseName := data.Get(databaseNameProp).(string)

	connector, err := getDatabaseConnector(meta, data)
	if err != nil {
		return diag.FromErr(err)
	}

	if err = connector.DeleteDatabase(ctx, databaseName); err != nil {
		return diag.FromErr(errors.Wrapf(err, "unable to delete database [%s]", databaseName))
	}

	data.SetId("")

	logger.Info().Msgf("deleted database [%s]", databaseName)

	return nil
}

func resourceDatabaseImport(ctx context.Context, data *schema.ResourceData, meta interface{}) ([]*schema.ResourceData, error) {
	logger := loggerFromMeta(meta, "database", "import")
	// The query string of the import ID can hold credentials
	logger.Debug().Msgf("Import %s", strings.SplitN(data.Id(), "?", 2)[0])

	server, u, err := serverFromId(data.Id())
	if err != nil {
		return nil, err
	}
	if err := data.Set(serverProp, server); err != nil {
		return nil, err
	}

	parts := strings.Split(u.Path, "/")
	if len(parts) != 3 {
		return nil, errors.Errorf("invalid ID format. Expected 'mssql://server:port/database/databasename', got: %s", strings.SplitN(data.Id(), "?", 2)[0])
	}
	if err = data.Set(databaseNameProp, parts[2]); err != nil {
		return nil, err
	}

	data.SetId(getDatabaseID(data))

	databaseName := data.Get(databaseNameProp).(string)

	connector, err := getDatabaseConnector(meta, data)
	if err != nil {
		return nil, err
	}

	db, err := connector.GetDatabase(ctx, databaseName)
	if err != nil {
		return nil, errors.Wrapf(err, "unable to get database [%s]", databaseName)
	}

	if db == nil {
		return nil, errors.Errorf("database [%s] does not exist", databaseName)
	}

	if err = data.Set(databaseIdProp, db.DatabaseID); err != nil {
		return nil, err
	}
	if err = data.Set(collationProp, db.Collation); err != nil {
		return nil, err
	}
	if err = data.Set(compatibilityLevelProp, db.CompatibilityLevel); err != nil {
		return nil, err
	}
	for prop, serverFiles := range map[string][]model.DatabaseFile{primaryFileProp: db.PrimaryFiles, logFileProp: db.LogFiles} {
		files := make([]map[string]interface{}, 0, len(serverFiles))
		for _, file := range serverFiles {
			files = append(files, map[string]interface{}{nameProp: file.Name, filenameProp: file.Filename, sizeMBProp: *file.SizeMB, maxSizeMBProp: *file.MaxSizeMB, fileGrowthMBProp: *file.FileGrowthMB})
		}
		if err = data.Set(prop, files); err != nil {
			return nil, err
		}
	}

	return []*schema.ResourceData{data}, nil
}

func getDatabaseConnector(meta interface{}, data *schema.ResourceData) (DatabaseConnector, error) {
	provider := meta.(model.Provider)
	connector, err := provider.GetConnector(serverProp, data)
	if err != nil {
		return nil, err
	}
	return connector.(DatabaseConnector), nil
}
