package mailer

import "fmt"

// VerificationOTP returns subject and HTML body for email verification OTP.
func VerificationOTP(code string) (subject string, html string) {
	subject = "Votre code de vérification — Rendez-vous"
	html = fmt.Sprintf(`<!DOCTYPE html>
<html lang="fr">
<head>
  <meta charset="UTF-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1.0" />
  <title>Verification</title>
</head>
<body style="margin:0;padding:0;background:#f5fafd;font-family:Arial,Helvetica,sans-serif;">
  <table role="presentation" width="100%%" cellspacing="0" cellpadding="0" style="background:#f5fafd;padding:32px 16px;">
    <tr>
      <td align="center">
        <table role="presentation" width="100%%" cellspacing="0" cellpadding="0" style="max-width:480px;background:#ffffff;border:1px solid #e2e8f0;border-radius:16px;overflow:hidden;">
          <tr>
            <td style="background:#142430;padding:24px 28px;">
              <p style="margin:0;color:#ffffff;font-size:20px;font-weight:700;">Rendez-vous</p>
              <p style="margin:8px 0 0;color:#9ec5de;font-size:14px;">Vérification de votre adresse e-mail</p>
            </td>
          </tr>
          <tr>
            <td style="padding:28px;">
              <p style="margin:0 0 12px;color:#142430;font-size:16px;line-height:1.5;">
                Utilisez le code ci-dessous pour activer votre compte. Il expire dans <strong>10 minutes</strong>.
              </p>
              <p style="margin:24px 0;text-align:center;font-size:32px;letter-spacing:8px;font-weight:700;color:#2b95d6;">%s</p>
              <p style="margin:0;color:#64748b;font-size:13px;line-height:1.5;">
                Si vous n'avez pas demandé ce code, ignorez cet e-mail.
              </p>
            </td>
          </tr>
        </table>
      </td>
    </tr>
  </table>
</body>
</html>`, code)
	return subject, html
}
