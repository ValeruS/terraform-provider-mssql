package model

type ServerPermission struct {
	PrincipalName string
	PrincipalID   int
	Permissions   []string
}
