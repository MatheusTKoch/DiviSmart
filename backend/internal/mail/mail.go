package mail

import (
	"crypto/tls"
	"fmt"
	"mime"
	"net/smtp"
	"strings"

	"divismart/backend/internal/config"
)

type Message struct {
	To      string
	Subject string
	HTML    string
	Text    string
}

func Send(cfg config.Config, msg Message) error {
	if cfg.SMTPHost == "" {
		return fmt.Errorf("SMTP_HOST não configurado")
	}
	from := cfg.SMTPFrom
	if from == "" {
		from = cfg.SMTPUser
	}
	body := buildMIME(from, msg)
	addr := fmt.Sprintf("%s:%d", cfg.SMTPHost, cfg.SMTPPort)
	var auth smtp.Auth
	if cfg.SMTPUser != "" {
		auth = smtp.PlainAuth("", cfg.SMTPUser, cfg.SMTPPassword, cfg.SMTPHost)
	}
	if cfg.SMTPSecure {
		return sendImplicitTLS(addr, cfg.SMTPHost, auth, from, msg.To, body)
	}
	return smtp.SendMail(addr, auth, from, []string{msg.To}, body)
}

func PasswordResetHTML(name, resetURL string) string {
	if strings.TrimSpace(name) == "" {
		name = "usuário"
	}
	return `<!doctype html>
<html lang="pt-BR">
  <body style="margin:0;background:#f1f5f9;font-family:Arial,sans-serif;color:#1e293b;">
    <table width="100%" cellpadding="0" cellspacing="0" style="padding:32px 16px;">
      <tr>
        <td align="center">
          <table width="100%" cellpadding="0" cellspacing="0"
            style="max-width:560px;background:#ffffff;border-radius:12px;padding:40px;">
            <tr>
              <td>
                <h1 style="margin:0 0 24px;color:#2563eb;">
                  DiviSmart
                </h1>
                <h2 style="margin:0 0 16px;">
                  Redefinição de senha
                </h2>
                <p>
                  Olá, ` + name + `.
                </p>
                <p>
                  Recebemos uma solicitação para redefinir a senha da sua conta.
                </p>
                <p style="margin:32px 0;">
                  <a href="` + resetURL + `"
                    style="display:inline-block;background:#2563eb;color:#ffffff;
                    text-decoration:none;padding:14px 24px;border-radius:8px;
                    font-weight:bold;">
                    Redefinir minha senha
                  </a>
                </p>
                <p>
                  Este link será válido por 1 hora e poderá ser usado apenas uma vez.
                </p>
                <p>
                  Se você não solicitou esta alteração, ignore este e-mail.
                </p>
                <hr style="border:0;border-top:1px solid #e2e8f0;margin:32px 0;">
                <p style="font-size:12px;color:#64748b;">
                  Caso o botão não funcione, copie este endereço:
                </p>
                <p style="font-size:12px;word-break:break-all;color:#64748b;">
                  ` + resetURL + `
                </p>
              </td>
            </tr>
          </table>
        </td>
      </tr>
    </table>
  </body>
</html>`
}

func PasswordChangedHTML() string {
	return `
        <h1 style="color:#2563eb;">DiviSmart</h1>
        <p>Sua senha foi redefinida com sucesso.</p>
        <p>Se você não realizou esta alteração, entre em contato conosco.</p>
      `
}

func buildMIME(from string, msg Message) []byte {
	boundary := "divismart-mail"
	var b strings.Builder
	fmt.Fprintf(&b, "From: %s\r\n", from)
	fmt.Fprintf(&b, "To: %s\r\n", msg.To)
	fmt.Fprintf(&b, "Subject: %s\r\n", mime.QEncoding.Encode("UTF-8", msg.Subject))
	fmt.Fprintf(&b, "MIME-Version: 1.0\r\n")
	fmt.Fprintf(&b, "Content-Type: multipart/alternative; boundary=%s\r\n", boundary)
	fmt.Fprintf(&b, "\r\n--%s\r\n", boundary)
	fmt.Fprintf(&b, "Content-Type: text/plain; charset=UTF-8\r\n\r\n%s\r\n", msg.Text)
	fmt.Fprintf(&b, "--%s\r\n", boundary)
	fmt.Fprintf(&b, "Content-Type: text/html; charset=UTF-8\r\n\r\n%s\r\n", msg.HTML)
	fmt.Fprintf(&b, "--%s--\r\n", boundary)
	return []byte(b.String())
}

func sendImplicitTLS(addr, host string, auth smtp.Auth, from, to string, body []byte) error {
	conn, err := tls.Dial("tcp", addr, &tls.Config{ServerName: host})
	if err != nil {
		return err
	}
	defer conn.Close()
	client, err := smtp.NewClient(conn, host)
	if err != nil {
		return err
	}
	defer client.Close()
	if auth != nil {
		if err := client.Auth(auth); err != nil {
			return err
		}
	}
	if err := client.Mail(from); err != nil {
		return err
	}
	if err := client.Rcpt(to); err != nil {
		return err
	}
	w, err := client.Data()
	if err != nil {
		return err
	}
	if _, err := w.Write(body); err != nil {
		return err
	}
	if err := w.Close(); err != nil {
		return err
	}
	return client.Quit()
}
