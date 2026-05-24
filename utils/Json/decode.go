package Json

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"

	"github.com/go-viper/mapstructure/v2"
	"github.com/labyla/x-search/utils/OS"
)

type DecodeOption struct {
	Json func(*json.Decoder)
	Map  func(*mapstructure.DecoderConfig)
}

func WithDisallowUnknownFields() DecodeOption {
	return DecodeOption{
		Json: func(decoder *json.Decoder) { decoder.DisallowUnknownFields() },
		Map:  func(config *mapstructure.DecoderConfig) { config.ErrorUnused = true },
	}
}

func newDecoder(r io.Reader, options ...DecodeOption) *json.Decoder {
	Decoder := json.NewDecoder(r)
	for Index := range options {
		options[Index].Json(Decoder)
	}
	return Decoder
}

// - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -

func DecodeFromBytes(data []byte, v any, options ...DecodeOption) error {
	return newDecoder(bytes.NewBuffer(data), options...).Decode(v)
}
func DecodeFromBytesInto[T any](data []byte, options ...DecodeOption) (*T, error) {
	var Result T
	return &Result, DecodeFromBytes(data, &Result, options...)
}

// - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -

func DecodeFromMap(data map[string]interface{}, v any, options ...DecodeOption) error {
	Config := mapstructure.DecoderConfig{
		Metadata: nil,
		Result:   v,
		TagName:  "json",
	}
	for Index := range options {
		options[Index].Map(&Config)
	}

	switch Decoder, err := mapstructure.NewDecoder(&Config); err {
	case nil:
		return Decoder.Decode(data)
	default:
		return err
	}
}
func DecodeFromMapInto[T any](data map[string]interface{}, options ...DecodeOption) (*T, error) {
	var Result T
	return &Result, DecodeFromMap(data, &Result, options...)
}

// - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -

func DecodeFromString(data string, v any, options ...DecodeOption) error {
	return DecodeFromBytes([]byte(data), v, options...)
}
func DecodeFromStringInto[T any](data string, options ...DecodeOption) (*T, error) {
	var Result T
	return &Result, DecodeFromString(data, &Result, options...)
}

// - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -

func DecodeFromFile(path string, v any, options ...DecodeOption) error {
	File, err := os.Open(path)
	if err != nil {
		return err
	}
	defer File.Close()
	return newDecoder(File, options...).Decode(v)
}
func DecodeFromFileInto[T any](filePath string, options ...DecodeOption) (*T, error) {
	var Result T
	return &Result, DecodeFromFile(filePath, &Result, options...)
}

// - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -

func DecodeFromReader(reader io.Reader, v any, options ...DecodeOption) error {
	return newDecoder(reader, options...).Decode(v)
}
func DecodeFromReaderInto[T any](reader io.Reader, options ...DecodeOption) (*T, error) {
	var Result T
	return &Result, DecodeFromReader(reader, &Result, options...)
}

// - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -

func DecodeFrom(data interface{}, v any, options ...DecodeOption) error {
	switch Data := data.(type) {
	case []byte:
		return DecodeFromBytes(Data, v, options...)
	case map[string]interface{}:
		return DecodeFromMap(Data, v, options...)
	case string:
		return DecodeFromString(Data, v, options...)
	case OS.Path:
		return DecodeFromFile(string(Data), v, options...)
	case io.Reader:
		return DecodeFromReader(Data, v, options...)
	default:
		return fmt.Errorf("invalid data: %T", data)
	}
}
func DecodeFromInto[T any](data interface{}, options ...DecodeOption) (*T, error) {
	var Result T
	return &Result, DecodeFrom(data, &Result, options...)
}
