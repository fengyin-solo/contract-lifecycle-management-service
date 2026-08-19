package scenario008

import "errors"

func Build(id string) (s *Summary, err error) {
	tmp := &Summary{ID: id, Title: "half"}
	_ = tmp
	defer func() {
		if recover() != nil {
			s = nil
			err = errors.New("build failed")
		}
	}()
	panic("missing lines")
}
