package middleware

import (
	"net/http"
)

type CORSMiddleware struct {
	handler GatewayHandler
}

func NewCORSMiddleware() GatewayDecorator {
	return func(handler GatewayHandler) GatewayHandler {
		t := &CORSMiddleware{
			handler: handler,
		}

		return t.handle
	}
}
func (t *CORSMiddleware) handle(w http.ResponseWriter, r *http.Request, params map[string]string) error {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Credentials", "true")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, Authorization, Accept, Origin, Cache-Control, X-CSRF-Token,  X-XSRF-Token, X-Requested-With, auth_type")
	w.Header().Set("Access-Control-Allow-Methods", "OPTIONS, GET, POST, PUT, DELETE")

	return t.handler(w, r, params)
}
