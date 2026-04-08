package receiver

import (
	"email_signer/internal/domain/model"
	"email_signer/internal/domain/service"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

const (
	outputDirPerm  = 0o755
	outputFilePerm = 0o644
	statusSuffix   = ".status.json"
)

type EnvelopeParser interface {
	ExtractEnvelope(rawMessage []byte) (*model.SecureEnvelope, string, string, error)
}

type ReceiveRequest struct {
	RecipientPrivateKeyPath string `json:"recipient_private_key_path"`
	OutputDir               string `json:"output_dir"`
	Limit                   int    `json:"limit"`
	DeleteFromServer        bool   `json:"delete_from_server"`
}

type ItemResult struct {
	From     string `json:"from"`
	Subject  string `json:"subject"`
	FilePath string `json:"file_path"`
	Verified bool   `json:"verified"`
	Error    string `json:"error,omitempty"`
}

type ReceiveResponse struct {
	Processed int          `json:"processed"`
	Items     []ItemResult `json:"items"`
}

type UseCase struct {
	pop3   service.POP3Service
	crypto service.CryptoService
	parser EnvelopeParser
}

func NewUseCase(pop3 service.POP3Service, crypto service.CryptoService, parser EnvelopeParser) *UseCase {
	return &UseCase{pop3: pop3, crypto: crypto, parser: parser}
}

func (u *UseCase) Execute(req ReceiveRequest) (*ReceiveResponse, error) {
	privateKeyPEM, err := os.ReadFile(req.RecipientPrivateKeyPath)
	if err != nil {
		return nil, fmt.Errorf("read recipient private key: %w", err)
	}

	if err := os.MkdirAll(req.OutputDir, outputDirPerm); err != nil {
		return nil, fmt.Errorf("create output dir: %w", err)
	}

	rawMessages, err := u.pop3.FetchRawMessages(req.Limit, req.DeleteFromServer)
	if err != nil {
		return nil, fmt.Errorf("fetch messages: %w", err)
	}

	results := make([]ItemResult, 0, len(rawMessages))

	for _, raw := range rawMessages {
		result := u.processMessage(req.OutputDir, privateKeyPEM, raw)
		results = append(results, result)
	}

	return &ReceiveResponse{Processed: len(results), Items: results}, nil
}

func (u *UseCase) processMessage(outputDir string, privateKeyPEM []byte, raw []byte) ItemResult {
	envelope, from, subject, err := u.parser.ExtractEnvelope(raw)
	if err != nil {
		return errorResult(from, subject, "", err)
	}

	content, _, err := u.crypto.OpenEnvelope(envelope, privateKeyPEM)
	if err != nil {
		return errorResult(from, subject, "", err)
	}

	outPath := filepath.Join(outputDir, filepath.Base(envelope.FileName))
	if err := os.WriteFile(outPath, content, outputFilePerm); err != nil {
		return errorResult(from, subject, outPath, err)
	}

	verifyErr := u.crypto.VerifyEnvelope(envelope, content)
	if err := writeStatusFile(outPath, from, subject, verifyErr == nil); err != nil {
		return errorResult(from, subject, outPath, err)
	}

	if verifyErr != nil {
		return errorResult(from, subject, outPath, verifyErr)
	}

	return ItemResult{
		From:     from,
		Subject:  subject,
		FilePath: outPath,
		Verified: true,
	}
}

func writeStatusFile(outPath string, from string, subject string, verified bool) error {
	payload := map[string]any{
		"from":     from,
		"subject":  subject,
		"verified": verified,
	}

	statusData, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal status file: %w", err)
	}

	if err := os.WriteFile(outPath+statusSuffix, statusData, outputFilePerm); err != nil {
		return fmt.Errorf("write status file: %w", err)
	}

	return nil
}

func errorResult(from string, subject string, path string, err error) ItemResult {
	return ItemResult{
		From:     from,
		Subject:  subject,
		FilePath: path,
		Verified: false,
		Error:    err.Error(),
	}
}
