package mailer

import (
	"bufio"
	"fmt"
	"net"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/config"
)

// Errors of the mailer go to the log, and the log must not have addresses of people.
func TestSendErrorHasNoAddress(t *testing.T) {
	cases := []struct {
		name string
		to   string
		want string
	}{
		{
			name: "refused by the server",
			to:   "ann@example.com",
			want: "mailer: send letter: sending SMTP RCPT TO command: SMTP code 550",
		},
		{name: "not an address", to: "ann@", want: "mailer: compose letter: wrong address of the recipient"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			service := New(config.Mailer{
				Host: "127.0.0.1", Port: startRefusingServer(t), User: "robot@example.com", Password: "password",
			})

			err := service.Send(t.Context(), Letter{To: tc.to, Subject: "Code", HTML: "123456"})

			require.EqualError(t, err, tc.want)
		})
	}
}

// startRefusingServer starts an SMTP server that knows no recipient and repeats the address in its answer.
func startRefusingServer(t *testing.T) int {
	t.Helper()

	listener, err := new(net.ListenConfig).Listen(t.Context(), "tcp", "127.0.0.1:0")
	require.NoError(t, err)
	t.Cleanup(func() { _ = listener.Close() })

	go func() {
		connection, err := listener.Accept()
		if err != nil {
			return
		}

		defer func() { _ = connection.Close() }()

		_, _ = fmt.Fprint(connection, "220 test\r\n")

		for lines := bufio.NewScanner(connection); lines.Scan(); {
			answer := "250 ok"
			if address, ok := strings.CutPrefix(lines.Text(), "RCPT TO:"); ok {
				answer = "550 no such user " + address
			}

			_, _ = fmt.Fprint(connection, answer+"\r\n")
		}
	}()

	return listener.Addr().(*net.TCPAddr).Port
}
