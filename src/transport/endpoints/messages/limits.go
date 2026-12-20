package messages

import "unicode/utf8"

const MaxMessageLength = 4096

func isMessageTooLong(text string) bool {
	return utf8.RuneCountInString(text) > MaxMessageLength
}
