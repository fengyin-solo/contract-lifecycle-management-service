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
