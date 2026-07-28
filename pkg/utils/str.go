package utils

import (
	"encoding/base64"
	"strings"
	"unicode/utf16"

	"github.com/OpenListTeam/OpenList/v4/internal/conf"
)

func MappingName(name string) string {
	for k, v := range conf.FilenameCharMap {
		name = strings.ReplaceAll(name, k, v)
	}
	return name
}

func EscapeFilename(name, chars string, encode bool) string {
	var protectedPairs, characterPairs []string
	const hex = "0123456789ABCDEF"
	for char := range strings.SplitSeq(chars, "\n") {
		char = strings.TrimSuffix(char, "\r")
		if char == "" {
			continue
		}
		units := utf16.Encode([]rune(char))
		escaped := make([]byte, 0, len(units)*7)
		for _, unit := range units {
			escaped = append(escaped, '_', 'x',
				hex[unit>>12], hex[unit>>8&0x0f], hex[unit>>4&0x0f], hex[unit&0x0f], '_')
		}
		token := string(escaped)
		protected := "_x005F_" + token[1:]
		if encode {
			protectedPairs = append(protectedPairs, token, protected)
			characterPairs = append(characterPairs, char, token)
		} else {
			protectedPairs = append(protectedPairs, protected, token)
			characterPairs = append(characterPairs, token, char)
		}
	}
	pairs := append(protectedPairs, characterPairs...)
	if len(pairs) == 0 {
		return name
	}
	return strings.NewReplacer(pairs...).Replace(name)
}

var DEC = map[string]string{
	"-": "+",
	"_": "/",
	".": "=",
}

func SafeAtob(data string) (string, error) {
	for k, v := range DEC {
		data = strings.ReplaceAll(data, k, v)
	}
	bytes, err := base64.StdEncoding.DecodeString(data)
	if err != nil {
		return "", err
	}
	return string(bytes), err
}

// GetNoneEmpty returns the first non-empty string, return empty if all empty
func GetNoneEmpty(strArr ...string) string {
	for _, s := range strArr {
		if len(s) > 0 {
			return s
		}
	}
	return ""
}
