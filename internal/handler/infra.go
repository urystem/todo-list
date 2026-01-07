package handler

import (
	"time"
	"todo-list/internal/service"
)

type handler struct {
	ttl    time.Duration
	secret string
	use    service.Service
}

func NewHandler(use service.Service, secret string, ttl time.Duration) *handler {
	return &handler{
		use:    use,
		secret: secret,
		ttl:    ttl,
	}
}
