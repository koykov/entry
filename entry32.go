package entry

import "fmt"

// Entry32 compacts uint16 lo/hi values.
type Entry32 uint32

func NewEntry32(lo, hi uint16) Entry32 {
	var e Entry32
	e.Encode(lo, hi)
	return e
}

// Encode combines lo/hi values into one uint32 int.
func (e *Entry32) Encode(lo, hi uint16) {
	*e = Entry32(lo)<<16 | Entry32(hi)
}

// Decode splits e to lo/hi uint16 values.
func (e *Entry32) Decode() (lo, hi uint16) {
	lo = uint16(*e >> 16)
	hi = uint16(*e)
	return
}

// Lo return low part of entry.
func (e *Entry32) Lo() uint16 {
	return uint16(*e >> 16)
}

// Hi return high part of entry.
func (e *Entry32) Hi() uint16 {
	return uint16(*e)
}

// ExtractFrom takes [lo:hi] subslice from b.
func (e *Entry32) ExtractFrom(b []byte) []byte {
	lo, hi := e.Decode()
	if int(lo) < len(b) && lo <= hi {
		return b[lo:hi]
	}
	return nil
}

// ExtractFromString takes [lo:hi] substring from s.
func (e *Entry32) ExtractFromString(s string) string {
	lo, hi := e.Decode()
	if int(lo) < len(s) && lo <= hi {
		return s[lo:hi]
	}
	return ""
}

func (e *Entry32) Reset() {
	*e = 0
}

func (e *Entry32) DebugString() string {
	return fmt.Sprintf("%d: lo %d hi %d", *e, e.Lo(), e.Hi())
}
