package error

import (
	"errors"
)

var (
	ErrInternalServer              = errors.New("internal server error")
	FailedToAcknowledgeMessage     = "failed to acknowledge message"
	FailedToUnmarshal              = "failed to unmarshal"
	FailedToDecodeToken            = "failed to decode token"
	FailedToConvertMongoDBObjectID = "failed to convert mongodb object id"
	ProductNotFound                = "product not found"
	PanicWhileProcessingMessage    = "panic while processing message"
)
