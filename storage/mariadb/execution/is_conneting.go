package execution

// IsConnecting checks that the connection stays connected
func (e Execution) IsConnecting() (err error) {
	return e.db.Ping()
}
