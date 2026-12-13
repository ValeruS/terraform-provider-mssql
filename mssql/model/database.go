package model

// Database represents a SQL Server database
type Database struct {
	DatabaseID         int
	DatabaseName       string
	Collation          string
	CompatibilityLevel int
	PrimaryFiles       []DatabaseFile
	LogFiles           []DatabaseFile
}

// DatabaseFile represents a data or log file of a database. A nil size is not set: the server default is used.
// MaxSizeMB is -1 for UNLIMITED; FileGrowthMB is -1 when the file grows by a percentage.
type DatabaseFile struct {
	Name         string `json:"name"`
	Filename     string `json:"filename"`
	IsLog        bool   `json:"-"`
	SizeMB       *int   `json:"size_mb,omitempty"`
	MaxSizeMB    *int   `json:"max_size_mb,omitempty"`
	FileGrowthMB *int   `json:"file_growth_mb,omitempty"`
}
