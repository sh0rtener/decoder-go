package decoder

import (
	"errors"
	"strings"
)

const alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/"

type Base64Decoder struct {
}

func (b Base64Decoder) Encode(input string) (string, error) {
	if len(input) == 0 { // if string is empty, then return empty result
		return "", nil
	}

	bytes := []byte(input)                               // get bytes slice from input
	encodedString := make([]byte, 0, (len(bytes)+2)/3*4) // create a new slice with capacity = encoded string

	for i := 0; i < len(bytes); i += 3 { // read by 3 bytes on interation
		var b1, b2, b3 byte // create three bytes

		b1 = bytes[i]

		if i+1 < len(bytes) { // check before set
			b2 = bytes[i+1]
		}

		if i+2 < len(bytes) { // check before set
			b3 = bytes[i+2]
		}

		block := uint32(b1)<<16 | uint32(b2)<<8 | uint32(b3) // create a block of bytes. next use by 3 bytes from this

		// 0x3F => 63, stay only 6 bits from alphabet
		encodedString = append(encodedString, alphabet[(block>>18)&0x3F])
		encodedString = append(encodedString, alphabet[(block>>12)&0x3F])

		if i+1 < len(bytes) {
			encodedString = append(encodedString, alphabet[(block>>6)&0x3F])
		} else {
			encodedString = append(encodedString, '=')
		}

		if i+1 < len(bytes) {
			encodedString = append(encodedString, alphabet[block&0x3F])
		} else {
			encodedString = append(encodedString, '=')
		}
	}

	return string(encodedString), nil
}

func (b Base64Decoder) Decode(input string) (string, error) {
	if len(input) < 4 {
		return "", errors.New("invalid base64 string")
	}

	result := make([]byte, 0)

	for i := 0; i < len(input); i += 4 {

		c1 := input[i]
		c2 := input[i+1]
		c3 := input[i+2]
		c4 := input[i+3]

		i1 := strings.IndexByte(alphabet, c1)
		i2 := strings.IndexByte(alphabet, c2)

		i3 := 0
		if c3 != '=' {
			i3 = strings.IndexByte(alphabet, c3)
		}

		i4 := 0
		if c4 != '=' {
			i4 = strings.IndexByte(alphabet, c4)
		}

		block := uint32(i1)<<18 |
			uint32(i2)<<12 |
			uint32(i3)<<6 |
			uint32(i4)

		b1 := byte((block >> 16) & 0xFF)
		b2 := byte((block >> 8) & 0xFF)
		b3 := byte(block & 0xFF)

		result = append(result, b1)

		if c3 != '=' {
			result = append(result, b2)
		}

		if c4 != '=' {
			result = append(result, b3)
		}
	}

	return string(result), nil
}
