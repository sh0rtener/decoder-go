package decoder

type Decoder interface {
	Decode(input string) (string, error)
	Encode(input string) (string, error)
}
