package segcalculator

import (
	"testing"
)

// Example test data struct, converted from your JavaScript example
type TestData struct {
	Description    string
	Body           string
	Encoding       SmsEncoding
	Segments       int
	MessageSize    int
	TotalSize      int
	Characters     int
	UnicodeScalars int
}

var testMessages = []TestData{
	{
		Description:    "GSM-7 in one segment",
		Body:           "1234567890123456789012345678901234567890123456789012345678901234567890123456789012345678901234567890123456789012345678901234567890123456789012345678901234567890",
		Encoding:       "GSM-7",
		Segments:       1,
		MessageSize:    1120,
		TotalSize:      1120,
		Characters:     160,
		UnicodeScalars: 160,
	},
	{
		Description:    "GSM-7 in two segments",
		Body:           "12345678901234567890123456789012345678901234567890123456789012345678901234567890123456789012345678901234567890123456789012345678901234567890123456789012345678901",
		Encoding:       "GSM-7",
		Segments:       2,
		MessageSize:    1127,
		TotalSize:      1223,
		Characters:     161,
		UnicodeScalars: 161,
	},
	{
		Description:    "GSM-7 in three segments",
		Body:           "1234567890123456789012345678901234567890123456789012345678901234567890123456789012345678901234567890123456789012345678901234567890123456789012345678901234567890123456789012345678901234567890123456789012345678901234567890123456789012345678901234567890123456789012345678901234567890123456789012345678901234567",
		Encoding:       "GSM-7",
		Segments:       3,
		MessageSize:    2149,
		TotalSize:      2293,
		Characters:     307,
		UnicodeScalars: 307,
	},
	{
		Description:    "UCS-2 message in one segment",
		Body:           "😜23456789012345678901234567890123456789012345678901234567890123456789",
		Encoding:       "UCS-2",
		Segments:       1,
		MessageSize:    1120,
		TotalSize:      1120,
		Characters:     69,
		UnicodeScalars: 69,
	},
	{
		Description:    "UCS-2 message in two segments",
		Body:           "😜234567890123456789012345678901234567890123456789012345678901234567890",
		Encoding:       "UCS-2",
		Segments:       2,
		MessageSize:    1136,
		TotalSize:      1232,
		Characters:     70,
		UnicodeScalars: 70,
	},
	{
		Description:    "UCS-2 message in three segments",
		Body:           "😜2345678901234567890123456789012345678901234567890123456789012345678901234567890123456789012345678901234567890123456789012345678901234",
		Encoding:       "UCS-2",
		Segments:       3,
		MessageSize:    2160,
		TotalSize:      2304,
		Characters:     134,
		UnicodeScalars: 134,
	},
	{
		Description:    "UCS-2 with two bytes extended characters in one segments boundary",
		Body:           "🇮🇹234567890123456789012345678901234567890123456789012345678901234567",
		Encoding:       "UCS-2",
		Segments:       1,
		MessageSize:    1120,
		TotalSize:      1120,
		Characters:     67,
		UnicodeScalars: 68,
	},
	{
		Description:    "UCS-2 with extended characters in two segments boundary",
		Body:           "🇮🇹2345678901234567890123456789012345678901234567890123456789012345678",
		Encoding:       "UCS-2",
		Segments:       2,
		MessageSize:    1136,
		TotalSize:      1232,
		Characters:     68,
		UnicodeScalars: 69,
	},
	{
		Description:    "UCS-2 with four bytes extended characters in one segments boundary",
		Body:           "🏳️‍🌈2345678901234567890123456789012345678901234567890123456789012345",
		Encoding:       "UCS-2",
		Segments:       1,
		MessageSize:    1120,
		TotalSize:      1120,
		Characters:     65,
		UnicodeScalars: 68,
	},
	{
		Description:    "UCS-2 with four bytes extended characters in two segments boundary",
		Body:           "🏳️‍🌈23456789012345678901234567890123456789012345678901234567890123456",
		Encoding:       "UCS-2",
		Segments:       2,
		MessageSize:    1136,
		TotalSize:      1232,
		Characters:     66,
		UnicodeScalars: 69,
	},
}

func TestSegmentedMessage(t *testing.T) {
	for _, tc := range testMessages {
		t.Run(tc.Description, func(t *testing.T) {
			// Setup your segmented message based on the test case
			segmentedMessage, err := NewSegmentedMessage(tc.Body) // Modify as needed
			if err != nil {
				t.Errorf("expected no error; but got %v", err)
			}

			// Assert conditions similar to your expect statements
			if segmentedMessage.EncodingName != tc.Encoding {
				t.Errorf("expected Encoding %s; got %s", tc.Encoding, segmentedMessage.EncodingName)
			}

			msgSize := segmentedMessage.MessageSize()
			if msgSize != tc.MessageSize {
				t.Errorf("expected message size %d; got %d", tc.MessageSize, msgSize)
			}

			if len(segmentedMessage.Segments) != tc.Segments {
				t.Errorf("expected %d segments; got %d", tc.Segments, len(segmentedMessage.Segments))
			}
			// Continue asserting other fields
		})
	}
}
