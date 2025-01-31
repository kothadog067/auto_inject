package processor

type matched struct {
	Processor
}

func (matched) Match(exeFile string) bool {
	return true
}

func AlreadyMatched(p Processor) Processor {
	return matched{Processor: p}
}
