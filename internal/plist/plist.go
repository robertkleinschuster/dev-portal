// Package plist decodes Apple property lists - the binary form (bplist00, as an app's Info.plist ships)
// and the XML form (as a provisioning profile carries it) - into plain Go values, and writes the XML form.
//
// Values: map[string]any, []any, string, int64, uint64 (only for integers beyond int64), float64, bool,
// time.Time, []byte. A keyed-archiver UID decodes as UID.
package plist

import (
	"bytes"
	"fmt"
)

// UID is a binary plist's UID object (used by NSKeyedArchiver).
type UID uint64

// Decode reads a binary or XML property list.
func Decode(data []byte) (any, error) {
	if bytes.HasPrefix(data, []byte("bplist00")) {
		return decodeBinary(data)
	}
	return decodeXML(data)
}

// Dict decodes a property list whose top level is a dictionary.
func Dict(data []byte) (map[string]any, error) {
	v, err := Decode(data)
	if err != nil {
		return nil, err
	}
	d, ok := v.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("plist: top level is %T, not a dictionary", v)
	}
	return d, nil
}

// String is d[key] when it is a string, else "".
func String(d map[string]any, key string) string {
	s, _ := d[key].(string)
	return s
}

// Map is d[key] when it is a dictionary, else nil.
func Map(d map[string]any, key string) map[string]any {
	m, _ := d[key].(map[string]any)
	return m
}

// Strings is d[key] when it is an array, its string elements; else nil.
func Strings(d map[string]any, key string) []string {
	a, _ := d[key].([]any)
	var out []string
	for _, x := range a {
		if s, ok := x.(string); ok {
			out = append(out, s)
		}
	}
	return out
}
