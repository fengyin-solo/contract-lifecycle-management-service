package scenario008

import "errors"

func Build(id string) (s *Summary, err error) {
	s = &Summary{ID: id, Title: "half"}
	defer func() {
		if recover() != nil {
			err = errors.New("build failed")
		}
	}()
	panic("missing lines")
}
