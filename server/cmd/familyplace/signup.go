package main

import (
	_ "embed"
	"html/template"
)

//go:embed static/signup.html
var signupPage []byte

var signupTemplate = template.Must(
	template.New("signup").Parse(string(signupPage)),
)

type signupData struct {
	Email     string
	Token     string
	CSRFToken string
}
