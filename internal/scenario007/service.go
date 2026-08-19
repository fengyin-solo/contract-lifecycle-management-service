package scenario007

func Sync(items []string) (int, error) { return Collect(Produce(items)) }
