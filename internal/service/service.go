package service

import (
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func AutoConvert(str string) string {
	if strings.ContainsAny(str, ".-") {
		return morse.ToText(str)
	} else {
		return morse.ToMorse(str)
	}
}
