package scenario001

type Exporter struct{ queue []*Draft }

func NewExporter() *Exporter             { return &Exporter{} }
func (e *Exporter) Queue(items []*Draft) { e.queue = cloneDrafts(items) }
func (e *Exporter) Flush() []Snapshot {
	out := make([]Snapshot, 0, len(e.queue))
	for _, d := range e.queue {
		out = append(out, snapshot(d))
	}
	return out
}
