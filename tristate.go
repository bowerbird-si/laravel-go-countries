package countries

// Tristate is a boolean the data may leave unset: a country's postal_code, landlocked and
// eu_member are true, false or null, and PHP's usesPostalCode(), isLandlocked() and isEuMember()
// return just that.
//
// The zero value is Unknown. Test it with True, False or Known; a Tristate does not convert to a
// bool, so the null case cannot go unnoticed.
type Tristate uint8

// The three states of a Tristate.
const (
	Unknown Tristate = iota
	False
	True
)

// Known reports whether the data sets the value: True or False, and not Unknown or a value no data
// gives. Go-only: PHP has no such method, it compares with null.
func (t Tristate) Known() bool { return t == True || t == False }

// True reports whether the data sets the value to true. Unknown is not true. Go-only: PHP has no
// such method, it uses the value in an if.
func (t Tristate) True() bool { return t == True }

// False reports whether the data sets the value to false. Unknown is not false. Go-only: PHP has no
// such method, it compares with false.
func (t Tristate) False() bool { return t == False }

// IsZero reports whether the value is unknown: Unknown, or a value no data gives. Go-only.
func (t Tristate) IsZero() bool { return !t.Known() }

// String returns "true", "false" or "" for an unknown value. Go-only: PHP has no such method.
func (t Tristate) String() string {
	switch t {
	case True:
		return "true"
	case False:
		return "false"
	}
	return ""
}

// MarshalJSON writes true, false or null. Go-only: encoding/json calls it.
func (t Tristate) MarshalJSON() ([]byte, error) {
	switch t {
	case True:
		return []byte("true"), nil
	case False:
		return []byte("false"), nil
	}
	return []byte("null"), nil
}

// tristate reads a Tristate from a raw value: a bool, or Unknown for anything else.
func tristate(v any) Tristate {
	switch b := v.(type) {
	case bool:
		if b {
			return True
		}
		return False
	}
	return Unknown
}
