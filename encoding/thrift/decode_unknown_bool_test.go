package thrift_test

import (
	"errors"
	"io"
	"testing"

	"github.com/parquet-go/parquet-go/encoding/thrift"
)

func TestDecodeSkipUnknownBool(t *testing.T) {
	const sentinel = "following field"

	type boolField struct {
		Unknown bool   `thrift:"1,required"`
		After   string `thrift:"2,required"`
	}
	type boolList struct {
		Unknown []bool `thrift:"1,required"`
		After   string `thrift:"2,required"`
	}
	type nestedBool struct {
		Unknown bool `thrift:"1,required"`
	}
	type boolStruct struct {
		Unknown nestedBool `thrift:"1,required"`
		After   string     `thrift:"2,required"`
	}

	for _, protocol := range []struct {
		name string
		thrift.Protocol
		stopBytes int
	}{
		{"compact", &thrift.CompactProtocol{}, 1},
		{"binary", &thrift.BinaryProtocol{}, 3},
	} {
		t.Run(protocol.name, func(t *testing.T) {
			for _, test := range []struct {
				name  string
				value any
			}{
				{"true_field", boolField{true, sentinel}},
				{"false_field", boolField{false, sentinel}},
				{"bool_list", boolList{[]bool{true, false}, sentinel}},
				{"nested_struct", boolStruct{nestedBool{false}, sentinel}},
			} {
				t.Run(test.name, func(t *testing.T) {
					data, err := thrift.Marshal(protocol.Protocol, test.value)
					if err != nil {
						t.Fatal(err)
					}

					var decoded struct {
						After string `thrift:"2,required"`
					}
					if err := thrift.Unmarshal(protocol.Protocol, data, &decoded); err != nil {
						t.Fatal(err)
					}
					if decoded.After != sentinel {
						t.Fatalf("decoded following field = %q, want %q", decoded.After, sentinel)
					}

					// Remove the struct stop field and the last byte of the sentinel.
					if err := thrift.Unmarshal(protocol.Protocol, data[:len(data)-protocol.stopBytes-1], &decoded); !errors.Is(err, io.ErrUnexpectedEOF) {
						t.Fatalf("decoding truncated sentinel returned %v, want %v", err, io.ErrUnexpectedEOF)
					}
				})
			}
		})
	}
}
