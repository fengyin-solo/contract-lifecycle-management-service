package scenario007

func Produce(items []string) <-chan string {
	ch := make(chan string)
	go func() {
		if len(items) == 0 {
			return
		}
		defer close(ch)
		for _, it := range items {
			ch <- it
		}
	}()
	return ch
}
