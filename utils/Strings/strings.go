package Strings

import (
	"fmt"
	"strings"
)

func StartsWith(s string, sub string) bool {
	Offset := len(sub)

	return Offset < len(s) && s[:Offset] == sub
}
func StartsWithAny(s string, subs []string) bool {
	for Index := range subs {
		if StartsWith(s, subs[Index]) {
			return true
		}
	}
	return false
}

func EndsWith(s string, sub string) bool {
	Offset := len(s) - len(sub)
	return Offset >= 0 && s[Offset:] == sub
}
func EndsWithAny(s string, subs []string) bool {
	for Index := range subs {
		if EndsWith(s, subs[Index]) {
			return true
		}
	}
	return false
}

func Contains(s string, sub string) bool {
	return strings.Contains(s, sub)
}
func ContainsAny(s string, subs []string) bool {
	for Index := range subs {
		if Contains(s, subs[Index]) {
			return true
		}
	}
	return false
}

func TrimLeft(s string, index int) string {
	if index > len(s) {
		return ""
	}
	return s[index:]
}
func TrimRight(s string, index int) string {
	if index > len(s) {
		return ""
	}
	return s[:index]
}
func TrimPrefix(s string, prefix string) string {
	if strings.HasPrefix(s, prefix) {
		return s[len(prefix):]
	}
	return s
}

func SplitNonEmpty(s string, sep string) []string {
	if s == "" {
		return nil
	}
	return strings.Split(s, sep)
}

func SplitInTwo(s string, sep string) (string, string, bool) {
	Data := strings.SplitN(s, sep, 2)
	if len(Data) < 2 {
		return "", "", false
	}
	return Data[0], Data[1], true
}
func SplitOnFirst(s, sep string) (string, string) {
	Parts := strings.SplitN(s, sep, 2)
	if len(Parts) == 1 {
		return "", Parts[0]
	}
	return Parts[0], Parts[1]
}
func SplitOnSecond(s, sep string) (string, string) {
	Parts := strings.SplitN(s, sep, 2)
	if len(Parts) == 1 {
		return Parts[0], ""
	}
	return Parts[0], Parts[1]
}

type WithUpper struct {
	source string
	upper  string
}

func (t *WithUpper) String() string {
	return t.source
}
func (t *WithUpper) Upper() string {
	return t.upper
}

func NewWithUpper(source string) WithUpper {
	return WithUpper{
		source: source,
		upper:  strings.ToUpper(source),
	}
}

func ToUpperSlice(slice []string) []string {
	var (
		Slice = make([]string, len(slice))
	)
	for Index := range slice {
		Slice[Index] = strings.ToUpper(slice[Index])
	}
	return Slice
}

func EnsureLengthWithSymbol(s string, length int, sym string) string {
	if Length := len(s); Length < length {
		return s + strings.Repeat(sym, length-len(s))
	}
	return s[:length]
}
func EnsureLength(s string, length int) string {
	return EnsureLengthWithSymbol(s, length, " ")
}

func Words(s string) map[string]bool {
	Result := make(map[string]bool)
	for _, Word := range strings.Fields(strings.NewReplacer(",", "", ".", "", "!", "", "?", "").Replace(strings.TrimSpace(s))) {
		Result[Word] = true
	}
	return Result
}

func Join[T any](elems []T, sep string) string {
	var (
		Builder strings.Builder
	)
	for Index := range elems {
		if Index > 0 {
			Builder.WriteString(sep)
		}
		Builder.WriteString(strings.TrimSpace(fmt.Sprint(elems[Index])))
	}
	return Builder.String()
}
