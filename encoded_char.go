package segcalculator

// EncodedChar represents an encoded character used when calculating
// segmentation. It stores the original grapheme, its encoded code units and
// whether it belongs to the GSM-7 alphabet.
type EncodedChar struct {
	Raw       string      // Raw character (grapheme)
	CodeUnits []int       // Slice of integers representing the encoded character
	IsGSM7    bool        // True if the character is a GSM7 one
	Encoding  SmsEncoding // Encoding for this character
}

func NewEncodedChar(char string, encoding SmsEncoding) *EncodedChar {
	ec := EncodedChar{
		Raw:      char,
		Encoding: encoding,
	}

	if len(char) == 1 {
		if codeUnits, found := UnicodeToGsm[rune(char[0])]; found {
			// If the character is in the GSM-7 set.
			ec.IsGSM7 = true
			ec.CodeUnits = codeUnits
			return &ec
		}
	}

	// For UCS-2 encoding or characters not in the GSM-7 set,
	// including multi-rune characters.
	ec.IsGSM7 = false
	ec.CodeUnits = toUtf16CodeUnits(char)
	return &ec
}

// toUtf16CodeUnits converts a string to UTF-16 code units.
func toUtf16CodeUnits(s string) []int {
	var codeUnits []int
	for _, r := range s {
		if r <= 0xFFFF {
			// For BMP characters, the code unit is the rune itself.
			codeUnits = append(codeUnits, int(r)) // Explicit conversion to int
		} else {
			// For supplementary characters, calculate the surrogate pair.
			r -= 0x10000
			highSurrogate := 0xD800 + ((r >> 10) & 0x3FF)
			lowSurrogate := 0xDC00 + (r & 0x3FF)
			// Explicitly convert rune (int32) to int before appending
			codeUnits = append(codeUnits, int(highSurrogate), int(lowSurrogate))
		}
	}
	return codeUnits
}

// CodeUnitSizeInBits returns the size in bits of a code unit for this character.
func (ec *EncodedChar) CodeUnitSizeInBits() int {
	if ec.Encoding == GSM7 {
		return 7
	}
	return 8 // Assuming UCS-2 uses 8 bits, but UCS-2 actually uses 16 bits per character
}

// SizeInBits calculates the total size in bits of the encoded character
func (e *EncodedChar) SizeInBits() int {
	if e.Encoding == UCS2 && e.IsGSM7 {
		// GSM characters use 16 bits in UCS-2 encoding
		return 16
	}
	var bitsPerUnit int
	if e.Encoding == GSM7 {
		bitsPerUnit = 7
	} else {
		bitsPerUnit = 16
	}
	return bitsPerUnit * len(e.CodeUnits)
}
