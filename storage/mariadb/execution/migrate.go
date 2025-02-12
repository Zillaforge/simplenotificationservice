package execution

// Migrate ...
func (e Execution) Migrate(version string) (err error) {
	switch version {
	case latest:
		return e.mg.Migrate()
	default:
		return e.mg.MigrateTo(version)
	}
}
