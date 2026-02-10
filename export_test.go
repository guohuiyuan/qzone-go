package qzone

// export_test.go 导出内部函数供外部测试包使用

// ExportParseGeneralComments 导出 parseGeneralComments 供测试使用
func ExportParseGeneralComments(raw map[string]any) []Comment {
	return parseGeneralComments(raw)
}
