package scenario001

type Draft struct {
	Code   string
	Party  string
	Amount int
	Status string
}
type Snapshot struct {
	Code   string
	Party  string
	Status string
}
type Result struct {
	Detail   Snapshot
	Exported []Snapshot
	Approved int
}

func snapshot(d *Draft) Snapshot { return Snapshot{Code: d.Code, Party: d.Party, Status: d.Status} }
func cloneDraft(d *Draft) *Draft {
	if d == nil {
		return nil
	}
	v := *d
	return &v
}
func cloneDrafts(items []*Draft) []*Draft {
	out := make([]*Draft, 0, len(items))
	for _, d := range items {
		out = append(out, cloneDraft(d))
	}
	return out
}
