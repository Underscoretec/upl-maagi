package email

import (
	"fmt"
	"html/template"
	"strings"

	"maagi/internal/shared/domain"
)

// LoadTemplate loads an email template
func (s *EmailService) LoadTemplate(templateID, templateContent string) error {
	tmpl, err := template.New(templateID).Parse(templateContent)
	if err != nil {
		return fmt.Errorf("failed to parse template %s: %w", templateID, err)
	}

	s.templates[templateID] = tmpl

	if s.logger != nil {
		s.logger.Info("Email template loaded",
			domain.Field{Key: "template_id", Value: templateID})
	}

	return nil
}

// LoadTemplatesFromMap loads multiple templates from a map
func (s *EmailService) LoadTemplatesFromMap(templates map[string]string) error {
	for templateID, content := range templates {
		if err := s.LoadTemplate(templateID, content); err != nil {
			return err
		}
	}
	return nil
}

// LoadEmbeddedTemplates loads email templates from embedded HTML files.
// Templates are organized as templates/{name}/{lang}.html and loaded with IDs
// matching the convention used by SendLocalizedTemplatedEmail:
//   - Bilingual: "magic_link_en", "magic_link_fr"
//   - Generic:   "welcome" (en.html only, loaded without suffix)
func (s *EmailService) LoadEmbeddedTemplates() error {
	entries, err := templateFS.ReadDir("templates")
	if err != nil {
		return fmt.Errorf("failed to read embedded templates directory: %w", err)
	}

	loaded := 0
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		templateName := entry.Name() // e.g. "magic_link"

		langFiles, err := templateFS.ReadDir("templates/" + templateName)
		if err != nil {
			return fmt.Errorf("failed to read template directory %s: %w", templateName, err)
		}

		for _, langFile := range langFiles {
			if langFile.IsDir() || !strings.HasSuffix(langFile.Name(), ".html") {
				continue
			}
			lang := strings.TrimSuffix(langFile.Name(), ".html") // "en" or "fr"

			content, err := templateFS.ReadFile(
				fmt.Sprintf("templates/%s/%s", templateName, langFile.Name()),
			)
			if err != nil {
				return fmt.Errorf("failed to read template %s/%s: %w", templateName, langFile.Name(), err)
			}

			// Determine template ID:
			// - If both en.html and fr.html exist → "magic_link_en", "magic_link_fr"
			// - If only en.html exists → load as both "welcome_en" AND "welcome" (backward compat)
			templateID := templateName + "_" + lang

			tmpl, err := template.New(templateID).Parse(string(content))
			if err != nil {
				return fmt.Errorf("failed to parse template %s: %w", templateID, err)
			}
			s.templates[templateID] = tmpl
			loaded++

			// Also register the English version under the bare name (e.g. "welcome")
			// for backward compatibility with callers that don't use SendLocalizedTemplatedEmail.
			if lang == "en" {
				bareTmpl, _ := template.New(templateName).Parse(string(content))
				s.templates[templateName] = bareTmpl
				loaded++
			}
		}
	}

	if s.logger != nil {
		s.logger.Info("Loaded embedded email templates",
			domain.Field{Key: "count", Value: loaded})
	}

	return nil
}

// Default email templates
// Deprecated: Use LoadEmbeddedTemplates() instead. This method is kept as a fallback
// during the migration period and will be removed in a future release.
func (s *EmailService) LoadDefaultTemplates() error {
	defaultTemplates := map[string]string{
		"welcome": `
<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <title>Welcome to MAAGI</title>
</head>
<body>
    <div style="font-family: Arial, sans-serif; max-width: 600px; margin: 0 auto;">
        <h1 style="color: #2c3e50;">Welcome to MAAGI!</h1>
        <p>Hello {{.UserName}},</p>
        <p>Welcome to MAAGI Real Estate Management System. Your account has been successfully created.</p>
        <div style="background-color: #f8f9fa; padding: 20px; border-radius: 5px; margin: 20px 0;">
            <h3>Account Details:</h3>
            <ul>
                <li><strong>Email:</strong> {{.Email}}</li>
                <li><strong>Role:</strong> {{.Role}}</li>
                <li><strong>Agency:</strong> {{.AgencyName}}</li>
            </ul>
        </div>
        <p>You can now log in to your account and start managing your properties.</p>
        <a href="{{.LoginURL}}" style="background-color: #007bff; color: white; padding: 10px 20px; text-decoration: none; border-radius: 5px; display: inline-block;">Login to Your Account</a>
        <p style="margin-top: 30px;">Best regards,<br>MAAGI Team</p>
    </div>
</body>
</html>`,

		"property_alert": `
<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <title>Property Alert</title>
</head>
<body>
    <div style="font-family: Arial, sans-serif; max-width: 600px; margin: 0 auto;">
        <h1 style="color: #2c3e50;">Property Alert</h1>
        <p>Hello {{.UserName}},</p>
        <p>{{.AlertMessage}}</p>
        <div style="background-color: #f8f9fa; padding: 20px; border-radius: 5px; margin: 20px 0;">
            <h3>Property Details:</h3>
            <ul>
                <li><strong>Title:</strong> {{.PropertyTitle}}</li>
                <li><strong>Location:</strong> {{.PropertyLocation}}</li>
                <li><strong>Type:</strong> {{.PropertyType}}</li>
                <li><strong>Status:</strong> {{.PropertyStatus}}</li>
            </ul>
        </div>
        <a href="{{.PropertyURL}}" style="background-color: #007bff; color: white; padding: 10px 20px; text-decoration: none; border-radius: 5px; display: inline-block;">View Property</a>
        <p style="margin-top: 30px;">Best regards,<br>MAAGI Team</p>
    </div>
</body>
</html>`,

		"viewing_reminder": `
<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <title>Property Viewing Reminder</title>
</head>
<body>
    <div style="font-family: Arial, sans-serif; max-width: 600px; margin: 0 auto;">
        <h1 style="color: #2c3e50;">Property Viewing Reminder</h1>
        <p>Hello {{.UserName}},</p>
        <p>This is a reminder about your upcoming property viewing.</p>
        <div style="background-color: #fff3cd; padding: 20px; border-radius: 5px; margin: 20px 0; border-left: 4px solid #ffc107;">
            <h3>Viewing Details:</h3>
            <ul>
                <li><strong>Property:</strong> {{.PropertyTitle}}</li>
                <li><strong>Date:</strong> {{.ViewingDate}}</li>
                <li><strong>Time:</strong> {{.ViewingTime}}</li>
                <li><strong>Location:</strong> {{.PropertyLocation}}</li>
                <li><strong>Agent:</strong> {{.AgentName}}</li>
            </ul>
        </div>
        <p>Please make sure to arrive on time. If you need to reschedule or cancel, please contact us as soon as possible.</p>
        <a href="{{.ViewingURL}}" style="background-color: #28a745; color: white; padding: 10px 20px; text-decoration: none; border-radius: 5px; display: inline-block;">View Details</a>
        <p style="margin-top: 30px;">Best regards,<br>MAAGI Team</p>
    </div>
</body>
</html>`,

		"welcome_fr": `
<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <title>Bienvenue chez MAAGI</title>
</head>
<body>
    <div style="font-family: Arial, sans-serif; max-width: 600px; margin: 0 auto;">
        <h1 style="color: #2c3e50;">Bienvenue chez MAAGI !</h1>
        <p>Bonjour {{.UserName}},</p>
        <p>Bienvenue sur le système de gestion immobilière MAAGI. Votre compte a été créé avec succès.</p>
        <div style="background-color: #f8f9fa; padding: 20px; border-radius: 5px; margin: 20px 0;">
            <h3>Détails du compte :</h3>
            <ul>
                <li><strong>Courriel :</strong> {{.Email}}</li>
                <li><strong>Rôle :</strong> {{.Role}}</li>
                <li><strong>Agence :</strong> {{.AgencyName}}</li>
            </ul>
        </div>
        <p>Vous pouvez maintenant vous connecter à votre compte et commencer à gérer vos biens.</p>
        <a href="{{.LoginURL}}" style="background-color: #007bff; color: white; padding: 10px 20px; text-decoration: none; border-radius: 5px; display: inline-block;">Se connecter</a>
        <p style="margin-top: 30px;">Cordialement,<br>L'équipe MAAGI</p>
    </div>
</body>
</html>`,

		"property_alert_fr": `
<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <title>Alerte Immobilière</title>
</head>
<body>
    <div style="font-family: Arial, sans-serif; max-width: 600px; margin: 0 auto;">
        <h1 style="color: #2c3e50;">Alerte Immobilière</h1>
        <p>Bonjour {{.UserName}},</p>
        <p>{{.AlertMessage}}</p>
        <div style="background-color: #f8f9fa; padding: 20px; border-radius: 5px; margin: 20px 0;">
            <h3>Détails du bien :</h3>
            <ul>
                <li><strong>Titre :</strong> {{.PropertyTitle}}</li>
                <li><strong>Emplacement :</strong> {{.PropertyLocation}}</li>
                <li><strong>Type :</strong> {{.PropertyType}}</li>
                <li><strong>Statut :</strong> {{.PropertyStatus}}</li>
            </ul>
        </div>
        <a href="{{.PropertyURL}}" style="background-color: #007bff; color: white; padding: 10px 20px; text-decoration: none; border-radius: 5px; display: inline-block;">Voir le bien</a>
        <p style="margin-top: 30px;">Cordialement,<br>L'équipe MAAGI</p>
    </div>
</body>
</html>`,

		"viewing_reminder_fr": `
<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <title>Rappel de Visite Immobilière</title>
</head>
<body>
    <div style="font-family: Arial, sans-serif; max-width: 600px; margin: 0 auto;">
        <h1 style="color: #2c3e50;">Rappel de Visite</h1>
        <p>Bonjour {{.UserName}},</p>
        <p>Ceci est un rappel concernant votre prochaine visite de bien immobilier.</p>
        <div style="background-color: #fff3cd; padding: 20px; border-radius: 5px; margin: 20px 0; border-left: 4px solid #ffc107;">
            <h3>Détails de la visite :</h3>
            <ul>
                <li><strong>Bien :</strong> {{.PropertyTitle}}</li>
                <li><strong>Date :</strong> {{.ViewingDate}}</li>
                <li><strong>Heure :</strong> {{.ViewingTime}}</li>
                <li><strong>Lieu :</strong> {{.PropertyLocation}}</li>
                <li><strong>Agent :</strong> {{.AgentName}}</li>
            </ul>
        </div>
        <p>Veuillez vous assurer d'arriver à l'heure. Si vous devez reporter ou annuler, veuillez nous contacter dès que possible.</p>
        <a href="{{.ViewingURL}}" style="background-color: #28a745; color: white; padding: 10px 20px; text-decoration: none; border-radius: 5px; display: inline-block;">Voir les détails</a>
        <p style="margin-top: 30px;">Cordialement,<br>L'équipe MAAGI</p>
    </div>
</body>
</html>`,

		"registration_activation_en": `
<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <title>Welcome to MAAGI - Activate Your Account</title>
</head>
<body>
    <div style="font-family: Arial, sans-serif; max-width: 600px; margin: 0 auto; padding: 20px;">
        <div style="text-align: center; margin-bottom: 30px;">
            <h1 style="color: #007bff; margin-bottom: 10px;">Welcome to MAAGI!</h1>
            <p style="color: #6c757d; font-size: 16px;">Real Estate Management System</p>
        </div>

        <p style="font-size: 16px;">Hello {{.FirstName}} {{.LastName}},</p>

        <p style="font-size: 16px; line-height: 1.6;">
            Thank you for registering with MAAGI! We're excited to have <strong>{{.OrganizationName}}</strong> join our platform.
        </p>

        <p style="font-size: 16px; line-height: 1.6;">
            To complete your registration and activate your account, please click the button below:
        </p>

        <div style="text-align: center; margin: 30px 0;">
            <a href="{{.ActivationURL}}" style="background-color: #007bff; color: white; padding: 15px 40px; text-decoration: none; border-radius: 5px; display: inline-block; font-size: 16px; font-weight: bold;">Activate Your Account</a>
        </div>

        <p style="font-size: 14px; color: #6c757d; line-height: 1.6;">
            Or copy and paste this link into your browser:<br>
            <a href="{{.ActivationURL}}" style="color: #007bff; word-break: break-all;">{{.ActivationURL}}</a>
        </p>

        <div style="background-color: #f8f9fa; padding: 20px; border-radius: 5px; margin: 30px 0;">
            <h3 style="color: #2c3e50; margin-top: 0;">Your Account Details:</h3>
            <ul style="list-style: none; padding: 0;">
                <li style="margin-bottom: 10px;"><strong>Organization:</strong> {{.OrganizationName}}</li>
                <li style="margin-bottom: 10px;"><strong>Email:</strong> {{.Email}}</li>
                <li style="margin-bottom: 10px;"><strong>Plan:</strong> {{.PlanType}}</li>
                <li style="margin-bottom: 10px;"><strong>Activation Code:</strong> <code style="background-color: #e9ecef; padding: 3px 6px; border-radius: 3px;">{{.ActivationCode}}</code></li>
            </ul>
        </div>

        <div style="background-color: #fff3cd; padding: 15px; border-left: 4px solid #ffc107; margin: 20px 0;">
            <p style="margin: 0; font-size: 14px;">
                <strong>⏰ Important:</strong> This activation link will expire in <strong>24 hours</strong>. Please activate your account as soon as possible.
            </p>
        </div>

        <p style="font-size: 14px; color: #6c757d; line-height: 1.6;">
            If you didn't create this account, you can safely ignore this email.
        </p>

        <div style="margin-top: 40px; padding-top: 20px; border-top: 1px solid #dee2e6;">
            <p style="font-size: 14px; color: #6c757d;">
                Best regards,<br>
                <strong>The MAAGI Team</strong>
            </p>
            <p style="font-size: 12px; color: #adb5bd;">
                This is an automated message. Please do not reply to this email.
            </p>
        </div>
    </div>
</body>
</html>`,

		"registration_activation_fr": `
<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <title>Bienvenue chez MAAGI - Activez votre compte</title>
</head>
<body>
    <div style="font-family: Arial, sans-serif; max-width: 600px; margin: 0 auto; padding: 20px;">
        <div style="text-align: center; margin-bottom: 30px;">
            <h1 style="color: #007bff; margin-bottom: 10px;">Bienvenue chez MAAGI !</h1>
            <p style="color: #6c757d; font-size: 16px;">Système de gestion immobilière</p>
        </div>

        <p style="font-size: 16px;">Bonjour {{.FirstName}} {{.LastName}},</p>

        <p style="font-size: 16px; line-height: 1.6;">
            Merci de vous être inscrit chez MAAGI ! Nous sommes ravis d'accueillir <strong>{{.OrganizationName}}</strong> sur notre plateforme.
        </p>

        <p style="font-size: 16px; line-height: 1.6;">
            Pour compléter votre inscription et activer votre compte, veuillez cliquer sur le bouton ci-dessous :
        </p>

        <div style="text-align: center; margin: 30px 0;">
            <a href="{{.ActivationURL}}" style="background-color: #007bff; color: white; padding: 15px 40px; text-decoration: none; border-radius: 5px; display: inline-block; font-size: 16px; font-weight: bold;">Activer votre compte</a>
        </div>

        <p style="font-size: 14px; color: #6c757d; line-height: 1.6;">
            Ou copiez et collez ce lien dans votre navigateur :<br>
            <a href="{{.ActivationURL}}" style="color: #007bff; word-break: break-all;">{{.ActivationURL}}</a>
        </p>

        <div style="background-color: #f8f9fa; padding: 20px; border-radius: 5px; margin: 30px 0;">
            <h3 style="color: #2c3e50; margin-top: 0;">Détails de votre compte :</h3>
            <ul style="list-style: none; padding: 0;">
                <li style="margin-bottom: 10px;"><strong>Organisation :</strong> {{.OrganizationName}}</li>
                <li style="margin-bottom: 10px;"><strong>Courriel :</strong> {{.Email}}</li>
                <li style="margin-bottom: 10px;"><strong>Forfait :</strong> {{.PlanType}}</li>
                <li style="margin-bottom: 10px;"><strong>Code d'activation :</strong> <code style="background-color: #e9ecef; padding: 3px 6px; border-radius: 3px;">{{.ActivationCode}}</code></li>
            </ul>
        </div>

        <div style="background-color: #fff3cd; padding: 15px; border-left: 4px solid #ffc107; margin: 20px 0;">
            <p style="margin: 0; font-size: 14px;">
                <strong>⏰ Important :</strong> Ce lien d'activation expirera dans <strong>24 heures</strong>. Veuillez activer votre compte dès que possible.
            </p>
        </div>

        <p style="font-size: 14px; color: #6c757d; line-height: 1.6;">
            Si vous n'avez pas créé ce compte, vous pouvez ignorer cet e-mail en toute sécurité.
        </p>

        <div style="margin-top: 40px; padding-top: 20px; border-top: 1px solid #dee2e6;">
            <p style="font-size: 14px; color: #6c757d;">
                Cordialement,<br>
                <strong>L'équipe MAAGI</strong>
            </p>
            <p style="font-size: 12px; color: #adb5bd;">
                Ceci est un message automatique. Veuillez ne pas répondre à cet e-mail.
            </p>
        </div>
    </div>
</body>
</html>`,

		"magic_link_en": `
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Your Magic Link - MAAGI</title>
</head>
<body style="font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, Helvetica, Arial, sans-serif; line-height: 1.6; color: #333; max-width: 600px; margin: 0 auto; padding: 20px; background-color: #f8f9fa;">
    <div style="background: white; padding: 40px; border-radius: 8px; box-shadow: 0 2px 4px rgba(0,0,0,0.1);">
        <div style="text-align: center; border-bottom: 2px solid #e9ecef; padding-bottom: 20px; margin-bottom: 30px;">
            <div style="font-size: 32px; font-weight: bold; color: #2563eb; margin-bottom: 10px;">MAAGI</div>
            <div>Real Estate Management Platform</div>
        </div>

        <h1 style="color: #1f2937; margin-bottom: 20px; font-size: 24px;">Your Secure Access Link</h1>

        <p>Hello,</p>

        <p>You requested a magic link to sign in to your MAAGI account. Click the button below to access your account securely:</p>

        <div style="background: linear-gradient(135deg, #667eea 0%, #764ba2 100%); padding: 30px; text-align: center; border-radius: 8px; margin: 30px 0;">
            <a href="{{.MagicLinkURL}}" style="display: inline-block; background: white; color: #667eea; padding: 16px 40px; text-decoration: none; border-radius: 6px; font-weight: 600; font-size: 16px; box-shadow: 0 4px 6px rgba(0,0,0,0.1);">Access My Account</a>
        </div>

        <div style="background: #fff3cd; border-left: 4px solid #ffc107; padding: 15px 20px; margin: 20px 0; border-radius: 4px;">
            <strong style="color: #856404;">⏰ Time Sensitive:</strong> This magic link will expire at <strong>{{.ExpiresAt}}</strong> ({{.ExpiresIn}} from now). Please use it as soon as possible.
        </div>

        <div style="background: #f8f9fa; padding: 20px; border-radius: 6px; margin: 20px 0;">
            <h3 style="margin-top: 0; color: #1f2937;">How to Use Your Magic Link:</h3>
            <ol style="margin: 10px 0; padding-left: 20px;">
                <li style="margin: 8px 0;">Click the "Access My Account" button above</li>
                <li style="margin: 8px 0;">You'll be automatically signed in to your account</li>
                <li style="margin: 8px 0;">Start managing your real estate portfolio right away</li>
            </ol>
        </div>

        <div style="background: #e7f3ff; border-left: 4px solid #2563eb; padding: 15px 20px; margin: 20px 0; border-radius: 4px; font-size: 14px;">
            <strong>🔒 Security Information:</strong>
            <ul style="margin: 10px 0; padding-left: 20px;">
                <li>This link can only be used once</li>
                <li>The link is tied to your account and cannot be transferred</li>
                <li>Never share this link with anyone</li>
                <li>If you didn't request this link, please ignore this email</li>
            </ul>
        </div>

        <div style="background: #f8f9fa; padding: 15px; border-radius: 6px; margin: 20px 0; word-break: break-all; font-size: 12px; color: #6b7280;">
            <strong>Having trouble with the button?</strong> Copy and paste this URL into your browser:<br>
            <span style="color: #2563eb;">{{.MagicLinkURL}}</span>
        </div>

        <p>If you didn't request this magic link, you can safely ignore this email. No changes will be made to your account.</p>

        <p>Need help? Contact our support team at <a href="mailto:{{.SupportEmail}}" style="color: #2563eb;">{{.SupportEmail}}</a>.</p>

        <div style="margin-top: 40px; padding-top: 20px; border-top: 1px solid #e9ecef; font-size: 14px; color: #6b7280; text-align: center;">
            <p><strong>MAAGI Real Estate Management</strong></p>
            <p>Simplifying property management for modern agencies</p>
            <p style="font-size: 12px; color: #9ca3af; margin-top: 15px;">
                This is an automated email. Please do not reply directly to this message.<br>
                © {{.CurrentYear}} MAAGI. All rights reserved.
            </p>
        </div>
    </div>
</body>
</html>`,

		"magic_link_fr": `
<!DOCTYPE html>
<html lang="fr">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Votre lien magique - MAAGI</title>
</head>
<body style="font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, Helvetica, Arial, sans-serif; line-height: 1.6; color: #333; max-width: 600px; margin: 0 auto; padding: 20px; background-color: #f8f9fa;">
    <div style="background: white; padding: 40px; border-radius: 8px; box-shadow: 0 2px 4px rgba(0,0,0,0.1);">
        <div style="text-align: center; border-bottom: 2px solid #e9ecef; padding-bottom: 20px; margin-bottom: 30px;">
            <div style="font-size: 32px; font-weight: bold; color: #2563eb; margin-bottom: 10px;">MAAGI</div>
            <div>Plateforme de gestion immobilière</div>
        </div>

        <h1 style="color: #1f2937; margin-bottom: 20px; font-size: 24px;">Votre lien d'accès sécurisé</h1>

        <p>Bonjour,</p>

        <p>Vous avez demandé un lien magique pour vous connecter à votre compte MAAGI. Cliquez sur le bouton ci-dessous pour accéder à votre compte en toute sécurité :</p>

        <div style="background: linear-gradient(135deg, #667eea 0%, #764ba2 100%); padding: 30px; text-align: center; border-radius: 8px; margin: 30px 0;">
            <a href="{{.MagicLinkURL}}" style="display: inline-block; background: white; color: #667eea; padding: 16px 40px; text-decoration: none; border-radius: 6px; font-weight: 600; font-size: 16px; box-shadow: 0 4px 6px rgba(0,0,0,0.1);">Accéder à mon compte</a>
        </div>

        <div style="background: #fff3cd; border-left: 4px solid #ffc107; padding: 15px 20px; margin: 20px 0; border-radius: 4px;">
            <strong style="color: #856404;">⏰ Temps limité :</strong> Ce lien magique expirera à <strong>{{.ExpiresAt}}</strong> ({{.ExpiresIn}} à partir de maintenant). Veuillez l'utiliser dès que possible.
        </div>

        <div style="background: #f8f9fa; padding: 20px; border-radius: 6px; margin: 20px 0;">
            <h3 style="margin-top: 0; color: #1f2937;">Comment utiliser votre lien magique :</h3>
            <ol style="margin: 10px 0; padding-left: 20px;">
                <li style="margin: 8px 0;">Cliquez sur le bouton « Accéder à mon compte » ci-dessus</li>
                <li style="margin: 8px 0;">Vous serez automatiquement connecté(e) à votre compte</li>
                <li style="margin: 8px 0;">Commencez à gérer votre portefeuille immobilier immédiatement</li>
            </ol>
        </div>

        <div style="background: #e7f3ff; border-left: 4px solid #2563eb; padding: 15px 20px; margin: 20px 0; border-radius: 4px; font-size: 14px;">
            <strong>🔒 Informations de sécurité :</strong>
            <ul style="margin: 10px 0; padding-left: 20px;">
                <li>Ce lien ne peut être utilisé qu'une seule fois</li>
                <li>Le lien est lié à votre compte et ne peut pas être transféré</li>
                <li>Ne partagez jamais ce lien avec qui que ce soit</li>
                <li>Si vous n'avez pas demandé ce lien, veuillez ignorer cet e-mail</li>
            </ul>
        </div>

        <div style="background: #f8f9fa; padding: 15px; border-radius: 6px; margin: 20px 0; word-break: break-all; font-size: 12px; color: #6b7280;">
            <strong>Problème avec le bouton ?</strong> Copiez et collez cette URL dans votre navigateur :<br>
            <span style="color: #2563eb;">{{.MagicLinkURL}}</span>
        </div>

        <p>Si vous n'avez pas demandé ce lien magique, vous pouvez ignorer cet e-mail en toute sécurité. Aucune modification ne sera apportée à votre compte.</p>

        <p>Besoin d'aide ? Contactez notre équipe d'assistance à <a href="mailto:{{.SupportEmail}}" style="color: #2563eb;">{{.SupportEmail}}</a>.</p>

        <div style="margin-top: 40px; padding-top: 20px; border-top: 1px solid #e9ecef; font-size: 14px; color: #6b7280; text-align: center;">
            <p><strong>MAAGI Gestion Immobilière</strong></p>
            <p>Simplifier la gestion immobilière pour les agences modernes</p>
            <p style="font-size: 12px; color: #9ca3af; margin-top: 15px;">
                Ceci est un e-mail automatique. Veuillez ne pas répondre directement à ce message.<br>
                © {{.CurrentYear}} MAAGI. Tous droits réservés.
            </p>
        </div>
    </div>
</body>
</html>`,

		"team_invitation_en": `
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>You're Invited to Join {{.AgencyName}} - MAAGI</title>
</head>
<body style="font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, Helvetica, Arial, sans-serif; line-height: 1.6; color: #333; max-width: 600px; margin: 0 auto; padding: 20px; background-color: #f8f9fa;">
    <div style="background: white; padding: 40px; border-radius: 8px; box-shadow: 0 2px 4px rgba(0,0,0,0.1);">
        <div style="text-align: center; border-bottom: 2px solid #e9ecef; padding-bottom: 20px; margin-bottom: 30px;">
            <div style="font-size: 32px; font-weight: bold; color: #2563eb; margin-bottom: 10px;">MAAGI</div>
            <div>Real Estate Management Platform</div>
        </div>

        <h1 style="color: #1f2937; margin-bottom: 20px; font-size: 24px;">You're Invited to Join {{.AgencyName}}</h1>

        <p>Hello,</p>

        <p><strong>{{.InviterName}}</strong> has invited you to join <strong>{{.AgencyName}}</strong> on MAAGI, our comprehensive real estate management platform.</p>

        <div style="background: #f8f9fa; padding: 20px; border-radius: 5px; margin: 30px 0;">
            <h3 style="color: #2c3e50; margin-top: 0;">Invitation Details:</h3>
            <ul style="list-style: none; padding: 0;">
                <li style="margin-bottom: 10px;"><strong>Organization:</strong> {{.AgencyName}}</li>
                <li style="margin-bottom: 10px;"><strong>Role:</strong> {{.RoleName}}</li>
                <li style="margin-bottom: 10px;"><strong>Invited by:</strong> {{.InviterName}}</li>
                <li style="margin-bottom: 10px;"><strong>Expires:</strong> {{.ExpiresAt}}</li>
            </ul>
        </div>

        <div style="text-align: center; margin: 30px 0;">
            <a href="{{.InvitationURL}}" style="display: inline-block; background-color: #007bff; color: white; padding: 15px 40px; text-decoration: none; border-radius: 5px; font-size: 16px; font-weight: bold; box-shadow: 0 2px 4px rgba(0,0,0,0.1);">Accept Invitation</a>
        </div>

        <div style="background: #e7f3ff; border-left: 4px solid #2563eb; padding: 15px 20px; margin: 20px 0; border-radius: 4px; font-size: 14px;">
            <strong>What happens next:</strong>
            <ol style="margin: 10px 0; padding-left: 20px;">
                <li style="margin: 8px 0;">Click the "Accept Invitation" button above</li>
                <li style="margin: 8px 0;">Complete your account setup</li>
                <li style="margin: 8px 0;">Start collaborating with your team on MAAGI</li>
            </ol>
        </div>

        <div style="background: #fff3cd; padding: 15px; border-left: 4px solid #ffc107; margin: 20px 0;">
            <p style="margin: 0; font-size: 14px;">
                <strong>⏰ Important:</strong> This invitation will expire on <strong>{{.ExpiresAt}}</strong>. Please accept it before then.
            </p>
        </div>

        <div style="background: #f8f9fa; padding: 15px; border-radius: 6px; margin: 20px 0; word-break: break-all; font-size: 12px; color: #6b7280;">
            <strong>Having trouble with the button?</strong> Copy and paste this URL into your browser:<br>
            <span style="color: #2563eb;">{{.InvitationURL}}</span>
        </div>

        <p>If you weren't expecting this invitation or don't want to join {{.AgencyName}}, you can safely ignore this email.</p>

        <p>Questions? Contact our support team at <a href="mailto:{{.SupportEmail}}" style="color: #2563eb;">{{.SupportEmail}}</a>.</p>

        <div style="margin-top: 40px; padding-top: 20px; border-top: 1px solid #dee2e6;">
            <p style="font-size: 14px; color: #6c757d;">
                Best regards,<br>
                <strong>The MAAGI Team</strong>
            </p>
            <p style="font-size: 12px; color: #adb5bd;">
                This is an automated message. Please do not reply to this email.<br>
                © {{.CurrentYear}} MAAGI. All rights reserved.
            </p>
        </div>
    </div>
</body>
</html>`,

		"team_invitation_fr": `
<!DOCTYPE html>
<html lang="fr">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Vous êtes invité(e) à rejoindre {{.AgencyName}} - MAAGI</title>
</head>
<body style="font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, Helvetica, Arial, sans-serif; line-height: 1.6; color: #333; max-width: 600px; margin: 0 auto; padding: 20px; background-color: #f8f9fa;">
    <div style="background: white; padding: 40px; border-radius: 8px; box-shadow: 0 2px 4px rgba(0,0,0,0.1);">
        <div style="text-align: center; border-bottom: 2px solid #e9ecef; padding-bottom: 20px; margin-bottom: 30px;">
            <div style="font-size: 32px; font-weight: bold; color: #2563eb; margin-bottom: 10px;">MAAGI</div>
            <div>Plateforme de gestion immobilière</div>
        </div>

        <h1 style="color: #1f2937; margin-bottom: 20px; font-size: 24px;">Vous êtes invité(e) à rejoindre {{.AgencyName}}</h1>

        <p>Bonjour,</p>

        <p><strong>{{.InviterName}}</strong> vous a invité(e) à rejoindre <strong>{{.AgencyName}}</strong> sur MAAGI, notre plateforme complète de gestion immobilière.</p>

        <div style="background: #f8f9fa; padding: 20px; border-radius: 5px; margin: 30px 0;">
            <h3 style="color: #2c3e50; margin-top: 0;">Détails de l'invitation :</h3>
            <ul style="list-style: none; padding: 0;">
                <li style="margin-bottom: 10px;"><strong>Organisation :</strong> {{.AgencyName}}</li>
                <li style="margin-bottom: 10px;"><strong>Rôle :</strong> {{.RoleName}}</li>
                <li style="margin-bottom: 10px;"><strong>Invité(e) par :</strong> {{.InviterName}}</li>
                <li style="margin-bottom: 10px;"><strong>Expire le :</strong> {{.ExpiresAt}}</li>
            </ul>
        </div>

        <div style="text-align: center; margin: 30px 0;">
            <a href="{{.InvitationURL}}" style="display: inline-block; background-color: #007bff; color: white; padding: 15px 40px; text-decoration: none; border-radius: 5px; font-size: 16px; font-weight: bold; box-shadow: 0 2px 4px rgba(0,0,0,0.1);">Accepter l'invitation</a>
        </div>

        <div style="background: #e7f3ff; border-left: 4px solid #2563eb; padding: 15px 20px; margin: 20px 0; border-radius: 4px; font-size: 14px;">
            <strong>Prochaines étapes :</strong>
            <ol style="margin: 10px 0; padding-left: 20px;">
                <li style="margin: 8px 0;">Cliquez sur le bouton « Accepter l'invitation » ci-dessus</li>
                <li style="margin: 8px 0;">Complétez la configuration de votre compte</li>
                <li style="margin: 8px 0;">Commencez à collaborer avec votre équipe sur MAAGI</li>
            </ol>
        </div>

        <div style="background: #fff3cd; padding: 15px; border-left: 4px solid #ffc107; margin: 20px 0;">
            <p style="margin: 0; font-size: 14px;">
                <strong>⏰ Important :</strong> Cette invitation expirera le <strong>{{.ExpiresAt}}</strong>. Veuillez l'accepter avant cette date.
            </p>
        </div>

        <div style="background: #f8f9fa; padding: 15px; border-radius: 6px; margin: 20px 0; word-break: break-all; font-size: 12px; color: #6b7280;">
            <strong>Problème avec le bouton ?</strong> Copiez et collez cette URL dans votre navigateur :<br>
            <span style="color: #2563eb;">{{.InvitationURL}}</span>
        </div>

        <p>Si vous ne vous attendiez pas à recevoir cette invitation ou si vous ne souhaitez pas rejoindre {{.AgencyName}}, vous pouvez ignorer cet e-mail en toute sécurité.</p>

        <p>Des questions ? Contactez notre équipe d'assistance à <a href="mailto:{{.SupportEmail}}" style="color: #2563eb;">{{.SupportEmail}}</a>.</p>

        <div style="margin-top: 40px; padding-top: 20px; border-top: 1px solid #dee2e6;">
            <p style="font-size: 14px; color: #6c757d;">
                Cordialement,<br>
                <strong>L'équipe MAAGI</strong>
            </p>
            <p style="font-size: 12px; color: #adb5bd;">
                Ceci est un message automatique. Veuillez ne pas répondre à cet e-mail.<br>
                © {{.CurrentYear}} MAAGI. Tous droits réservés.
            </p>
        </div>
    </div>
</body>
</html>`,

		"renter_invitation_en": `
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>You're Invited to the {{.AgencyName}} Renter Portal - MAAGI</title>
</head>
<body style="font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, Helvetica, Arial, sans-serif; line-height: 1.6; color: #333; max-width: 600px; margin: 0 auto; padding: 20px; background-color: #f8f9fa;">
    <div style="background: white; padding: 40px; border-radius: 8px; box-shadow: 0 2px 4px rgba(0,0,0,0.1);">
        <div style="text-align: center; border-bottom: 2px solid #e9ecef; padding-bottom: 20px; margin-bottom: 30px;">
            <div style="font-size: 32px; font-weight: bold; color: #2563eb; margin-bottom: 10px;">MAAGI</div>
            <div>Real Estate Management Platform</div>
        </div>

        <h1 style="color: #1f2937; margin-bottom: 20px; font-size: 24px;">Welcome to the Renter Portal</h1>

        <p>Hello {{.RenterName}},</p>

        <p>You have been invited to access the <strong>{{.AgencyName}}</strong> renter portal on MAAGI. This portal allows you to manage your lease, view payment history, submit maintenance requests, and communicate with your property management team.</p>

        <div style="background: #f8f9fa; padding: 20px; border-radius: 5px; margin: 30px 0;">
            <h3 style="color: #2c3e50; margin-top: 0;">What you can do:</h3>
            <ul style="padding-left: 20px;">
                <li style="margin-bottom: 8px;">View your lease details and documents</li>
                <li style="margin-bottom: 8px;">Track rent payments and receipts</li>
                <li style="margin-bottom: 8px;">Submit and follow maintenance requests</li>
                <li style="margin-bottom: 8px;">Communicate with your property manager</li>
            </ul>
        </div>

        <div style="text-align: center; margin: 30px 0;">
            <a href="{{.InvitationURL}}" style="display: inline-block; background-color: #007bff; color: white; padding: 15px 40px; text-decoration: none; border-radius: 5px; font-size: 16px; font-weight: bold; box-shadow: 0 2px 4px rgba(0,0,0,0.1);">Set Up Your Account</a>
        </div>

        <div style="background: #fff3cd; padding: 15px; border-left: 4px solid #ffc107; margin: 20px 0;">
            <p style="margin: 0; font-size: 14px;">
                <strong>⏰ Important:</strong> This link will expire in <strong>{{.ExpiresIn}}</strong>. Please set up your account before then.
            </p>
        </div>

        <div style="background: #f8f9fa; padding: 15px; border-radius: 6px; margin: 20px 0; word-break: break-all; font-size: 12px; color: #6b7280;">
            <strong>Having trouble with the button?</strong> Copy and paste this URL into your browser:<br>
            <span style="color: #2563eb;">{{.InvitationURL}}</span>
        </div>

        <p>If you did not expect this invitation, you can safely ignore this email.</p>

        <p>Questions? Contact our support team at <a href="mailto:{{.SupportEmail}}" style="color: #2563eb;">{{.SupportEmail}}</a>.</p>

        <div style="margin-top: 40px; padding-top: 20px; border-top: 1px solid #dee2e6;">
            <p style="font-size: 14px; color: #6c757d;">
                Best regards,<br>
                <strong>The MAAGI Team</strong>
            </p>
            <p style="font-size: 12px; color: #adb5bd;">
                This is an automated message. Please do not reply to this email.<br>
                &copy; {{.CurrentYear}} MAAGI. All rights reserved.
            </p>
        </div>
    </div>
</body>
</html>`,

		"renter_invitation_fr": `
<!DOCTYPE html>
<html lang="fr">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Vous êtes invité(e) au portail locataire {{.AgencyName}} - MAAGI</title>
</head>
<body style="font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, Helvetica, Arial, sans-serif; line-height: 1.6; color: #333; max-width: 600px; margin: 0 auto; padding: 20px; background-color: #f8f9fa;">
    <div style="background: white; padding: 40px; border-radius: 8px; box-shadow: 0 2px 4px rgba(0,0,0,0.1);">
        <div style="text-align: center; border-bottom: 2px solid #e9ecef; padding-bottom: 20px; margin-bottom: 30px;">
            <div style="font-size: 32px; font-weight: bold; color: #2563eb; margin-bottom: 10px;">MAAGI</div>
            <div>Plateforme de gestion immobilière</div>
        </div>

        <h1 style="color: #1f2937; margin-bottom: 20px; font-size: 24px;">Bienvenue sur le portail locataire</h1>

        <p>Bonjour {{.RenterName}},</p>

        <p>Vous avez été invité(e) à accéder au portail locataire de <strong>{{.AgencyName}}</strong> sur MAAGI. Ce portail vous permet de gérer votre bail, consulter votre historique de paiements, soumettre des demandes de maintenance et communiquer avec votre équipe de gestion immobilière.</p>

        <div style="background: #f8f9fa; padding: 20px; border-radius: 5px; margin: 30px 0;">
            <h3 style="color: #2c3e50; margin-top: 0;">Ce que vous pouvez faire :</h3>
            <ul style="padding-left: 20px;">
                <li style="margin-bottom: 8px;">Consulter les détails et documents de votre bail</li>
                <li style="margin-bottom: 8px;">Suivre vos paiements de loyer et reçus</li>
                <li style="margin-bottom: 8px;">Soumettre et suivre des demandes de maintenance</li>
                <li style="margin-bottom: 8px;">Communiquer avec votre gestionnaire immobilier</li>
            </ul>
        </div>

        <div style="text-align: center; margin: 30px 0;">
            <a href="{{.InvitationURL}}" style="display: inline-block; background-color: #007bff; color: white; padding: 15px 40px; text-decoration: none; border-radius: 5px; font-size: 16px; font-weight: bold; box-shadow: 0 2px 4px rgba(0,0,0,0.1);">Configurer votre compte</a>
        </div>

        <div style="background: #fff3cd; padding: 15px; border-left: 4px solid #ffc107; margin: 20px 0;">
            <p style="margin: 0; font-size: 14px;">
                <strong>⏰ Important :</strong> Ce lien expirera dans <strong>{{.ExpiresIn}}</strong>. Veuillez configurer votre compte avant cette date.
            </p>
        </div>

        <div style="background: #f8f9fa; padding: 15px; border-radius: 6px; margin: 20px 0; word-break: break-all; font-size: 12px; color: #6b7280;">
            <strong>Problème avec le bouton ?</strong> Copiez et collez cette URL dans votre navigateur :<br>
            <span style="color: #2563eb;">{{.InvitationURL}}</span>
        </div>

        <p>Si vous n'attendiez pas cette invitation, vous pouvez ignorer cet e-mail en toute sécurité.</p>

        <p>Des questions ? Contactez notre équipe d'assistance à <a href="mailto:{{.SupportEmail}}" style="color: #2563eb;">{{.SupportEmail}}</a>.</p>

        <div style="margin-top: 40px; padding-top: 20px; border-top: 1px solid #dee2e6;">
            <p style="font-size: 14px; color: #6c757d;">
                Cordialement,<br>
                <strong>L'équipe MAAGI</strong>
            </p>
            <p style="font-size: 12px; color: #adb5bd;">
                Ceci est un message automatique. Veuillez ne pas répondre à cet e-mail.<br>
                &copy; {{.CurrentYear}} MAAGI. Tous droits réservés.
            </p>
        </div>
    </div>
</body>
</html>`,

		"password_reset_en": `
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Reset Your Password - MAAGI</title>
</head>
<body style="font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, Helvetica, Arial, sans-serif; line-height: 1.6; color: #333; max-width: 600px; margin: 0 auto; padding: 20px; background-color: #f8f9fa;">
    <div style="background: white; padding: 40px; border-radius: 8px; box-shadow: 0 2px 4px rgba(0,0,0,0.1);">
        <div style="text-align: center; border-bottom: 2px solid #e9ecef; padding-bottom: 20px; margin-bottom: 30px;">
            <div style="font-size: 32px; font-weight: bold; color: #2563eb; margin-bottom: 10px;">MAAGI</div>
            <div>Real Estate Management Platform</div>
        </div>

        <h1 style="color: #1f2937; margin-bottom: 20px; font-size: 24px;">Reset Your Password</h1>

        <p>Hello{{if .FirstName}} {{.FirstName}}{{end}},</p>

        <p>We received a request to reset the password for your MAAGI account. Click the button below to create a new password:</p>

        <div style="background: linear-gradient(135deg, #dc3545 0%, #c82333 100%); padding: 30px; text-align: center; border-radius: 8px; margin: 30px 0;">
            <a href="{{.ResetURL}}" style="display: inline-block; background: white; color: #dc3545; padding: 16px 40px; text-decoration: none; border-radius: 6px; font-weight: 600; font-size: 16px; box-shadow: 0 4px 6px rgba(0,0,0,0.1);">Reset My Password</a>
        </div>

        <div style="background: #fff3cd; border-left: 4px solid #ffc107; padding: 15px 20px; margin: 20px 0; border-radius: 4px;">
            <strong style="color: #856404;">⏰ Time Sensitive:</strong> This password reset link will expire in <strong>{{.ExpiresInHours}}</strong> (at {{.ExpiresAt}}). Please use it as soon as possible.
        </div>

        <div style="background: #f8d7da; border-left: 4px solid #dc3545; padding: 15px 20px; margin: 20px 0; border-radius: 4px; font-size: 14px;">
            <strong>🔒 Security Notice:</strong>
            <ul style="margin: 10px 0; padding-left: 20px;">
                <li>This link can only be used once</li>
                <li>If you didn't request this password reset, please ignore this email</li>
                <li>Your password will not be changed unless you click the link above</li>
                <li>Never share this link with anyone</li>
            </ul>
        </div>

        <div style="background: #f8f9fa; padding: 15px; border-radius: 6px; margin: 20px 0; word-break: break-all; font-size: 12px; color: #6b7280;">
            <strong>Having trouble with the button?</strong> Copy and paste this URL into your browser:<br>
            <span style="color: #2563eb;">{{.ResetURL}}</span>
        </div>

        <p>If you didn't request a password reset, you can safely ignore this email. Your account remains secure and no changes will be made.</p>

        <p>Need help? Contact our support team at <a href="mailto:{{.SupportEmail}}" style="color: #2563eb;">{{.SupportEmail}}</a>.</p>

        <div style="margin-top: 40px; padding-top: 20px; border-top: 1px solid #e9ecef; font-size: 14px; color: #6b7280; text-align: center;">
            <p><strong>MAAGI Real Estate Management</strong></p>
            <p>Simplifying property management for modern agencies</p>
            <p style="font-size: 12px; color: #9ca3af; margin-top: 15px;">
                This is an automated email. Please do not reply directly to this message.<br>
                © {{.CurrentYear}} MAAGI. All rights reserved.
            </p>
        </div>
    </div>
</body>
</html>`,

		"password_reset_fr": `
<!DOCTYPE html>
<html lang="fr">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Réinitialisez votre mot de passe - MAAGI</title>
</head>
<body style="font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, Helvetica, Arial, sans-serif; line-height: 1.6; color: #333; max-width: 600px; margin: 0 auto; padding: 20px; background-color: #f8f9fa;">
    <div style="background: white; padding: 40px; border-radius: 8px; box-shadow: 0 2px 4px rgba(0,0,0,0.1);">
        <div style="text-align: center; border-bottom: 2px solid #e9ecef; padding-bottom: 20px; margin-bottom: 30px;">
            <div style="font-size: 32px; font-weight: bold; color: #2563eb; margin-bottom: 10px;">MAAGI</div>
            <div>Plateforme de gestion immobilière</div>
        </div>

        <h1 style="color: #1f2937; margin-bottom: 20px; font-size: 24px;">Réinitialisez votre mot de passe</h1>

        <p>Bonjour{{if .FirstName}} {{.FirstName}}{{end}},</p>

        <p>Nous avons reçu une demande de réinitialisation du mot de passe de votre compte MAAGI. Cliquez sur le bouton ci-dessous pour créer un nouveau mot de passe :</p>

        <div style="background: linear-gradient(135deg, #dc3545 0%, #c82333 100%); padding: 30px; text-align: center; border-radius: 8px; margin: 30px 0;">
            <a href="{{.ResetURL}}" style="display: inline-block; background: white; color: #dc3545; padding: 16px 40px; text-decoration: none; border-radius: 6px; font-weight: 600; font-size: 16px; box-shadow: 0 4px 6px rgba(0,0,0,0.1);">Réinitialiser mon mot de passe</a>
        </div>

        <div style="background: #fff3cd; border-left: 4px solid #ffc107; padding: 15px 20px; margin: 20px 0; border-radius: 4px;">
            <strong style="color: #856404;">⏰ Temps limité :</strong> Ce lien de réinitialisation expirera dans <strong>{{.ExpiresInHours}}</strong> (à {{.ExpiresAt}}). Veuillez l'utiliser dès que possible.
        </div>

        <div style="background: #f8d7da; border-left: 4px solid #dc3545; padding: 15px 20px; margin: 20px 0; border-radius: 4px; font-size: 14px;">
            <strong>🔒 Avis de sécurité :</strong>
            <ul style="margin: 10px 0; padding-left: 20px;">
                <li>Ce lien ne peut être utilisé qu'une seule fois</li>
                <li>Si vous n'avez pas demandé cette réinitialisation, veuillez ignorer cet e-mail</li>
                <li>Votre mot de passe ne sera pas modifié sauf si vous cliquez sur le lien ci-dessus</li>
                <li>Ne partagez jamais ce lien avec qui que ce soit</li>
            </ul>
        </div>

        <div style="background: #f8f9fa; padding: 15px; border-radius: 6px; margin: 20px 0; word-break: break-all; font-size: 12px; color: #6b7280;">
            <strong>Problème avec le bouton ?</strong> Copiez et collez cette URL dans votre navigateur :<br>
            <span style="color: #2563eb;">{{.ResetURL}}</span>
        </div>

        <p>Si vous n'avez pas demandé de réinitialisation de mot de passe, vous pouvez ignorer cet e-mail en toute sécurité. Votre compte reste sécurisé et aucune modification ne sera effectuée.</p>

        <p>Besoin d'aide ? Contactez notre équipe d'assistance à <a href="mailto:{{.SupportEmail}}" style="color: #2563eb;">{{.SupportEmail}}</a>.</p>

        <div style="margin-top: 40px; padding-top: 20px; border-top: 1px solid #e9ecef; font-size: 14px; color: #6b7280; text-align: center;">
            <p><strong>MAAGI Gestion Immobilière</strong></p>
            <p>Simplifier la gestion immobilière pour les agences modernes</p>
            <p style="font-size: 12px; color: #9ca3af; margin-top: 15px;">
                Ceci est un e-mail automatique. Veuillez ne pas répondre directement à ce message.<br>
                © {{.CurrentYear}} MAAGI. Tous droits réservés.
            </p>
        </div>
    </div>
</body>
</html>`,

		"password_reset_confirmation_en": `
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Password Reset Successful - MAAGI</title>
</head>
<body style="font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, Helvetica, Arial, sans-serif; line-height: 1.6; color: #333; max-width: 600px; margin: 0 auto; padding: 20px; background-color: #f8f9fa;">
    <div style="background: white; padding: 40px; border-radius: 8px; box-shadow: 0 2px 4px rgba(0,0,0,0.1);">
        <div style="text-align: center; border-bottom: 2px solid #e9ecef; padding-bottom: 20px; margin-bottom: 30px;">
            <div style="font-size: 32px; font-weight: bold; color: #2563eb; margin-bottom: 10px;">MAAGI</div>
            <div>Real Estate Management Platform</div>
        </div>

        <div style="text-align: center; margin-bottom: 30px;">
            <div style="font-size: 60px; margin-bottom: 15px;">✅</div>
            <h1 style="color: #28a745; margin-bottom: 10px; font-size: 24px;">Password Reset Successful</h1>
        </div>

        <p>Hello{{if .FirstName}} {{.FirstName}}{{end}},</p>

        <p>Your MAAGI account password has been successfully reset. You can now sign in with your new password.</p>

        <div style="text-align: center; margin: 30px 0;">
            <a href="{{.LoginURL}}" style="display: inline-block; background-color: #28a745; color: white; padding: 15px 40px; text-decoration: none; border-radius: 5px; font-size: 16px; font-weight: bold;">Sign In Now</a>
        </div>

        <div style="background: #f8d7da; border-left: 4px solid #dc3545; padding: 15px 20px; margin: 20px 0; border-radius: 4px; font-size: 14px;">
            <strong>🔒 Didn't make this change?</strong>
            <p style="margin: 10px 0 0 0;">If you didn't reset your password, please contact our support team immediately at <a href="mailto:{{.SupportEmail}}" style="color: #dc3545;">{{.SupportEmail}}</a>. Your account may have been compromised.</p>
        </div>

        <p>Thank you for using MAAGI.</p>

        <div style="margin-top: 40px; padding-top: 20px; border-top: 1px solid #e9ecef; font-size: 14px; color: #6b7280; text-align: center;">
            <p><strong>MAAGI Real Estate Management</strong></p>
            <p style="font-size: 12px; color: #9ca3af; margin-top: 15px;">
                This is an automated email. Please do not reply directly to this message.<br>
                © {{.CurrentYear}} MAAGI. All rights reserved.
            </p>
        </div>
    </div>
</body>
</html>`,

		"password_reset_confirmation_fr": `
<!DOCTYPE html>
<html lang="fr">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Réinitialisation du mot de passe réussie - MAAGI</title>
</head>
<body style="font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, Helvetica, Arial, sans-serif; line-height: 1.6; color: #333; max-width: 600px; margin: 0 auto; padding: 20px; background-color: #f8f9fa;">
    <div style="background: white; padding: 40px; border-radius: 8px; box-shadow: 0 2px 4px rgba(0,0,0,0.1);">
        <div style="text-align: center; border-bottom: 2px solid #e9ecef; padding-bottom: 20px; margin-bottom: 30px;">
            <div style="font-size: 32px; font-weight: bold; color: #2563eb; margin-bottom: 10px;">MAAGI</div>
            <div>Plateforme de gestion immobilière</div>
        </div>

        <div style="text-align: center; margin-bottom: 30px;">
            <div style="font-size: 60px; margin-bottom: 15px;">✅</div>
            <h1 style="color: #28a745; margin-bottom: 10px; font-size: 24px;">Réinitialisation du mot de passe réussie</h1>
        </div>

        <p>Bonjour{{if .FirstName}} {{.FirstName}}{{end}},</p>

        <p>Le mot de passe de votre compte MAAGI a été réinitialisé avec succès. Vous pouvez maintenant vous connecter avec votre nouveau mot de passe.</p>

        <div style="text-align: center; margin: 30px 0;">
            <a href="{{.LoginURL}}" style="display: inline-block; background-color: #28a745; color: white; padding: 15px 40px; text-decoration: none; border-radius: 5px; font-size: 16px; font-weight: bold;">Se connecter maintenant</a>
        </div>

        <div style="background: #f8d7da; border-left: 4px solid #dc3545; padding: 15px 20px; margin: 20px 0; border-radius: 4px; font-size: 14px;">
            <strong>🔒 Vous n'avez pas effectué ce changement ?</strong>
            <p style="margin: 10px 0 0 0;">Si vous n'avez pas réinitialisé votre mot de passe, veuillez contacter immédiatement notre équipe d'assistance à <a href="mailto:{{.SupportEmail}}" style="color: #dc3545;">{{.SupportEmail}}</a>. Votre compte a peut-être été compromis.</p>
        </div>

        <p>Merci d'utiliser MAAGI.</p>

        <div style="margin-top: 40px; padding-top: 20px; border-top: 1px solid #e9ecef; font-size: 14px; color: #6b7280; text-align: center;">
            <p><strong>MAAGI Gestion Immobilière</strong></p>
            <p style="font-size: 12px; color: #9ca3af; margin-top: 15px;">
                Ceci est un e-mail automatique. Veuillez ne pas répondre directement à ce message.<br>
                © {{.CurrentYear}} MAAGI. Tous droits réservés.
            </p>
        </div>
    </div>
</body>
</html>`,

		"report_completed_en": `<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <title>Your {{.ReportType}} report is ready</title>
</head>
<body>
    <div style="font-family: Arial, sans-serif; max-width: 600px; margin: 0 auto;">
        <h1 style="color: #2c3e50;">Your report is ready</h1>
        <p>Hello,</p>
        <p>Your <strong>{{.ReportType}}</strong> report (job <code>{{.JobID}}</code>) has finished processing.</p>
        <div style="background-color: #d4edda; padding: 20px; border-radius: 5px; margin: 20px 0; border-left: 4px solid #28a745;">
            <h3>Report Details:</h3>
            <ul>
                <li><strong>Report type:</strong> {{.ReportType}}</li>
                <li><strong>Job ID:</strong> {{.JobID}}</li>
                <li><strong>Processing time:</strong> {{.DurationMS}} ms</li>
                <li><strong>Available until:</strong> {{.ResultExpiresAt}}</li>
            </ul>
        </div>
        <p>Use the button below to download your report. The download link is valid for 7 days and can only be used once.</p>
        <a href="{{.ResultURL}}" style="background-color: #007bff; color: white; padding: 10px 20px; text-decoration: none; border-radius: 5px; display: inline-block;">Download Report</a>
        <p style="margin-top: 30px; color: #6c757d; font-size: 12px;">If you did not request this report, please ignore this email.</p>
        <p style="margin-top: 10px;">Best regards,<br>MAAGI Team</p>
    </div>
</body>
</html>`,

		"report_completed_fr": `<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <title>Votre rapport {{.ReportType}} est prêt</title>
</head>
<body>
    <div style="font-family: Arial, sans-serif; max-width: 600px; margin: 0 auto;">
        <h1 style="color: #2c3e50;">Votre rapport est prêt</h1>
        <p>Bonjour,</p>
        <p>Votre rapport <strong>{{.ReportType}}</strong> (tâche <code>{{.JobID}}</code>) a été généré avec succès.</p>
        <div style="background-color: #d4edda; padding: 20px; border-radius: 5px; margin: 20px 0; border-left: 4px solid #28a745;">
            <h3>Détails du rapport :</h3>
            <ul>
                <li><strong>Type de rapport :</strong> {{.ReportType}}</li>
                <li><strong>Identifiant de tâche :</strong> {{.JobID}}</li>
                <li><strong>Durée de traitement :</strong> {{.DurationMS}} ms</li>
                <li><strong>Disponible jusqu'au :</strong> {{.ResultExpiresAt}}</li>
            </ul>
        </div>
        <p>Utilisez le bouton ci-dessous pour télécharger votre rapport. Le lien de téléchargement est valable 7 jours et ne peut être utilisé qu'une seule fois.</p>
        <a href="{{.ResultURL}}" style="background-color: #007bff; color: white; padding: 10px 20px; text-decoration: none; border-radius: 5px; display: inline-block;">Télécharger le rapport</a>
        <p style="margin-top: 30px; color: #6c757d; font-size: 12px;">Si vous n'avez pas demandé ce rapport, veuillez ignorer cet e-mail.</p>
        <p style="margin-top: 10px;">Cordialement,<br>L'équipe MAAGI</p>
    </div>
</body>
</html>`,
	}

	if err := s.LoadTemplatesFromMap(defaultTemplates); err != nil {
		return err
	}

	// Register _en aliases for bare-name templates so SendLocalizedTemplatedEmail
	// can resolve them with the standard "{base}_{lang}" convention.
	for _, name := range []string{"welcome", "property_alert", "viewing_reminder"} {
		if tmpl, ok := s.templates[name]; ok {
			if _, exists := s.templates[name+"_en"]; !exists {
				s.templates[name+"_en"] = tmpl
			}
		}
	}

	return nil
}
