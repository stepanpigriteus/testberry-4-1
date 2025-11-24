package or

func Or(channels ...<-chan interface{}) <-chan interface{} {
	switch len(channels) {
	case 0:
		return nil
	case 1:
		return channels[0]
	}

	out := make(chan interface{})
	done := make(chan struct{})

	for _, ch := range channels {
		go func(c <-chan interface{}) {
			select {
			case <-c:
				select {
				case <-done:

				default:
					close(done)
					close(out)
				}
			case <-done:
			}
		}(ch)
	}

	return out
}
