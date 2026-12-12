package main

import (
	_ "embed"
)

//go:embed static/signup.html
var signupPage []byte

var signupTemplate = parseUITemplate("signup", signupPage)

type signupData struct {
	Email     string
	Token     string
	CSRFToken string
	Lang      string
	ReturnURL string
}
