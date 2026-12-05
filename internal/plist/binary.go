package plist

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"time"
	"unicode/utf16"
)

// The binary format (CF's CFBinaryPList.c): header "bplist00", objects, an offset table, and a 32-byte
// trailer naming the offset and reference sizes, the object count, the top object and the table's place.

var errTruncated = errors.New("plist: binary plist is truncated")

type bdecoder struct {
	data     []byte
	offsets  []uint64
	refSize  int
	visiting map[uint64]bool // objects being decoded: a reference cycle is an error, not a hang
}

func decodeBinary(data []byte) (any, error) {
	if len(data) < 8+32 {
		return nil, errTruncated
	}
	t := data[len(data)-32:]
	offSize, refSize := int(t[6]), int(t[7])
	count := binary.BigEndian.Uint64(t[8:16])
	top := binary.BigEndian.Uint64(t[16:24])
	tableAt := binary.BigEndian.Uint64(t[24:32])
	if offSize < 1 || offSize > 8 || refSize < 1 || refSize > 8 || top >= count {
		return nil, fmt.Errorf("plist: bad binary trailer")
	}
	end := uint64(len(data) - 32)
	if count > end || tableAt > end || count*uint64(offSize) > end-tableAt {
		return nil, errTruncated
	}
	d := &bdecoder{data: data, refSize: refSize, offsets: make([]uint64, count), visiting: map[uint64]bool{}}
	for i := range d.offsets {
		o := uintN(data[tableAt+uint64(i*offSize):], offSize)
		if o < 8 || o >= end {
			return nil, fmt.Errorf("plist: object %d outside the data", i)
		}
		d.offsets[i] = o
	}
	return d.object(top)
}

func uintN(b []byte, n int) uint64 {
	var v uint64
	for i := 0; i < n; i++ {
		v = v<<8 | uint64(b[i])
	}
	return v
}

// need returns data[at:at+n] or an error.
func (d *bdecoder) need(at, n uint64) ([]byte, error) {
	if at > uint64(len(d.data)) || n > uint64(len(d.data))-at {
		return nil, errTruncated
	}
	return d.data[at : at+n], nil
}

// length reads an object's count: in the marker's low nibble, or 0xF and an int object following it.
func (d *bdecoder) length(at uint64, nibble byte) (n, next uint64, err error) {
	if nibble != 0xF {
		return uint64(nibble), at + 1, nil
	}
	b, err := d.need(at+1, 1)
	if err != nil {
		return 0, 0, err
	}
	if b[0]>>4 != 0x1 {
		return 0, 0, fmt.Errorf("plist: bad length marker")
	}
	size := uint64(1) << (b[0] & 0xF)
	v, err := d.need(at+2, size)
	if err != nil || size > 8 {
		return 0, 0, errTruncated
	}
	return uintN(v, int(size)), at + 2 + size, nil
}

func (d *bdecoder) refs(at, n uint64) ([]uint64, error) {
	b, err := d.need(at, n*uint64(d.refSize))
	if err != nil {
		return nil, err
	}
	out := make([]uint64, n)
	for i := range out {
		out[i] = uintN(b[i*d.refSize:], d.refSize)
	}
	return out, nil
}

func (d *bdecoder) object(ref uint64) (any, error) {
	if ref >= uint64(len(d.offsets)) {
		return nil, fmt.Errorf("plist: reference %d out of range", ref)
	}
	if d.visiting[ref] {
		return nil, fmt.Errorf("plist: reference cycle at object %d", ref)
	}
	d.visiting[ref] = true
	defer delete(d.visiting, ref)

	at := d.offsets[ref]
	m := d.data[at]
	kind, nibble := m>>4, m&0xF
	switch kind {
	case 0x0:
		switch m {
		case 0x00:
			return nil, nil
		case 0x08:
			return false, nil
		case 0x09:
			return true, nil
		}
		return nil, fmt.Errorf("plist: unknown marker %#x", m)
	case 0x1:
		size := uint64(1) << nibble
		b, err := d.need(at+1, size)
		if err != nil {
			return nil, err
		}
		switch size {
		case 1, 2, 4: // unsigned
			return int64(uintN(b, int(size))), nil
		case 8:
			return int64(binary.BigEndian.Uint64(b)), nil
		case 16: // CF writes values above int64 as 16 bytes, the high half zero
			return binary.BigEndian.Uint64(b[8:]), nil
		}
		return nil, fmt.Errorf("plist: integer of %d bytes", size)
	case 0x2:
		size := uint64(1) << nibble
		b, err := d.need(at+1, size)
		if err != nil {
			return nil, err
		}
		switch size {
		case 4:
			return float64(math.Float32frombits(binary.BigEndian.Uint32(b))), nil
		case 8:
			return math.Float64frombits(binary.BigEndian.Uint64(b)), nil
		}
		return nil, fmt.Errorf("plist: real of %d bytes", size)
	case 0x3:
		b, err := d.need(at+1, 8)
		if err != nil {
			return nil, err
		}
		secs := math.Float64frombits(binary.BigEndian.Uint64(b))
		ref := time.Date(2001, 1, 1, 0, 0, 0, 0, time.UTC)
		return ref.Add(time.Duration(secs * float64(time.Second))), nil
	case 0x4, 0x5, 0x6, 0xA, 0xD:
		n, next, err := d.length(at, nibble)
		if err != nil {
			return nil, err
		}
		switch kind {
		case 0x4:
			b, err := d.need(next, n)
			if err != nil {
				return nil, err
			}
			return append([]byte(nil), b...), nil
		case 0x5:
			b, err := d.need(next, n)
			return string(b), err
		case 0x6:
			b, err := d.need(next, 2*n)
			if err != nil {
				return nil, err
			}
			u := make([]uint16, n)
			for i := range u {
				u[i] = binary.BigEndian.Uint16(b[2*i:])
			}
			return string(utf16.Decode(u)), nil
		case 0xA:
			refs, err := d.refs(next, n)
			if err != nil {
				return nil, err
			}
			out := make([]any, n)
			for i, r := range refs {
				if out[i], err = d.object(r); err != nil {
					return nil, err
				}
			}
			return out, nil
		default: // 0xD
			refs, err := d.refs(next, 2*n)
			if err != nil {
				return nil, err
			}
			out := make(map[string]any, n)
			for i := uint64(0); i < n; i++ {
				k, err := d.object(refs[i])
				if err != nil {
					return nil, err
				}
				key, ok := k.(string)
				if !ok {
					return nil, fmt.Errorf("plist: dictionary key is %T", k)
				}
				if out[key], err = d.object(refs[n+i]); err != nil {
					return nil, err
				}
			}
			return out, nil
		}
	case 0x8:
		b, err := d.need(at+1, uint64(nibble)+1)
		if err != nil {
			return nil, err
		}
		return UID(uintN(b, int(nibble)+1)), nil
	}
	return nil, fmt.Errorf("plist: unknown marker %#x", m)
}
