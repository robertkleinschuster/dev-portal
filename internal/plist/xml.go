package plist

import (
	"bytes"
	"encoding/base64"
	"encoding/xml"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"
	"time"
)

// decodeXML reads the XML form (Apple's DTD: plist > one value).
func decodeXML(data []byte) (any, error) {
	dec := xml.NewDecoder(bytes.NewReader(data))
	dec.Strict = true
	for {
		tok, err := dec.Token()
		if err != nil {
			return nil, fmt.Errorf("plist: no <plist> element: %w", err)
		}
		if se, ok := tok.(xml.StartElement); ok {
			if se.Name.Local != "plist" {
				return nil, fmt.Errorf("plist: root element <%s>", se.Name.Local)
			}
			v, end, err := xmlValue(dec)
			if err != nil {
				return nil, err
			}
			if end {
				return nil, fmt.Errorf("plist: empty <plist>")
			}
			return v, nil
		}
	}
}

// xmlValue reads the next value element; end = the enclosing element closed instead.
func xmlValue(dec *xml.Decoder) (v any, end bool, err error) {
	for {
		tok, err := dec.Token()
		if err != nil {
			return nil, false, fmt.Errorf("plist: %w", err)
		}
		switch t := tok.(type) {
		case xml.EndElement:
			return nil, true, nil
		case xml.StartElement:
			v, err := xmlElement(dec, t)
			return v, false, err
		}
	}
}

func xmlText(dec *xml.Decoder) (string, error) {
	var b strings.Builder
	for {
		tok, err := dec.Token()
		if err != nil {
			return "", fmt.Errorf("plist: %w", err)
		}
		switch t := tok.(type) {
		case xml.CharData:
			b.Write(t)
		case xml.EndElement:
			return b.String(), nil
		case xml.StartElement:
			return "", fmt.Errorf("plist: <%s> inside a text value", t.Name.Local)
		}
	}
}

func xmlElement(dec *xml.Decoder, se xml.StartElement) (any, error) {
	switch se.Name.Local {
	case "dict":
		out := map[string]any{}
		for {
			tok, err := dec.Token()
			if err != nil {
				return nil, fmt.Errorf("plist: %w", err)
			}
			switch t := tok.(type) {
			case xml.EndElement:
				return out, nil
			case xml.StartElement:
				if t.Name.Local != "key" {
					return nil, fmt.Errorf("plist: <%s> where a <key> belongs", t.Name.Local)
				}
				key, err := xmlText(dec)
				if err != nil {
					return nil, err
				}
				v, end, err := xmlValue(dec)
				if err != nil {
					return nil, err
				}
				if end {
					return nil, fmt.Errorf("plist: key %q without a value", key)
				}
				out[key] = v
			}
		}
	case "array":
		out := []any{}
		for {
			v, end, err := xmlValue(dec)
			if err != nil {
				return nil, err
			}
			if end {
				return out, nil
			}
			out = append(out, v)
		}
	case "true", "false":
		if err := dec.Skip(); err != nil {
			return nil, err
		}
		return se.Name.Local == "true", nil
	}
	s, err := xmlText(dec)
	if err != nil {
		return nil, err
	}
	switch se.Name.Local {
	case "string":
		return s, nil
	case "integer":
		s = strings.TrimSpace(s)
		if i, err := strconv.ParseInt(s, 0, 64); err == nil {
			return i, nil
		}
		u, err := strconv.ParseUint(s, 0, 64)
		if err != nil {
			return nil, fmt.Errorf("plist: integer %q", s)
		}
		return u, nil
	case "real":
		f, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
		if err != nil {
			return nil, fmt.Errorf("plist: real %q", s)
		}
		return f, nil
	case "date":
		t, err := time.Parse(time.RFC3339, strings.TrimSpace(s))
		if err != nil {
			return nil, fmt.Errorf("plist: date %q", s)
		}
		return t, nil
	case "data":
		clean := strings.Map(func(r rune) rune {
			if r == ' ' || r == '\t' || r == '\n' || r == '\r' {
				return -1
			}
			return r
		}, s)
		b, err := base64.StdEncoding.DecodeString(clean)
		if err != nil {
			return nil, fmt.Errorf("plist: data: %w", err)
		}
		return b, nil
	}
	return nil, fmt.Errorf("plist: unknown element <%s>", se.Name.Local)
}

// EncodeXML writes v (the types Decode returns; dictionaries in key order) as an XML property list.
func EncodeXML(v any) ([]byte, error) {
	var b bytes.Buffer
	b.WriteString(xml.Header)
	b.WriteString(`<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">` + "\n")
	b.WriteString(`<plist version="1.0">` + "\n")
	if err := encodeValue(&b, v, 0); err != nil {
		return nil, err
	}
	b.WriteString("</plist>\n")
	return b.Bytes(), nil
}

func escaped(w io.Writer, s string) {
	xml.EscapeText(w, []byte(s)) // writes to a bytes.Buffer: cannot fail
}

func encodeValue(b *bytes.Buffer, v any, depth int) error {
	indent := strings.Repeat("\t", depth)
	b.WriteString(indent)
	switch x := v.(type) {
	case map[string]any:
		keys := make([]string, 0, len(x))
		for k := range x {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		b.WriteString("<dict>\n")
		for _, k := range keys {
			b.WriteString(indent + "\t<key>")
			escaped(b, k)
			b.WriteString("</key>\n")
			if err := encodeValue(b, x[k], depth+1); err != nil {
				return err
			}
		}
		b.WriteString(indent + "</dict>\n")
	case []any:
		b.WriteString("<array>\n")
		for _, e := range x {
			if err := encodeValue(b, e, depth+1); err != nil {
				return err
			}
		}
		b.WriteString(indent + "</array>\n")
	case string:
		b.WriteString("<string>")
		escaped(b, x)
		b.WriteString("</string>\n")
	case bool:
		if x {
			b.WriteString("<true/>\n")
		} else {
			b.WriteString("<false/>\n")
		}
	case int64:
		fmt.Fprintf(b, "<integer>%d</integer>\n", x)
	case int:
		fmt.Fprintf(b, "<integer>%d</integer>\n", x)
	case float64:
		fmt.Fprintf(b, "<real>%s</real>\n", strconv.FormatFloat(x, 'g', -1, 64))
	case time.Time:
		fmt.Fprintf(b, "<date>%s</date>\n", x.UTC().Format(time.RFC3339))
	case []byte:
		fmt.Fprintf(b, "<data>%s</data>\n", base64.StdEncoding.EncodeToString(x))
	default:
		return fmt.Errorf("plist: cannot encode %T", v)
	}
	return nil
}
