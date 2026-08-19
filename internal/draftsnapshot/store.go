package scenario001

// Store holds the frozen snapshots captured at submit time.
// Counting approvals off the snapshots (not the live drafts) keeps the
// submitted approval count stable against later status changes.
type Store struct{ snaps []Snapshot }

func NewStore() *Store { return &Store{} }
func (s *Store) Replace(snaps []Snapshot) {
	s.snaps = make([]Snapshot, len(snaps))
	copy(s.snaps, snaps)
}
func (s *Store) Approved() int {
	n := 0
	for _, snap := range s.snaps {
		if snap.Status == "approved" {
			n++
		}
	}
	return n
}
