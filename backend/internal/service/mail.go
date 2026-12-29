package service

import (
	"bytes"
	_ "embed"
	"fmt"
	"html/template"
	"strings"
	"time"

	"github.com/kyxie/mynu/auth"
)

type emailContent struct {
	Subject, Title, Intro, Code, URL, Action, Note string
}

//go:embed email.html
var emailHTML string

var emailTemplate = template.Must(template.New("email").Parse(emailHTML))

func (s *Service) sendEmail(to string, content emailContent) error {
	var html bytes.Buffer
	if err := emailTemplate.Execute(&html, content); err != nil {
		return err
	}
	sections := []string{content.Title, content.Intro}
	if content.Code != "" {
		sections = append(sections, content.Code)
	}
	if content.URL != "" {
		sections = append(sections, content.Action+"\n"+content.URL)
	}
	sections = append(sections, content.Note)
	return s.sendMail(to, auth.Email{Subject: content.Subject, Text: strings.Join(sections, "\n\n") + "\n", HTML: html.String()})
}

func (s *Service) SendLoginCode(to, code string, lifetime time.Duration) error {
	return s.sendEmail(to, emailContent{
		Subject: "Your Mynu login code",
		Title:   "Your login code",
		Intro:   "Enter this code in Mynu to log in.",
		Code:    code,
		Note:    fmt.Sprintf("This code expires in %d minutes. If you didn’t request it, you can ignore this email.", int(lifetime.Minutes())),
	})
}
