package sender

import (
	"email_signer/internal/domain/service"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

const attachmentSuffix = ".secure-envelope.json"

type SendRequest struct {
	FilePath               string `json:"file_path"`
	SignerPrivateKeyPath   string `json:"signer_private_key_path"`
	RecipientPublicKeyPath string `json:"recipient_public_key_path"`
	To                     string `json:"to"`
	Subject                string `json:"subject"`
}

type SendResponse struct {
	AttachmentName string `json:"attachment_name"`
	EnvelopeSize   int    `json:"envelope_size"`
}

type UseCase struct {
	crypto service.CryptoService
	smtp   service.SMTPService
}

func NewUseCase(crypto service.CryptoService, smtp service.SMTPService) *UseCase {
	return &UseCase{crypto: crypto, smtp: smtp}
}

func (u *UseCase) Execute(req SendRequest) (*SendResponse, error) {
	fileContent, err := readFile(req.FilePath, "file")
	if err != nil {
		return nil, err
	}

	signerPrivateKeyPEM, err := readFile(req.SignerPrivateKeyPath, "signer private key")
	if err != nil {
		return nil, err
	}

	recipientPublicKeyPEM, err := readFile(req.RecipientPublicKeyPath, "recipient public key")
	if err != nil {
		return nil, err
	}

	envelope, err := u.crypto.CreateEnvelope(filepath.Base(req.FilePath), fileContent, signerPrivateKeyPEM, recipientPublicKeyPEM)
	if err != nil {
		return nil, fmt.Errorf("create envelope: %w", err)
	}

	envelopeJSON, err := json.Marshal(envelope)
	if err != nil {
		return nil, fmt.Errorf("marshal envelope: %w", err)
	}

	attachmentName := filepath.Base(req.FilePath) + attachmentSuffix
	if err := u.smtp.SendEnvelope(req.To, req.Subject, attachmentName, envelopeJSON); err != nil {
		return nil, fmt.Errorf("send envelope: %w", err)
	}

	return &SendResponse{AttachmentName: attachmentName, EnvelopeSize: len(envelopeJSON)}, nil
}

func readFile(path string, label string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", label, err)
	}

	return data, nil
}
