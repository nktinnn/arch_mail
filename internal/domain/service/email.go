package service

type SMTPService interface {
	SendEnvelope(to string, subject string, attachmentName string, attachment []byte) error
}

type POP3Service interface {
	FetchRawMessages(limit int, deleteFromServer bool) ([][]byte, error)
}
