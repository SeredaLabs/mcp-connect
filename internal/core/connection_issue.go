package core

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"net"
	"syscall"
)

// Keep only the category. Unwrapping an HTTP error could expose the URL,
// a private host, a certificate name or a proxy response.
type connectionIssue string

func (k connectionIssue) Error() string { return IssueMessage(string(k), false) }
func (k connectionIssue) Is(target error) bool {
	return k == "timeout" && target == context.DeadlineExceeded
}

// ConnectionIssue returns a stable, safe history key or "" for unrelated errors.
func ConnectionIssue(err error) string {
	if err == nil {
		return ""
	}
	var issue connectionIssue
	var dns *net.DNSError
	var cert *tls.CertificateVerificationError
	var unknown x509.UnknownAuthorityError
	var invalid x509.CertificateInvalidError
	var hostname x509.HostnameError
	var record tls.RecordHeaderError
	var timeout net.Error
	switch {
	case errors.As(err, &issue):
		return string(issue)
	case errors.Is(err, ErrAuth):
		return "auth"
	case errors.Is(err, ErrPermission):
		return "permission"
	case errors.As(err, &dns):
		return "dns"
	case errors.As(err, &cert), errors.As(err, &unknown), errors.As(err, &invalid), errors.As(err, &hostname), errors.As(err, &record):
		return "tls"
	case errors.Is(err, syscall.ECONNREFUSED):
		return "refused"
	case errors.Is(err, syscall.ENETUNREACH), errors.Is(err, syscall.EHOSTUNREACH), errors.Is(err, syscall.ENETDOWN):
		return "unreachable"
	case errors.Is(err, context.DeadlineExceeded), errors.Is(err, syscall.ETIMEDOUT), errors.As(err, &timeout) && timeout.Timeout():
		return "timeout"
	}
	return socketIssue(err)
}

var connectionMessages = map[string]struct{ en, uk string }{
	"dns":         {"Cannot resolve the server name (DNS). Check the address and connect to your VPN if required.", "Не вдалося знайти сервер за назвою (DNS). Перевірте адресу. Якщо це внутрішній сервер, підключіть VPN."},
	"timeout":     {"Server timed out. Check your connection and VPN. The request outcome may be unknown. It was not replayed.", "Сервер не відповів вчасно. Перевірте мережу та VPN. Результат запиту може бути невідомим. Запит не повторювався."},
	"unreachable": {"No network route to the server. Check your connection and connect to your VPN if required.", "Немає мережевого маршруту до сервера. Перевірте мережу. Якщо це внутрішній сервер, підключіть VPN."},
	"refused":     {"Connection refused. Check the server address, port and whether the service is running.", "З’єднання відхилено. Перевірте адресу, порт і чи запущено службу на сервері."},
	"tls":         {"Could not verify the secure connection (TLS). Check the HTTPS address and ask your administrator to verify the certificate.", "Не вдалося перевірити захищене з’єднання (TLS). Перевірте HTTPS-адресу й попросіть адміністратора перевірити сертифікат."},
	"auth":        {ErrAuth.Error(), "Сервер відхилив облікові дані (401). Перевірте логін і пароль або оновіть токен чи ключ."},
	"permission":  {ErrPermission.Error(), "Сервер відмовив у доступі (403). Перевірте права облікового запису або токена."},
	"transport":   {"MCP connection failed. Check the HTTPS address, server availability and MCP support. The request was not replayed.", "Не вдалося підключитися до MCP. Перевірте HTTPS-адресу, доступність сервера й підтримку MCP. Запит не повторювався."},
}

func IssueMessage(key string, uk bool) string {
	m := connectionMessages[key]
	if uk {
		return m.uk
	}
	return m.en
}
