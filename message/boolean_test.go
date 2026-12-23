package message

import "testing"

// TestParseBool verifies BER boolean decoding (ITU-T Rec. X.690, clause 8.2.2):
// 0x00 is FALSE, any non-zero octet is TRUE. Only CER/DER (clause 11.1) and the
// LDAP profile (RFC 4511, section 5.1) restrict TRUE to 0xFF - go-ldap sends 0x01.
func TestParseBool(t *testing.T) {
	for _, test := range []struct {
		data     []byte
		expected bool
		wantErr  bool
	}{
		{[]byte{0x00}, false, false},
		{[]byte{0xff}, true, false},
		{[]byte{0x01}, true, false},
		{[]byte{}, false, true},
		{[]byte{0x00, 0x00}, false, true},
	} {
		value, err := parseBool(test.data)
		if test.wantErr != (err != nil) {
			t.Errorf("parseBool(% x) error = %v, wantErr %v", test.data, err, test.wantErr)
			continue
		}
		if !test.wantErr && value != test.expected {
			t.Errorf("parseBool(% x) = %v, expected %v", test.data, value, test.expected)
		}
	}
}
