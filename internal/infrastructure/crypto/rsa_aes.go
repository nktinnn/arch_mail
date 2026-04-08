package crypto

import (
	"crypto"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"email_signer/internal/domain/model"
	"encoding/pem"
	"errors"
	"time"
)

type RSAAESCryptoService struct{}

func NewRSAAESCryptoService() *RSAAESCryptoService {
	return &RSAAESCryptoService{}
}

func (s *RSAAESCryptoService) CreateEnvelope(fileName string, content []byte, signerPrivateKeyPEM []byte, recipientPublicKeyPEM []byte) (*model.SecureEnvelope, error) {
	signerPrivateKey, err := parsePrivateKey(signerPrivateKeyPEM)
	if err != nil {
		return nil, err
	}

	recipientPublicKey, err := parsePublicKey(recipientPublicKeyPEM)
	if err != nil {
		return nil, err
	}

	aesKey, err := generateAESKey()
	if err != nil {
		return nil, err
	}

	nonce, ciphertext, err := encryptContent(aesKey, content)
	if err != nil {
		return nil, err
	}

	signature, err := signContent(content, signerPrivateKey)
	if err != nil {
		return nil, err
	}

	encryptedKey, err := rsa.EncryptOAEP(sha256.New(), rand.Reader, recipientPublicKey, aesKey, nil)
	if err != nil {
		return nil, err
	}

	signerPublicKeyPEM, err := encodePublicKey(&signerPrivateKey.PublicKey)
	if err != nil {
		return nil, err
	}

	return &model.SecureEnvelope{
		Version:            "1",
		FileName:           fileName,
		EncryptedKey:       encryptedKey,
		Nonce:              nonce,
		Ciphertext:         ciphertext,
		Signature:          signature,
		SignerPublicKeyPEM: signerPublicKeyPEM,
		CreatedAtUnix:      time.Now().Unix(),
	}, nil
}

func (s *RSAAESCryptoService) OpenEnvelope(envelope *model.SecureEnvelope, recipientPrivateKeyPEM []byte) ([]byte, []byte, error) {
	recipientPrivateKey, err := parsePrivateKey(recipientPrivateKeyPEM)
	if err != nil {
		return nil, nil, err
	}

	aesKey, err := rsa.DecryptOAEP(sha256.New(), rand.Reader, recipientPrivateKey, envelope.EncryptedKey, nil)
	if err != nil {
		return nil, nil, err
	}

	block, err := aes.NewCipher(aesKey)
	if err != nil {
		return nil, nil, err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, nil, err
	}

	content, err := gcm.Open(nil, envelope.Nonce, envelope.Ciphertext, nil)
	if err != nil {
		return nil, nil, err
	}

	return content, envelope.SignerPublicKeyPEM, nil
}

func (s *RSAAESCryptoService) VerifyEnvelope(envelope *model.SecureEnvelope, decryptedContent []byte) error {
	pub, err := parsePublicKey(envelope.SignerPublicKeyPEM)
	if err != nil {
		return err
	}

	hash := sha256.Sum256(decryptedContent)

	return rsa.VerifyPSS(pub, crypto.SHA256, hash[:], envelope.Signature, nil)
}

func generateAESKey() ([]byte, error) {
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		return nil, err
	}

	return key, nil
}

func encryptContent(aesKey []byte, content []byte) ([]byte, []byte, error) {
	block, err := aes.NewCipher(aesKey)
	if err != nil {
		return nil, nil, err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, nil, err
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, nil, err
	}

	ciphertext := gcm.Seal(nil, nonce, content, nil)

	return nonce, ciphertext, nil
}

func signContent(content []byte, signerPrivateKey *rsa.PrivateKey) ([]byte, error) {
	hash := sha256.Sum256(content)

	return rsa.SignPSS(rand.Reader, signerPrivateKey, crypto.SHA256, hash[:], nil)
}

func encodePublicKey(publicKey *rsa.PublicKey) ([]byte, error) {
	publicKeyDER, err := x509.MarshalPKIXPublicKey(publicKey)
	if err != nil {
		return nil, err
	}

	return pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: publicKeyDER}), nil
}

func parsePrivateKey(privateKeyPEM []byte) (*rsa.PrivateKey, error) {
	block, _ := pem.Decode(privateKeyPEM)
	if block == nil {
		return nil, errors.New("invalid private key")
	}

	if key, err := x509.ParsePKCS1PrivateKey(block.Bytes); err == nil {
		return key, nil
	}

	parsed, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, err
	}

	key, ok := parsed.(*rsa.PrivateKey)
	if !ok {
		return nil, errors.New("private key is not rsa")
	}

	return key, nil
}

func parsePublicKey(publicKeyPEM []byte) (*rsa.PublicKey, error) {
	block, _ := pem.Decode(publicKeyPEM)
	if block == nil {
		return nil, errors.New("invalid public key")
	}

	parsed, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return nil, err
	}

	key, ok := parsed.(*rsa.PublicKey)
	if !ok {
		return nil, errors.New("public key is not rsa")
	}

	return key, nil
}
