package internal

import (
	"errors"
	"io"
	"net"
	"strings"
	"testing"
	"text/template"
	"time"

	"code.waarp.fr/lib/icap"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func listen(tb testing.TB) net.Listener {
	tb.Helper()

	listener, lErr := net.Listen("tcp", "localhost:0")
	require.NoError(tb, lErr)
	tb.Cleanup(func() { _ = listener.Close() })

	return listener
}

func formatHTTP(httpStr string) string {
	httpStr = strings.TrimPrefix(httpStr, "\n")

	return strings.ReplaceAll(httpStr, "\n", "\r\n") + "\r\n"
}

func handleConn(expectedText, reply string) func(testing.TB, net.Conn) {
	return func(tb testing.TB, conn net.Conn) {
		tb.Helper()

		const timeout = 3 * time.Second
		require.NoError(tb, conn.SetReadDeadline(time.Now().Add(timeout)))

		temp := template.Must(template.New("").Parse(expectedText))
		builder := &strings.Builder{}
		require.NoError(tb, temp.Execute(builder, conn.LocalAddr().String()))

		expected := formatHTTP(builder.String())
		expectedLen := int64(len(expected))
		buf := &strings.Builder{}

		n, err := io.CopyN(buf, conn, expectedLen)
		if errors.Is(err, io.EOF) {
			return
		}

		require.NoError(tb, err)
		assert.Equal(tb, expectedLen, n)
		assert.Equal(tb, expected, buf.String())

		_, err = io.WriteString(conn, formatHTTP(reply))
		require.NoError(tb, err)
	}
}

func readBody(tb testing.TB, body io.ReadCloser) string {
	tb.Helper()

	cont, err := io.ReadAll(body)
	require.NoError(tb, err)

	return string(cont)
}

func waitResponse(tb testing.TB, listener net.Listener, req *icap.Request,
	handle func(testing.TB, net.Conn),
) *icap.Response {
	tb.Helper()

	type testConn struct {
		net.Conn
		error
	}

	type testResponse struct {
		*icap.Response
		error
	}

	connCh := make(chan testConn)

	go func() {
		conn, err := listener.Accept()
		connCh <- testConn{conn, err}
	}()

	client := &icap.Client{}
	resCh := make(chan testResponse)

	go func() {
		resp, err := client.Do(tb.Context(), req)
		resCh <- testResponse{resp, err}
	}()

	for {
		select {
		case res := <-resCh:
			require.NoError(tb, res.error)

			return res.Response
		case conn := <-connCh:
			handle(tb, conn)
		}
	}
}

func handlePreview(expectedPreview, expectedRest string) func(testing.TB, net.Conn) {
	return func(tb testing.TB, conn net.Conn) {
		tb.Helper()

		const timeout = 3 * time.Minute
		require.NoError(tb, conn.SetReadDeadline(time.Now().Add(timeout)))

		temp := template.Must(template.New("").Parse(expectedPreview))
		builder := &strings.Builder{}
		require.NoError(tb, temp.Execute(builder, conn.LocalAddr().String()))

		expected := formatHTTP(builder.String())
		expectedLen := int64(len(expected))
		buf := &strings.Builder{}

		//nolint:varnamelen //fine for testing
		n, err := io.CopyN(buf, conn, expectedLen)
		if errors.Is(err, io.EOF) {
			return
		}

		require.NoError(tb, err)
		assert.Equal(tb, expectedLen, n)
		assert.Equal(tb, expected, buf.String())

		_, err = io.WriteString(conn, "ICAP/1.0 100 Continue\r\n\r\n")
		require.NoError(tb, err)

		expected = formatHTTP(expectedRest)
		expectedLen = int64(len(expected))
		buf.Reset()

		n, err = io.CopyN(buf, conn, expectedLen)
		require.NoError(tb, err)
		assert.Equal(tb, expectedLen, n)
		assert.Equal(tb, expected, buf.String())

		_, err = io.WriteString(conn, "ICAP/1.0 204 No Content\r\n\r\n")
		require.NoError(tb, err)
	}
}
