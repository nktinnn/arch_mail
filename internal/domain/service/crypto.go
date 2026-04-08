package service

import "email_signer/internal/domain/model"

type CryptoService interface {
	CreateEnvelope(fileName string, content []byte, signerPrivateKeyPEM []byte, recipientPublicKeyPEM []byte) (*model.SecureEnvelope, error)
	OpenEnvelope(envelope *model.SecureEnvelope, recipientPrivateKeyPEM []byte) ([]byte, []byte, error)
	VerifyEnvelope(envelope *model.SecureEnvelope, decryptedContent []byte) error
}
