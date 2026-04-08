package email

import (
	"bytes"
	"email_signer/internal/domain/model"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"mime/multipart"
	"net/mail"
	"strings"
)

type EnvelopeParser struct{}

func NewEnvelopeParser() *EnvelopeParser {
	return &EnvelopeParser{}
}

func (p *EnvelopeParser) ExtractEnvelope(rawMessage []byte) (*model.SecureEnvelope, string, string, error) {
	msg, err := mail.ReadMessage(bytes.NewReader(rawMessage))
	if err != nil {
		return nil, "", "", err
	}

	from := msg.Header.Get("From")
	subject := msg.Header.Get("Subject")
	ct := msg.Header.Get("Content-Type")

	mediaType, params, err := mime.ParseMediaType(ct)
	if err != nil {
		return nil, from, subject, err
	}

	if strings.HasPrefix(mediaType, "multipart/") {
		mr := multipart.NewReader(msg.Body, params["boundary"])

		for {
			part, err := mr.NextPart()
			if errors.Is(err, io.EOF) {
				break
			}

			if err != nil {
				return nil, from, subject, err
			}

			envelope, ok, err := parseEnvelopePart(part)
			if err != nil {
				return nil, from, subject, err
			}

			if ok {
				return envelope, from, subject, nil
			}
		}
	}

	envelope, err := parseEnvelopeBody(msg.Body)
	if err != nil {
		return nil, from, subject, err
	}

	return envelope, from, subject, nil
}

func parseEnvelopePart(part *multipart.Part) (*model.SecureEnvelope, bool, error) {
	partData, err := io.ReadAll(part)
	if err != nil {
		return nil, false, err
	}

	partData = decodePartData(part.Header.Get("Content-Transfer-Encoding"), partData)

	if !isEnvelopePart(part) {
		return nil, false, nil
	}

	envelope, err := unmarshalEnvelope(partData)
	if err != nil {
		return nil, false, err
	}

	return envelope, true, nil
}

func parseEnvelopeBody(body io.Reader) (*model.SecureEnvelope, error) {
	partData, err := io.ReadAll(body)
	if err != nil {
		return nil, err
	}

	return unmarshalEnvelope(partData)
}

func decodePartData(encoding string, data []byte) []byte {
	if !strings.EqualFold(encoding, "base64") {
		return data
	}

	decoded, err := base64.StdEncoding.DecodeString(strings.ReplaceAll(string(data), "\r", ""))
	if err != nil {
		return data
	}

	return decoded
}

func isEnvelopePart(part *multipart.Part) bool {
	return strings.Contains(part.Header.Get("Content-Type"), "application/json") ||
		strings.Contains(part.FileName(), ".secure-envelope.json")
}

func unmarshalEnvelope(data []byte) (*model.SecureEnvelope, error) {
	var envelope model.SecureEnvelope
	if err := json.Unmarshal(data, &envelope); err != nil {
		return nil, err
	}

	return &envelope, nil
}
