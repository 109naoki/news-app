package service

import (
	"bytes"
	"context"
	_ "embed"
	"fmt"
	"html/template"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ses"
	sestypes "github.com/aws/aws-sdk-go-v2/service/ses/types"
	"github.com/naoki-ito/news-app/backend/internal/model"
)

//go:embed email_template.html
var emailTemplateHTML string

type EmailSender struct {
	client    *ses.Client
	fromEmail string
}

func NewEmailSender(client *ses.Client, fromEmail string) *EmailSender {
	return &EmailSender{client: client, fromEmail: fromEmail}
}

type emailData struct {
	Date     string
	Articles []*model.Article
}

func (e *EmailSender) SendDigest(ctx context.Context, toEmail string, articles []*model.Article) error {
	tmpl, err := template.New("email").Parse(emailTemplateHTML)
	if err != nil {
		return fmt.Errorf("failed to parse email template: %w", err)
	}

	data := emailData{
		Date:     time.Now().Format("2006-01-02"),
		Articles: articles,
	}

	var body bytes.Buffer
	if err := tmpl.Execute(&body, data); err != nil {
		return fmt.Errorf("failed to execute email template: %w", err)
	}

	// Build subject with genres
	var genres []string
	for _, a := range articles {
		genres = append(genres, a.Genre)
	}
	subject := fmt.Sprintf("[News Digest] %s - %s", data.Date, strings.Join(genres, ", "))

	_, err = e.client.SendEmail(ctx, &ses.SendEmailInput{
		Source: aws.String(e.fromEmail),
		Destination: &sestypes.Destination{
			ToAddresses: []string{toEmail},
		},
		Message: &sestypes.Message{
			Subject: &sestypes.Content{
				Data:    aws.String(subject),
				Charset: aws.String("UTF-8"),
			},
			Body: &sestypes.Body{
				Html: &sestypes.Content{
					Data:    aws.String(body.String()),
					Charset: aws.String("UTF-8"),
				},
			},
		},
	})
	return err
}
