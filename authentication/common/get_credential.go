package common

// GetCredentialInput defines input structure for GetCredentail
type GetCredentialInput struct {
	AccessKey string
}

// GetCredentialOutput defines output structure for GetCredentail
type GetCredentialOutput struct {
	ProjectID string
	UserID    string
	Secret    string
}
