package email

import (
	"bytes"
	"context"
	"crypto/tls"
	"fmt"
	"html/template"
	"net/smtp"
	"net/url"
	"strings"

	userDomain "maagi/internal/modules/user/domain"
	"maagi/internal/shared/domain"
)

// ActivationEmailService handles sending activation emails to new users
type ActivationEmailService struct {
	emailSender EmailSender
	logger      domain.Logger
	baseURL     string
}

// EmailSender interface for sending emails (can be implemented with SMTP, SendGrid, etc.)
type EmailSender interface {
	SendHTML(ctx context.Context, to, subject, htmlBody string) error
}

// NewActivationEmailService creates a new activation email service
func NewActivationEmailService(emailSender EmailSender, logger domain.Logger, baseURL string) *ActivationEmailService {
	return &ActivationEmailService{
		emailSender: emailSender,
		logger:      logger,
		baseURL:     baseURL,
	}
}

// SendActivationEmail sends an activation email with the activation code
func (s *ActivationEmailService) SendActivationEmail(ctx context.Context, email, activationCode, tenantName, firstName, lastName, locale string) error {
	s.logger.Info("Sending activation email",
		domain.Field{Key: "email", Value: email},
		domain.Field{Key: "tenant_name", Value: tenantName},
		domain.Field{Key: "first_name", Value: firstName},
		domain.Field{Key: "last_name", Value: lastName},
		domain.Field{Key: "locale", Value: locale},
	)

	// Format the activation code for display
	formattedCode := userDomain.FormatCodeForDisplay(activationCode)

	// Generate activation URL
	activationURL := fmt.Sprintf("%s/activate?email=%s&code=%s&locale=%s",
		strings.TrimSuffix(s.baseURL, "/"),
		email,
		activationCode,
		url.QueryEscape(locale))

	// Prepare template data
	templateData := struct {
		FirstName       string
		LastName        string
		TenantName      string
		ActivationCode  string
		ActivationURL   string
		SupportEmail    string
		BaseURL         string
	}{
		FirstName:      firstName,
		LastName:       lastName,
		TenantName:     tenantName,
		ActivationCode: formattedCode,
		ActivationURL:  activationURL,
		SupportEmail:   getSupportEmail(),
		BaseURL:        s.baseURL,
	}

	// Generate email content
	subject := s.getLocalizedSubject(tenantName, locale)
	htmlBody, err := s.generateActivationEmailHTML(templateData, locale)
	if err != nil {
		s.logger.Error("Failed to generate activation email HTML",
			domain.Field{Key: "email", Value: email},
			domain.Field{Key: "error", Value: err.Error()},
		)
		return fmt.Errorf("failed to generate email HTML: %w", err)
	}

	// Send the email
	if err := s.emailSender.SendHTML(ctx, email, subject, htmlBody); err != nil {
		s.logger.Error("Failed to send activation email",
			domain.Field{Key: "email", Value: email},
			domain.Field{Key: "error", Value: err.Error()},
		)
		return fmt.Errorf("failed to send activation email: %w", err)
	}

	s.logger.Info("Successfully sent activation email",
		domain.Field{Key: "email", Value: email},
		domain.Field{Key: "tenant_name", Value: tenantName},
	)

	return nil
}

// getLocalizedSubject returns the localized email subject based on the locale
func (s *ActivationEmailService) getLocalizedSubject(tenantName, locale string) string {
	switch locale {
	case "fr":
		return fmt.Sprintf("Bienvenue dans %s - Activez votre compte", tenantName)
	default:
		return fmt.Sprintf("Welcome to %s - Activate Your Account", tenantName)
	}
}

// generateActivationEmailHTML generates the HTML content for the activation email
func (s *ActivationEmailService) generateActivationEmailHTML(data interface{}, locale string) (string, error) {
	var tmpl string
	switch locale {
	case "fr":
		tmpl = s.getFrenchTemplate()
	default:
		tmpl = s.getEnglishTemplate()
	}

	// Parse and execute the template with custom functions
	t, err := template.New("activation").Funcs(template.FuncMap{
		"lower": strings.ToLower,
	}).Parse(tmpl)
	if err != nil {
		return "", fmt.Errorf("failed to parse email template: %w", err)
	}

	var buf bytes.Buffer
	if err := t.Execute(&buf, data); err != nil {
		return "", fmt.Errorf("failed to execute email template: %w", err)
	}

	return buf.String(), nil
}

// getEnglishTemplate returns the English version of the activation email template
func (s *ActivationEmailService) getEnglishTemplate() string {
	return `
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Account Activation - {{.TenantName}}</title>
    <style>
        body {
            font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, Helvetica, Arial, sans-serif;
            line-height: 1.6;
            color: #333;
            max-width: 600px;
            margin: 0 auto;
            padding: 20px;
            background-color: #f8f9fa;
        }
        .container {
            background: white;
            padding: 40px;
            border-radius: 8px;
            box-shadow: 0 2px 4px rgba(0,0,0,0.1);
        }
        .header {
            text-align: center;
            border-bottom: 2px solid #e9ecef;
            padding-bottom: 20px;
            margin-bottom: 30px;
        }
        .logo {
            font-size: 28px;
            font-weight: bold;
            color: #2563eb;
            margin-bottom: 10px;
        }
        h1 {
            color: #1f2937;
            margin-bottom: 20px;
        }
        .activation-code {
            background: #f8f9fa;
            border: 2px dashed #6b7280;
            padding: 20px;
            text-align: center;
            margin: 30px 0;
            border-radius: 8px;
        }
        .code {
            font-size: 32px;
            font-weight: bold;
            color: #2563eb;
            font-family: 'Courier New', monospace;
            letter-spacing: 2px;
        }
        .button {
            display: inline-block;
            background: #2563eb;
            color: white !important;
            padding: 14px 28px;
            text-decoration: none;
            border-radius: 6px;
            font-weight: 600;
            text-align: center;
            margin: 20px 0;
        }
        .instructions {
            background: #eff6ff;
            border-left: 4px solid #2563eb;
            padding: 20px;
            margin: 20px 0;
        }
        .footer {
            margin-top: 40px;
            padding-top: 20px;
            border-top: 1px solid #e9ecef;
            font-size: 14px;
            color: #6b7280;
            text-align: center;
        }
        .security-note {
            background: #fef3c7;
            border: 1px solid #f59e0b;
            padding: 15px;
            border-radius: 6px;
            margin: 20px 0;
            font-size: 14px;
        }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <div class="logo">MAAGI</div>
            <div>Real Estate Management Platform</div>
        </div>

        <h1>Welcome to {{.TenantName}}!</h1>

        <p>Hello {{.FirstName}} {{.LastName}},</p>

        <p>Your account has been created successfully! To get started with your real estate management platform, please activate your account using the activation code below.</p>

        <div class="activation-code">
            <p><strong>Your Activation Code:</strong></p>
            <div class="code">{{.ActivationCode}}</div>
        </div>

        <div style="text-align: center;">
            <a href="{{.ActivationURL}}" class="button">Activate Your Account</a>
        </div>

        <div class="instructions">
            <h3>Activation Instructions:</h3>
            <ol>
                <li>Click the "Activate Your Account" button above, or visit the activation page manually</li>
                <li>Enter your email address: <strong>{{.FirstName | lower}}@{{.TenantName | lower}}.com</strong></li>
                <li>Enter the activation code: <strong>{{.ActivationCode}}</strong></li>
                <li>Create a secure password for your account</li>
                <li>Start managing your real estate portfolio!</li>
            </ol>
        </div>

        <div class="security-note">
            <strong>🔒 Security Note:</strong> This activation code will expire in 24 hours. If you don't activate your account within this time, please contact your system administrator for a new activation code.
        </div>

        <p>If you didn't expect this email or have any questions, please contact us at <a href="mailto:{{.SupportEmail}}">{{.SupportEmail}}</a>.</p>

        <p>Best regards,<br>
        The MAAGI Team</p>

        <div class="footer">
            <p>This email was sent to activate your account for {{.TenantName}}.</p>
            <p>If you're having trouble with the activation button above, copy and paste the following URL into your web browser:</p>
            <p style="word-break: break-all; color: #6b7280;">{{.ActivationURL}}</p>
        </div>
    </div>
</body>
</html>
`
}

// getFrenchTemplate returns the French version of the activation email template
func (s *ActivationEmailService) getFrenchTemplate() string {
	return `
<!DOCTYPE html>
<html lang="fr">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Activation de compte - {{.TenantName}}</title>
    <style>
        body {
            font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, Helvetica, Arial, sans-serif;
            line-height: 1.6;
            color: #333;
            max-width: 600px;
            margin: 0 auto;
            padding: 20px;
            background-color: #f8f9fa;
        }
        .container {
            background: white;
            padding: 40px;
            border-radius: 8px;
            box-shadow: 0 2px 4px rgba(0,0,0,0.1);
        }
        .header {
            text-align: center;
            border-bottom: 2px solid #e9ecef;
            padding-bottom: 20px;
            margin-bottom: 30px;
        }
        .logo {
            font-size: 28px;
            font-weight: bold;
            color: #2563eb;
            margin-bottom: 10px;
        }
        h1 {
            color: #1f2937;
            margin-bottom: 20px;
        }
        .activation-code {
            background: #f8f9fa;
            border: 2px dashed #6b7280;
            padding: 20px;
            text-align: center;
            margin: 30px 0;
            border-radius: 8px;
        }
        .code {
            font-size: 32px;
            font-weight: bold;
            color: #2563eb;
            font-family: 'Courier New', monospace;
            letter-spacing: 2px;
        }
        .button {
            display: inline-block;
            background: #2563eb;
            color: white !important;
            padding: 14px 28px;
            text-decoration: none;
            border-radius: 6px;
            font-weight: 600;
            text-align: center;
            margin: 20px 0;
        }
        .instructions {
            background: #eff6ff;
            border-left: 4px solid #2563eb;
            padding: 20px;
            margin: 20px 0;
        }
        .footer {
            margin-top: 40px;
            padding-top: 20px;
            border-top: 1px solid #e9ecef;
            font-size: 14px;
            color: #6b7280;
            text-align: center;
        }
        .security-note {
            background: #fef3c7;
            border: 1px solid #f59e0b;
            padding: 15px;
            border-radius: 6px;
            margin: 20px 0;
            font-size: 14px;
        }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <div class="logo">MAAGI</div>
            <div>Plateforme de gestion immobilière</div>
        </div>

        <h1>Bienvenue dans {{.TenantName}} !</h1>

        <p>Bonjour {{.FirstName}} {{.LastName}},</p>

        <p>Votre compte a été créé avec succès ! Pour commencer à utiliser votre plateforme de gestion immobilière, veuillez activer votre compte en utilisant le code d'activation ci-dessous.</p>

        <div class="activation-code">
            <p><strong>Votre code d'activation :</strong></p>
            <div class="code">{{.ActivationCode}}</div>
        </div>

        <div style="text-align: center;">
            <a href="{{.ActivationURL}}" class="button">Activer votre compte</a>
        </div>

        <div class="instructions">
            <h3>Instructions d'activation :</h3>
            <ol>
                <li>Cliquez sur le bouton "Activer votre compte" ci-dessus, ou visitez la page d'activation manuellement</li>
                <li>Saisissez votre adresse e-mail : <strong>{{.FirstName | lower}}@{{.TenantName | lower}}.com</strong></li>
                <li>Saisissez le code d'activation : <strong>{{.ActivationCode}}</strong></li>
                <li>Créez un mot de passe sécurisé pour votre compte</li>
                <li>Commencez à gérer votre portefeuille immobilier !</li>
            </ol>
        </div>

        <div class="security-note">
            <strong>🔒 Note de sécurité :</strong> Ce code d'activation expirera dans 24 heures. Si vous n'activez pas votre compte dans ce délai, veuillez contacter votre administrateur système pour obtenir un nouveau code d'activation.
        </div>

        <p>Si vous ne vous attendiez pas à recevoir cet e-mail ou si vous avez des questions, veuillez nous contacter à <a href="mailto:{{.SupportEmail}}">{{.SupportEmail}}</a>.</p>

        <p>Cordialement,<br>
        L'équipe MAAGI</p>

        <div class="footer">
            <p>Cet e-mail a été envoyé pour activer votre compte pour {{.TenantName}}.</p>
            <p>Si vous rencontrez des problèmes avec le bouton d'activation ci-dessus, copiez et collez l'URL suivante dans votre navigateur web :</p>
            <p style="word-break: break-all; color: #6b7280;">{{.ActivationURL}}</p>
        </div>
    </div>
</body>
</html>
`
}

// MockEmailSender is a mock implementation for development and testing
type MockEmailSender struct {
	logger domain.Logger
}

// NewMockEmailSender creates a new mock email sender
func NewMockEmailSender(logger domain.Logger) *MockEmailSender {
	return &MockEmailSender{
		logger: logger,
	}
}

// SendHTML logs the email instead of actually sending it (for development)
func (m *MockEmailSender) SendHTML(ctx context.Context, to, subject, htmlBody string) error {
	m.logger.Info("Mock email sent",
		domain.Field{Key: "to", Value: to},
		domain.Field{Key: "subject", Value: subject},
		domain.Field{Key: "body_length", Value: len(htmlBody)},
	)

	// In development, you can also write to a file or print to console
	fmt.Printf("\n=== ACTIVATION EMAIL ===\n")
	fmt.Printf("To: %s\n", to)
	fmt.Printf("Subject: %s\n", subject)
	fmt.Printf("Body Length: %d characters\n", len(htmlBody))
	fmt.Printf("========================\n\n")

	return nil
}

// SMTPEmailSender is a production SMTP implementation
type SMTPEmailSender struct {
	host     string
	port     int
	username string
	password string
	from     string
	useTLS   bool
	logger   domain.Logger
}

// NewSMTPEmailSender creates a new SMTP email sender
func NewSMTPEmailSender(host string, port int, username, password, from string, useTLS bool, logger domain.Logger) *SMTPEmailSender {
	return &SMTPEmailSender{
		host:     host,
		port:     port,
		username: username,
		password: password,
		from:     from,
		useTLS:   useTLS,
		logger:   logger,
	}
}

// SendHTML sends an HTML email via SMTP
func (s *SMTPEmailSender) SendHTML(ctx context.Context, to, subject, htmlBody string) error {
	s.logger.Info("Sending SMTP email",
		domain.Field{Key: "to", Value: to},
		domain.Field{Key: "subject", Value: subject},
		domain.Field{Key: "from", Value: s.from},
		domain.Field{Key: "host", Value: s.host},
		domain.Field{Key: "port", Value: s.port},
		domain.Field{Key: "tls", Value: s.useTLS},
	)

	// Create message
	headers := map[string]string{
		"From":         s.from,
		"To":           to,
		"Subject":      subject,
		"Content-Type": "text/html; charset=UTF-8",
	}

	message := ""
	for k, v := range headers {
		message += fmt.Sprintf("%s: %s\r\n", k, v)
	}
	message += "\r\n" + htmlBody

	// Setup authentication (if credentials provided)
	var auth smtp.Auth
	if s.username != "" && s.password != "" {
		auth = smtp.PlainAuth("", s.username, s.password, s.host)
	}

	// Send the email
	addr := fmt.Sprintf("%s:%d", s.host, s.port)

	if s.useTLS {
		// For secure SMTP (like Gmail)
		tlsConfig := &tls.Config{
			InsecureSkipVerify: false,
			ServerName:         s.host,
		}

		conn, err := tls.Dial("tcp", addr, tlsConfig)
		if err != nil {
			s.logger.Error("Failed to establish TLS connection",
				domain.Field{Key: "error", Value: err.Error()},
				domain.Field{Key: "host", Value: s.host},
			)
			return fmt.Errorf("failed to connect to SMTP server: %w", err)
		}
		defer conn.Close()

		client, err := smtp.NewClient(conn, s.host)
		if err != nil {
			return fmt.Errorf("failed to create SMTP client: %w", err)
		}
		defer client.Quit()

		if auth != nil {
			if err := client.Auth(auth); err != nil {
				return fmt.Errorf("SMTP authentication failed: %w", err)
			}
		}

		if err := client.Mail(s.from); err != nil {
			return fmt.Errorf("failed to set sender: %w", err)
		}

		if err := client.Rcpt(to); err != nil {
			return fmt.Errorf("failed to set recipient: %w", err)
		}

		w, err := client.Data()
		if err != nil {
			return fmt.Errorf("failed to start data transmission: %w", err)
		}

		_, err = w.Write([]byte(message))
		if err != nil {
			return fmt.Errorf("failed to write message: %w", err)
		}

		err = w.Close()
		if err != nil {
			return fmt.Errorf("failed to close data writer: %w", err)
		}
	} else {
		// For simple SMTP (like MailHog)
		err := smtp.SendMail(addr, auth, s.from, []string{to}, []byte(message))
		if err != nil {
			s.logger.Error("Failed to send email via SMTP",
				domain.Field{Key: "error", Value: err.Error()},
				domain.Field{Key: "to", Value: to},
			)
			return fmt.Errorf("failed to send email: %w", err)
		}
	}

	s.logger.Info("Successfully sent SMTP email",
		domain.Field{Key: "to", Value: to},
		domain.Field{Key: "subject", Value: subject},
	)

	return nil
}