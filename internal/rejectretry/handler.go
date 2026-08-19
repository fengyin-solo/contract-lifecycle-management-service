package scenario003

func PublicStatus(err error) string {
	if err != nil && IsTemporary(err) {
		return "retrying"
	}
	if err != nil {
		return "rejected"
	}
	return "ok"
}
