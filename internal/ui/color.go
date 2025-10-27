package ui

const (
	reset = "\x1b[0m"
	red   = "\x1b[31m"
	green = "\x1b[32m"
)

func StatusDot(up bool) string {
	if up {
		return green + "●" + reset
	}
	return red + "●" + reset
}
