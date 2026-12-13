package data

// AppendRow deduplicates and appends one asset row (unified FOFA/Quake collect).
func AppendRow(list []Row, row Row, count *int) []Row {
	return dedupTable(list, row, count)
}