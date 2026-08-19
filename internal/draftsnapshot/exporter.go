package scenario001

// Exporter holds the frozen snapshots captured at submit time.
// Queueing snapshots (not draft references) keeps the export stable against
// later caller mutations to Party and other fields.
type Exporter struct{ snaps []Snapshot }

func NewExporter() *Exporter { return &Exporter{} }
func (e *Exporter) Queue(snaps []Snapshot) {
	e.snaps = make([]Snapshot, len(snaps))
	copy(e.snaps, snaps)
}
func (e *Exporter) Flush() []Snapshot {
	out := make([]Snapshot, len(e.snaps))
	copy(out, e.snaps)
	return out
}
