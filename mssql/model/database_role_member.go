package model

type DatabaseRoleMember struct {
	Database string
	RoleName string
	Members  []string
}
