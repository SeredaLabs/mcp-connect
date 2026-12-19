package core

import (
	"errors"
	"golang.org/x/sys/windows"
)

// Winsock errors differ from the portable syscall errno constants.
func socketIssue(err error) string {
	switch {
	case errors.Is(err, windows.WSAECONNREFUSED):
		return "refused"
	case errors.Is(err, windows.WSAENETDOWN), errors.Is(err, windows.WSAENETUNREACH), errors.Is(err, windows.WSAEHOSTUNREACH):
		return "unreachable"
	case errors.Is(err, windows.WSAETIMEDOUT):
		return "timeout"
	}
	return ""
}
