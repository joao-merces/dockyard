package components

func RenderLogs(id, body string, width, height int) string {
	return RenderDetails("logs: "+id, body, width, height)
}
