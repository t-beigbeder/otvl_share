package internal

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"

	"code.waarp.fr/lib/icap"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/t-beigbeder/otvl_share/vdasync/icap/waarp-testing/internal/common"
)

func TestXxx(t *testing.T) {
	serverAddr := "icap://127.0.0.1:1344/avscan"

	httpResp := &http.Response{
		Status:     "200 OK",
		StatusCode: http.StatusOK,
		Proto:      "HTTP/1.0",
		ProtoMajor: 1,
		ProtoMinor: 0,
		Header: http.Header{
			"Content-Type":   []string{"plain/text"},
			"Content-Length": []string{"19"},
		},
		ContentLength: 19,
		Body:          io.NopCloser(strings.NewReader("This is a GOOD FILE")),
	}

	icapRequest, err := icap.NewRespModRequest(serverAddr, httpResp, icap.NoPreview)
	require.NoError(t, err)
	icapRequest.Header.Set("Host", "127.0.0.1:1344")

	ic := &icap.Client{}
	_ = ic
	resp, err := ic.Do(context.Background(), icapRequest)
	require.NoError(t, err)
	_t := resp
	_ = _t
}


func TestFileAgainstCIcapServer(t *testing.T) {
	fn := "../tmp/exp-virus.csv"
	fn = "../tmp/virus.zip"
	// fn = "../tmp/basicConfig.yaml"
	fn = "../tmp/virus.tar30"
	inf, err := os.Open(fn)
	require.NoError(t, err)
	fi, err := inf.Stat()
	require.NoError(t, err)
	serverAddr := "icap://127.0.0.1:1344/avscan"

	httpReq, err := http.NewRequest(http.MethodGet, "http://someurl.com", nil)
	require.NoError(t, err)
	httpResp := &http.Response{
		Status:     "200 OK",
		StatusCode: http.StatusOK,
		Proto:      "HTTP/1.1",
		ProtoMajor: 1,
		ProtoMinor: 1,
		Header: http.Header{
			"Content-Type":   []string{"application/octet-stream"},
			"Content-Length": []string{fmt.Sprintf("%d", fi.Size())},
		},
		ContentLength: fi.Size(),
		Body:          inf,
		Request: httpReq,
	}
	icapRequest, err := icap.NewRespModRequest(serverAddr, httpResp, icap.NoPreview)
	require.NoError(t, err)
	icapRequest.Header.Set("Host", "127.0.0.1:1344")
	icapRequest.Header.Set("Allow", "204")

	ic := &icap.Client{}
	lgr := common.DbgLogger()
	lgr.Debug("TestFileAgainstCIcapServer", "Do", true)
	resp, err := ic.Do(context.Background(), icapRequest)
	require.NoError(t, err)

	sc := resp.StatusCode
	xvfp := resp.Header.Get("X-Violations-Found")
	xvfs := resp.Header.Get("X-Violation-Found")
	xif := resp.Header.Get("X-Infection-Found")
	lgr.Debug("TestFileAgainstCIcapServer", "sc", sc, "xvfp", xvfp, "xvfs", xvfs, "xif", xif)
	lgr.Info("TestFileAgainstCIcapServer", "sc", sc, "xvfp", xvfp, "xvfs", xvfs, "xif", xif)
}

func TestRespModExample4(t *testing.T) {
	t.Parallel()

	listener := listen(t)
	addr := listener.Addr().String()

	const expectedReq = `
RESPMOD icap://{{.}}/satisf ICAP/1.0
Encapsulated: req-hdr=0, res-hdr=137, res-body=296
Host: {{.}}

GET /origin-resource HTTP/1.1
Accept: text/html, text/plain, image/gif
Accept-Encoding: gzip, compress
Host: www.origin-server.com

HTTP/1.1 200 OK
Content-Length: 51
Content-Type: text/html
Date: Mon, 10 Jan 2000 09:52:22 GMT
ETag: "63840-1ab7-378d415b"
Server: Apache/1.3.6 (Unix)

33
This is data that was returned by an origin server.
0
`
	const expectedResp = `
ICAP/1.0 200 OK
Date: Mon, 10 Jan 2000  09:55:21 GMT
Server: ICAP-Server-Software/1.0
Connection: close
ISTag: "W3E4R7U9-L2E4-2"
Encapsulated: res-hdr=0, res-body=222

HTTP/1.1 200 OK
Date: Mon, 10 Jan 2000  09:55:21 GMT
Via: 1.0 icap.example.org (ICAP Example RespMod Service 1.1)
Server: Apache/1.3.6 (Unix)
ETag: "63840-1ab7-378d415b"
Content-Type: text/html
Content-Length: 92

5c
This is data that was returned by an origin server, but with
value added by an ICAP server.
0
`

	httpReq, err := http.NewRequest(http.MethodGet, "/origin-resource", http.NoBody)
	require.NoError(t, err)
	httpReq.Header.Set("Host", "www.origin-server.com")
	httpReq.Header.Set("Accept", "text/html, text/plain, image/gif")
	httpReq.Header.Set("Accept-Encoding", "gzip, compress")

	httpResp := &http.Response{
		Proto:      "HTTP/1.1",
		ProtoMajor: 1,
		ProtoMinor: 1,
		StatusCode: http.StatusOK,
		Status:     "200 OK",
		Header: http.Header{
			"Content-Type":   []string{"text/html"},
			"Content-Length": []string{"51"},
			"Date":           []string{"Mon, 10 Jan 2000 09:52:22 GMT"},
			"ETag":           []string{`"63840-1ab7-378d415b"`},
			"Server":         []string{"Apache/1.3.6 (Unix)"},
		},
		Body:          io.NopCloser(strings.NewReader("This is data that was returned by an origin server.")),
		ContentLength: 51,
		Request:       httpReq,
	}

	icapRequest, err := icap.NewRespModRequest(
		fmt.Sprintf("icap://%s/satisf", addr), httpResp, icap.NoPreview)
	require.NoError(t, err)
	icapRequest.Header.Set("Host", addr)

	resp := waitResponse(t, listener, icapRequest, handleConn(expectedReq, expectedResp))

	assert.Equal(t, icap.StatusOK, resp.StatusCode)
	assert.Equal(t, `"W3E4R7U9-L2E4-2"`, resp.Header.Get("ISTag"))
	assert.Equal(t, "ICAP-Server-Software/1.0", resp.Header.Get("Server"))
	assert.Equal(t, "Mon, 10 Jan 2000  09:55:21 GMT", resp.Header.Get("Date"))
	assert.Equal(t, "res-hdr=0, res-body=222", resp.Header.Get("Encapsulated"))
	assert.Equal(t, "close", resp.Header.Get("Connection"))

	assert.Equal(t, "HTTP/1.1", resp.HttpResp.Proto)
	assert.Equal(t, 200, resp.HttpResp.StatusCode)
	assert.Equal(t, "200 OK", resp.HttpResp.Status)
	assert.Equal(t, "Mon, 10 Jan 2000  09:55:21 GMT", resp.HttpResp.Header.Get("Date"))
	assert.Equal(t, "1.0 icap.example.org (ICAP Example RespMod Service 1.1)", resp.HttpResp.Header.Get("Via"))
	assert.Equal(t, "Apache/1.3.6 (Unix)", resp.HttpResp.Header.Get("Server"))
	assert.Equal(t, `"63840-1ab7-378d415b"`, resp.HttpResp.Header.Get("ETag"))
	assert.Equal(t, "92", resp.HttpResp.Header.Get("Content-Length"))
	assert.Equal(t, "text/html", resp.HttpResp.Header.Get("Content-Type"))
	assert.Equal(t, int64(92), resp.HttpResp.ContentLength)
	assert.Equal(t, "This is data that was returned by an origin server, but with\r\n"+
		"value added by an ICAP server.", readBody(t, resp.HttpResp.Body))
}
