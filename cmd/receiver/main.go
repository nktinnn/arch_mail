package main

import (
	app "email_signer/internal/application/receiver"
	"email_signer/internal/config"
	cryptoimpl "email_signer/internal/infrastructure/crypto"
	emailimpl "email_signer/internal/infrastructure/email"
	httpiface "email_signer/internal/interfaces/http/receiver"
	"log"
	"net/http"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	pop3Cfg := emailimpl.POP3Config{
		Host:     config.String("POP3_HOST", "localhost"),
		Port:     config.String("POP3_PORT", "110"),
		Username: config.String("POP3_USER", "user"),
		Password: config.String("POP3_PASS", "pass"),
		UseTLS:   config.Bool("POP3_TLS", false),
	}
	pop3Svc := emailimpl.NewPOP3Service(pop3Cfg)
	cryptoSvc := cryptoimpl.NewRSAAESCryptoService()
	parser := emailimpl.NewEnvelopeParser()
	uc := app.NewUseCase(pop3Svc, cryptoSvc, parser)
	h := httpiface.NewHandler(uc)
	mux := http.NewServeMux()
	h.Register(mux)

	addr := config.String("RECEIVER_HTTP_ADDR", ":8082")
	log.Printf("receiver service listening on %s", addr)

	return http.ListenAndServe(addr, mux)
}
