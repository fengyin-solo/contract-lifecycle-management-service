package scenario003

func PublicStatus(err error) string {
	switch {
	case err == nil:
		return "ok"
	case IsTemporary(err):
		return "retrying"
	default:
		return "rejected"
	}
}
