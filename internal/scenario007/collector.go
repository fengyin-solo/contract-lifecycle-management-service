package scenario007

import (
	"errors"
	"time"
)

func Collect(ch <-chan string) (int, error) {
	n := 0
	timeout := time.After(20 * time.Millisecond)
	for {
		select {
		case _, ok := <-ch:
			if !ok {
				return n, nil
			}
			n++
		case <-timeout:
			return n, errors.New("waited for close")
		}
	}
}
