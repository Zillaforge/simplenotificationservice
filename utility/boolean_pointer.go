package utility

func NewTrue() *bool {
	temp := true
	return &temp
}

func NewFalse() *bool {
	temp := false
	return &temp
}
