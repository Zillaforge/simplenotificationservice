package common

type ListMembershipsByProjectInput struct {
	ProjectID     string
	TargetRoleMap map[string]bool
}

type ListMembershipsByProjectOutput struct {
	Members []UserInfo
}

type UserInfo struct {
	UserID      string
	UserName    string
	ProjectID   string
	ProjectName string
	Email       string
}
