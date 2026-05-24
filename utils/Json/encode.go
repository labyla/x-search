package Json

import (
	"bytes"
	"encoding/json"
)

func Encode(v any, pretty bool) ([]byte, error) {
	var (
		Buffer  bytes.Buffer
		Encoder = json.NewEncoder(&Buffer)
	)
	if pretty {
		Encoder.SetIndent("", "    ")
	}
	if err := Encoder.Encode(v); err != nil {
		return nil, err
	}
	return Buffer.Bytes(), nil
}

func EncodeToString(v any, pretty bool) (string, error) {
	Bytes, err := Encode(v, pretty)
	if err != nil {
		return "", err
	}
	return string(Bytes), nil
}
