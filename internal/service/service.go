package service

import (
	"errors"
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func ConvertAuto(input string) (string, error){
	var out string
	if input == ""{
		return "", errors.New("Пустая строка")
	}
	isMorse := strings.ContainsAny(input, ".-")
	if isMorse{
		out = morse.ToText(input)
	}else{
		out = morse.ToMorse(input)
	}
	return out, nil
}