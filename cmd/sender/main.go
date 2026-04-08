package main

import (
	app "email_signer/internal/application/sender"
	"email_signer/internal/config"
	cryptoimpl "email_signer/internal/infrastructure/crypto"
	emailimpl "email_signer/internal/infrastructure/email"
	httpiface "email_signer/internal/interfaces/http/sender"
	"log"
	"net/http"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	smtpCfg := emailimpl.SMTPConfig{
		Host:     config.String("SMTP_HOST", "localhost"),
		Port:     config.String("SMTP_PORT", "1025"),
		Username: config.String("SMTP_USER", ""),
		Password: config.String("SMTP_PASS", ""),
		From:     config.String("SMTP_FROM", "sender@example.com"),
	}
	cryptoSvc := cryptoimpl.NewRSAAESCryptoService()
	smtpSvc := emailimpl.NewSMTPService(smtpCfg)
	uc := app.NewUseCase(cryptoSvc, smtpSvc)
	h := httpiface.NewHandler(uc)
	mux := http.NewServeMux()
	h.Register(mux)

	addr := config.String("SENDER_HTTP_ADDR", ":8081")
	log.Printf("sender service listening on %s", addr)

	return http.ListenAndServe(addr, mux)
}
