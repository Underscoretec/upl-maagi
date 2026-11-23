package email

import (
	"bytes"
	"context"
	"fmt"
	"html/template"
	"strings"

	"maagi/internal/shared/domain"
)

// MembershipNotificationEmailService sends a notification email when an existing user
// is automatically added to a new tenant via the provisioning auto-link flow.
// It does NOT send an activation code — the user is already active.
type MembershipNotificationEmailService struct {
	emailSender EmailSender
	baseURL     string
	logger      domain.Logger
}

// NewMembershipNotificationEmailService creates a new MembershipNotificationEmailService.
func NewMembershipNotificationEmailService(
	emailSender EmailSender,
	baseURL string,
	logger domain.Logger,
) *MembershipNotificationEmailService {
	return &MembershipNotificationEmailService{
		emailSender: emailSender,
		baseURL:     baseURL,
		logger:      logger,
	}
}

// SendMembershipNotification sends a localized email informing the user that they
// have been added to a new organization and can access it via the tenant switcher.
func (s *MembershipNotificationEmailService) SendMembershipNotification(
	ctx context.Context,
	email, firstName, organizationName, locale string,
) error {
	s.logger.Info("Sending membership notification email",
		domain.Field{Key: "email", Value: email},
		domain.Field{Key: "organization_name", Value: organizationName},
		domain.Field{Key: "locale", Value: locale},
	)

	loginURL := fmt.Sprintf("%s/login", strings.TrimSuffix(s.baseURL, "/"))

	templateData := struct {
		FirstName        string
		OrganizationName string
		LoginURL         string
		SupportEmail     string
	}{
		FirstName:        firstName,
		OrganizationName: organizationName,
		LoginURL:         loginURL,
		SupportEmail:     getSupportEmail(),
	}

	subject := s.getLocalizedSubject(organizationName, locale)

	htmlBody, err := s.generateHTML(templateData, locale)
	if err != nil {
		s.logger.Error("Failed to generate membership notification email HTML",
			domain.Field{Key: "email", Value: email},
			domain.Field{Key: "error", Value: err.Error()},
		)
		return fmt.Errorf("failed to generate email HTML: %w", err)
	}

	if err := s.emailSender.SendHTML(ctx, email, subject, htmlBody); err != nil {
		s.logger.Error("Failed to send membership notification email",
			domain.Field{Key: "email", Value: email},
			domain.Field{Key: "error", Value: err.Error()},
		)
		return fmt.Errorf("failed to send membership notification email: %w", err)
	}

	s.logger.Info("Successfully sent membership notification email",
		domain.Field{Key: "email", Value: email},
		domain.Field{Key: "organization_name", Value: organizationName},
	)

	return nil
}

func (s *MembershipNotificationEmailService) getLocalizedSubject(organizationName, locale string) string {
	switch locale {
	case "fr":
		return fmt.Sprintf("Vous avez ete ajoute a %s", organizationName)
	default:
		return fmt.Sprintf("You have been added to %s", organizationName)
	}
}

func (s *MembershipNotificationEmailService) generateHTML(data interface{}, locale string) (string, error) {
	var tmpl string
	switch locale {
	case "fr":
		tmpl = s.getFrenchTemplate()
	default:
		tmpl = s.getEnglishTemplate()
	}

	t, err := template.New("membership_notification").Parse(tmpl)
	if err != nil {
		return "", fmt.Errorf("failed to parse email template: %w", err)
	}

	var buf bytes.Buffer
	if err := t.Execute(&buf, data); err != nil {
		return "", fmt.Errorf("failed to execute email template: %w", err)
	}

	return buf.String(), nil
}

func (s *MembershipNotificationEmailService) getEnglishTemplate() string {
	return `
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Added to {{.OrganizationName}}</title>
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
        .info-box {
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
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <div class="logo">MAAGI</div>
            <div>Real Estate Management Platform</div>
        </div>

        <h1>You have been added to {{.OrganizationName}}</h1>

        <p>Hello {{.FirstName}},</p>

        <p>You have been added to <strong>{{.OrganizationName}}</strong> as an administrator. Since you already have an active MAAGI account, no additional activation is required.</p>

        <div class="info-box">
            <p><strong>How to access your new organization:</strong></p>
            <ol>
                <li>Log in to your existing account at the link below</li>
                <li>Use the organization switcher in the top navigation to switch to <strong>{{.OrganizationName}}</strong></li>
            </ol>
        </div>

        <div style="text-align: center;">
            <a href="{{.LoginURL}}" class="button">Log In to MAAGI</a>
        </div>

        <p>If you have any questions, please contact us at <a href="mailto:{{.SupportEmail}}">{{.SupportEmail}}</a>.</p>

        <p>Best regards,<br>
        The MAAGI Team</p>

        <div class="footer">
            <p>This email was sent because your account was added to {{.OrganizationName}}.</p>
        </div>
    </div>
</body>
</html>
`
}

func (s *MembershipNotificationEmailService) getFrenchTemplate() string {
	return `
<!DOCTYPE html>
<html lang="fr">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Ajoute a {{.OrganizationName}}</title>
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
        .info-box {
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
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <div class="logo">MAAGI</div>
            <div>Plateforme de gestion immobiliere</div>
        </div>

        <h1>Vous avez ete ajoute a {{.OrganizationName}}</h1>

        <p>Bonjour {{.FirstName}},</p>

        <p>Vous avez ete ajoute a <strong>{{.OrganizationName}}</strong> en tant qu'administrateur. Comme vous disposez deja d'un compte MAAGI actif, aucune activation supplementaire n'est requise.</p>

        <div class="info-box">
            <p><strong>Comment acceder a votre nouvelle organisation :</strong></p>
            <ol>
                <li>Connectez-vous a votre compte existant via le lien ci-dessous</li>
                <li>Utilisez le selecteur d'organisation dans la navigation superieure pour acceder a <strong>{{.OrganizationName}}</strong></li>
            </ol>
        </div>

        <div style="text-align: center;">
            <a href="{{.LoginURL}}" class="button">Se connecter a MAAGI</a>
        </div>

        <p>Si vous avez des questions, veuillez nous contacter a <a href="mailto:{{.SupportEmail}}">{{.SupportEmail}}</a>.</p>

        <p>Cordialement,<br>
        L'equipe MAAGI</p>

        <div class="footer">
            <p>Cet e-mail a ete envoye car votre compte a ete ajoute a {{.OrganizationName}}.</p>
        </div>
    </div>
</body>
</html>
`
}
