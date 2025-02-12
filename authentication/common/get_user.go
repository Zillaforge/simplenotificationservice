package common

type GetUserInput struct {
	ID string
}

type GetUserOutput struct {
	ID          string
	DisplayName string
	Email       string
}
