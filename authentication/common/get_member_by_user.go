package common

type GetMembershipByUserInput struct {
	UserID    string
	ProjectID string
}

type GetMembershipByUserOutput struct {
	Member UserInfo
}
