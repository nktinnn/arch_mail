package model

type SecureEnvelope struct {
	Version            string `json:"version"`
	FileName           string `json:"file_name"`
	EncryptedKey       []byte `json:"encrypted_key"`
	Nonce              []byte `json:"nonce"`
	Ciphertext         []byte `json:"ciphertext"`
	Signature          []byte `json:"signature"`
	SignerPublicKeyPEM []byte `json:"signer_public_key_pem"`
	CreatedAtUnix      int64  `json:"created_at_unix"`
}
