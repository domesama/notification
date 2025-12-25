package utils

func Truncate(msg string, maxLength int) string {
	if len(msg) > maxLength {
		msg = msg[:maxLength-3] + "..."
	}
	return msg
}
