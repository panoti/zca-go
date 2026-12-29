package api

type testQuickMessage struct {
	Keyword, Title string
	Media          *testFile
}

func (m testQuickMessage) options() QuickMessageOptions {
	options := QuickMessageOptions{Keyword: m.Keyword, Title: m.Title}
	if m.Media != nil {
		source := m.Media.source()
		options.Media = &source
	}
	return options
}
