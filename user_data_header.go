package segcalculator

// UserDataHeader represents a User Data Header as per the GSM SMS
// specification. Twilio messages reserve six of these per segment in a
// concatenated message.
type UserDataHeader struct {
	IsReservedChar   bool
	IsUserDataHeader bool
}

// NewUserDataHeader creates and returns a new instance of UserDataHeader.
func NewUserDataHeader() *UserDataHeader {
	return &UserDataHeader{
		IsReservedChar:   true,
		IsUserDataHeader: true,
	}
}

// CodeUnitSizeInBits returns the size in bits of a code unit.
// It's implemented as a function instead of a method because it doesn't depend on instance data.
func CodeUnitSizeInBits() int {
	return 8
}

// SizeInBits returns the size in bits of the UserDataHeader.
func (u *UserDataHeader) SizeInBits() int {
	return 8
}
