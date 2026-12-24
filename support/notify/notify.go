package notify

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

const (
	TypeSuccess = "success"
	TypeError   = "error"
)

type Toast struct {
	Type    string `json:"type"`
	Message string `json:"message"`
}

func Success(r *web.Request, message string) { Show(r, TypeSuccess, message) }

func Error(r *web.Request, message string) { Show(r, TypeError, message) }

func Show(r *web.Request, kind, message string) {
	inertia.Flash(r, "toast", Toast{Type: kind, Message: message})
}
