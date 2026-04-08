package main

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	out := flag.String("out", "keys", "output directory")
	name := flag.String("name", "user", "key name prefix")
	bits := flag.Int("bits", 2048, "rsa bits")

	flag.Parse()

	if err := os.MkdirAll(*out, 0o755); err != nil {
		return fmt.Errorf("create output directory: %w", err)
	}

	key, err := rsa.GenerateKey(rand.Reader, *bits)
	if err != nil {
		return fmt.Errorf("generate rsa key: %w", err)
	}

	priv := pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key)})

	pubDER, err := x509.MarshalPKIXPublicKey(&key.PublicKey)
	if err != nil {
		return fmt.Errorf("marshal public key: %w", err)
	}

	pub := pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: pubDER})
	privPath := filepath.Join(*out, fmt.Sprintf("%s_private.pem", *name))
	pubPath := filepath.Join(*out, fmt.Sprintf("%s_public.pem", *name))

	if err := os.WriteFile(privPath, priv, 0o600); err != nil {
		return fmt.Errorf("write private key: %w", err)
	}

	if err := os.WriteFile(pubPath, pub, 0o644); err != nil {
		return fmt.Errorf("write public key: %w", err)
	}

	fmt.Println(privPath)
	fmt.Println(pubPath)

	return nil
}
