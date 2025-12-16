package segcalculator

import (
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/rivo/uniseg"
)

// SmsEncoding represents the SMS encoding used for a message.
//
// The library supports GSM-7, UCS-2 and an automatic mode that selects
// the most efficient encoding based on the message content.
type SmsEncoding string

const (
	// GSM7 uses the GSM-7 character set and packing rules.
	GSM7 SmsEncoding = "GSM-7"
	// UCS2 uses UCS-2 (UTF-16-like) encoding for characters outside GSM-7.
	UCS2 SmsEncoding = "UCS-2"
	// Auto automatically picks GSM-7 or UCS-2 depending on the message content.
	Auto SmsEncoding = "auto"
)

// LineBreakStyle describes the newline style detected in a message body.
type LineBreakStyle string

const (
	// LF represents Unix-style line endings ("\n").
	LF LineBreakStyle = "LF"
	// CRLF represents Windows-style line endings ("\r\n").
	CRLF LineBreakStyle = "CRLF"
	// LFCRLF represents a mix of LF and CRLF line endings.
	LFCRLF LineBreakStyle = "LF+CRLF"
	// NoBreak indicates that no line breaks were found.
	NoBreak LineBreakStyle = ""
)

// SegmentedMessage contains the result of analysing an SMS body for
// Twilio-style segmentation. It exposes the segments and useful metadata
// such as encoding, character counts and warnings.
type SegmentedMessage struct {
	// Encoding is the requested encoding (or Auto).
	Encoding SmsEncoding
	// Segments holds the calculated SMS segments.
	Segments []*Segment
	// Graphemes is the list of Unicode grapheme clusters in the message.
	Graphemes []string
	// EncodingName is the actual encoding used after auto-detection.
	EncodingName SmsEncoding
	// NumberOfUnicodeScalars is the number of Unicode scalars in the message.
	NumberOfUnicodeScalars int
	// NumberOfCharacters is the length in GSM or UCS-2 code units (per Twilio).
	NumberOfCharacters int
	// EncodedChars contains the per-character encoding information.
	EncodedChars []*EncodedChar
	// LineBreakStyle describes which kind of line breaks the message uses.
	LineBreakStyle *LineBreakStyle
	// Warnings contains any non-fatal issues discovered during analysis.
	Warnings []string
}

// Config holds optional configuration for NewSegmentedMessage.
// Use the provided Option helpers instead of constructing it directly.
type Config struct {
	encoding      SmsEncoding
	smartEncoding bool
}

// Option configures how a SegmentedMessage is built.
type Option func(c *Config)

// Encoding forces a specific encoding (GSM-7 or UCS-2) instead of Auto.
func Encoding(encoding SmsEncoding) Option {
	return func(c *Config) {
		c.encoding = encoding
	}
}

// SmartEncoding enables or disables smart character replacement to keep the
// message within the GSM-7 alphabet when possible.
func SmartEncoding(smartEncoding bool) Option {
	return func(c *Config) {
		c.smartEncoding = smartEncoding
	}
}

// NewSegmentedMessage analyses the given message body and returns a
// SegmentedMessage with Twilio-style segmentation information.
//
// Use Option values such as Encoding and SmartEncoding to control how the
// message is processed.
func NewSegmentedMessage(message string, opts ...Option) (*SegmentedMessage, error) {
	// Default
	cfg := &Config{
		encoding:      Auto,
		smartEncoding: false,
	}

	// Apply opts
	for _, opt := range opts {
		opt(cfg)
	}

	// Validate encoding
	if cfg.encoding != GSM7 && cfg.encoding != UCS2 && cfg.encoding != Auto {
		return nil, errors.New("unsupported encoding")
	}

	// If smartEncoding is true, replace characters by smart encoding
	if cfg.smartEncoding {
		chars := strings.Split(message, "")
		for idx, char := range chars {
			if v, found := SmartEncodingMap[char]; found {
				chars[idx] = v
			}
		}

		message = strings.Join(chars, "")
	}

	// Create a new grapheme cluster scanner
	var graphemes []string
	gr := uniseg.NewGraphemes(message)
	for gr.Next() {
		grapheme := gr.Str()
		// Special handling for the "\r\n" sequence if necessary
		if grapheme == "\r\n" {
			graphemes = append(graphemes, "\r", "\n")
		} else {
			graphemes = append(graphemes, grapheme)
		}
	}

	// Number of Unicode Scalars (i.e. unicode pairs) the message is made of
	// some characters (e.g. extended emoji) can be made of more than one unicode pair
	var numberOfUnicodeScalars int
	for range message {
		numberOfUnicodeScalars++
	}

	var encodingName SmsEncoding
	if cfg.encoding == Auto {
		if hasAnyUCSCharacters(graphemes) {
			encodingName = UCS2
		} else {
			encodingName = GSM7
		}
	} else {
		if cfg.encoding == GSM7 && hasAnyUCSCharacters(graphemes) {
			return nil, errors.New("message provided is incompatible with GSM-7 encoding")
		}
		encodingName = cfg.encoding
	}

	encodedChars := NewEncodeCharsWithGraphemes(graphemes, encodingName)

	var numberOfCharacters int
	if encodingName == UCS2 {
		numberOfCharacters = len(graphemes)
	} else {
		numberOfCharacters = countCodeUnits(encodedChars)
	}

	sm := SegmentedMessage{
		Encoding:               cfg.encoding,
		Segments:               BuildSegments(encodedChars),
		Graphemes:              graphemes,
		EncodingName:           encodingName,
		NumberOfUnicodeScalars: numberOfUnicodeScalars,
		NumberOfCharacters:     numberOfCharacters,
		EncodedChars:           encodedChars,
		Warnings:               nil,
	}

	sm.LineBreakStyle = sm.DetectLineBreakStyle(message)
	sm.Warnings = sm.CheckForWarnings()

	return &sm, nil
}

// hasAnyUCSCharacters reports whether any grapheme requires UCS-2 encoding.
func hasAnyUCSCharacters(graphemes []string) bool {
	for _, grapheme := range graphemes {
		// Since graphemes might consist of multiple runes, check each rune
		for _, runeValue := range grapheme {
			if _, exists := UnicodeToGsm[runeValue]; !exists || utf8.RuneLen(runeValue) > 1 {
				return true
			}
		}
	}
	return false
}

// NewEncodeCharsWithGraphemes converts a list of graphemes into EncodedChar
// values using the provided encoding.
func NewEncodeCharsWithGraphemes(graphemes []string, encodingName SmsEncoding) []*EncodedChar {
	var encodedChars []*EncodedChar
	for _, grapheme := range graphemes {
		encodedChar := NewEncodedChar(grapheme, encodingName)
		encodedChars = append(encodedChars, encodedChar)
	}
	return encodedChars
}

// countCodeUnits calculates the total number of code units in a slice of EncodedChar.
func countCodeUnits(encodedChars []*EncodedChar) int {
	total := 0
	for _, encodedChar := range encodedChars {
		total += len(encodedChar.CodeUnits)
	}
	return total
}

// BuildSegments constructs segments from encoded characters
// BuildSegments constructs segments from encoded characters according to
// Twilio's concatenated SMS rules.
func BuildSegments(encodedChars []*EncodedChar) []*Segment {
	var segments []*Segment
	segments = append(segments, NewSegment(false))
	currentSegment := segments[0]

	for _, encodedChar := range encodedChars {
		if currentSegment.FreeSizeInBits() < encodedChar.SizeInBits() {
			segments = append(segments, NewSegment(true))
			currentSegment = segments[len(segments)-1]
			previousSegment := segments[len(segments)-2]

			if !previousSegment.HasUserDataHeader {
				removedChars := previousSegment.AddHeader()
				for _, char := range removedChars {
					currentSegment.Push(char)
				}
			}
		}
		currentSegment.Push(encodedChar)
	}

	return segments
}

// TotalSize calculates the total size of the message in bits, including the user data header if present.
// TotalSize calculates the total size of the message in bits, including any
// user data headers.
func (sm *SegmentedMessage) TotalSize() int {
	totalSize := 0
	for _, segment := range sm.Segments {
		totalSize += segment.SizeInBits()
	}
	return totalSize
}

// MessageSize calculates the total size of the message in bits, excluding the user data header if present.
// MessageSize calculates the total size of the message in bits, excluding
// user data headers.
func (sm *SegmentedMessage) MessageSize() int {
	messageSize := 0
	for _, segment := range sm.Segments {
		messageSize += segment.MessageSizeInBits()
	}
	return messageSize
}

// SegmentsCount returns the number of segments.
// SegmentsCount returns the number of SMS segments.
func (sm *SegmentedMessage) SegmentsCount() int {
	return len(sm.Segments)
}

// GetNonGsmCharacters returns a slice of characters that are not GSM-7 compatible.
// GetNonGsmCharacters returns all characters that are not representable in
// the GSM-7 character set.
func (sm *SegmentedMessage) GetNonGsmCharacters() []string {
	var nonGsmChars []string
	for _, encodedChar := range sm.EncodedChars {
		if !encodedChar.IsGSM7 {
			nonGsmChars = append(nonGsmChars, encodedChar.Raw)
		}
	}
	return nonGsmChars
}

// DetectLineBreakStyle determines the line break style used in a message.
// DetectLineBreakStyle determines the line break style used in a message.
func (sm *SegmentedMessage) DetectLineBreakStyle(message string) *LineBreakStyle {
	hasWindowsStyle := strings.Contains(message, "\r\n")
	hasUnixStyle := strings.Contains(message, "\n")
	mixedStyle := hasWindowsStyle && hasUnixStyle
	noBreakLine := !hasWindowsStyle && !hasUnixStyle

	if noBreakLine {
		return nil
	}

	lineBreak := CRLF
	if mixedStyle {
		lineBreak = LFCRLF
	}
	if hasUnixStyle {
		lineBreak = LF
	}
	return &lineBreak
}

// CheckForWarnings generates warnings related to line break styles.
// CheckForWarnings generates any non-fatal warnings related to the message
// content, such as non-LF line endings.
func (sm *SegmentedMessage) CheckForWarnings() []string {
	var warnings []string
	if sm.LineBreakStyle != nil && *sm.LineBreakStyle != LF {
		warnings = append(warnings, "The message has line breaks, the web page utility only supports LF style. If you insert a CRLF it will be converted to LF.")
	}
	return warnings
}
