package main

import (
	"fmt"
	"strings"
)

func sony(name string) bool {
	s := strings.ToLower(name)
	return strings.Contains(s, "rc-s300") || strings.Contains(s, "pasori") || (strings.Contains(s, "sony") && (strings.Contains(s, "felica") || strings.Contains(s, "contactless")))
}

func parseID(b []byte) ([]byte, error) {
	if len(b) < 2 {
		return nil, fmt.Errorf("応答が短すぎます")
	}
	n := len(b) - 2
	if b[n] != 0x90 || b[n+1] != 0 {
		return nil, fmt.Errorf("カード応答 %02X%02X", b[n], b[n+1])
	}
	if n != 4 && n != 7 && n != 8 && n != 10 {
		return nil, fmt.Errorf("未対応の長さ %d", n)
	}
	return b[:n], nil
}
