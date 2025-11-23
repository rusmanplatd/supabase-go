package realtime

import (
	"encoding/json"
)

// Serializer handles message encoding/decoding
type Serializer struct {
	encoder func(interface{}, func([]byte)) error
	decoder func([]byte, func(RealtimeMessage)) error
}

// NewSerializer creates a new serializer with optional custom encoder/decoder
func NewSerializer(encoder func(interface{}, func([]byte)) error, decoder func([]byte, func(RealtimeMessage)) error) *Serializer {
	s := &Serializer{}

	if encoder != nil {
		s.encoder = encoder
	} else {
		s.encoder = defaultEncoder
	}

	if decoder != nil {
		s.decoder = decoder
	} else {
		s.decoder = defaultDecoder
	}

	return s
}

// Encode encodes a message
func (s *Serializer) Encode(msg interface{}, callback func([]byte)) error {
	return s.encoder(msg, callback)
}

// Decode decodes a message
func (s *Serializer) Decode(data []byte, callback func(RealtimeMessage)) error {
	return s.decoder(data, callback)
}

// defaultEncoder is the default JSON encoder
func defaultEncoder(msg interface{}, callback func([]byte)) error {
	data, err := json.Marshal(msg)
	if err != nil {
		return err
	}
	callback(data)
	return nil
}

// defaultDecoder is the default JSON decoder
func defaultDecoder(data []byte, callback func(RealtimeMessage)) error {
	var msg RealtimeMessage
	if err := json.Unmarshal(data, &msg); err != nil {
		return err
	}
	callback(msg)
	return nil
}
