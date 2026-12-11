package postgres

// SetXIDEpochMargin changes the margin of the offset for a test and returns a function that restores it.
func SetXIDEpochMargin(m int64) func() {
	old := xidEpochMargin
	xidEpochMargin = m

	return func() { xidEpochMargin = old }
}
