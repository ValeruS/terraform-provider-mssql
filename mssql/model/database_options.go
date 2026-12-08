package model

// DatabaseOptions represents the ALTER DATABASE SET options of a SQL Server database
type DatabaseOptions struct {
	RecoveryModel             string
	CompatibilityLevel        int
	AllowSnapshotIsolation    bool
	AutoClose                 bool
	AutoShrink                bool
	AutoCreateStatistics      bool
	AutoUpdateStatistics      bool
	AutoUpdateStatisticsAsync bool
	PageVerify                string
	TargetRecoveryTime        int
	DelayedDurability         string
	Parameterization          string
	Trustworthy               bool
}
