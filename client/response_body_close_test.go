package client

import (
	"bytes"
	"context"
	stderrors "errors"
	"io"
	"io/ioutil"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/checkout/checkout-sdk-go/v3/common"
	"github.com/checkout/checkout-sdk-go/v3/errors"
)

// bodyMarker is response text that must never appear in an error.
const bodyMarker = "BODY-MARKER-a8f3"

// countingBody is a response body that counts its Close calls. It returns content, then readErr
// (io.EOF when nil), and closeErr from Close.
type countingBody struct {
	mu       sync.Mutex
	reader   io.Reader
	readErr  error
	closeErr error
	closes   int
}

func newCountingBody(content string, readErr, closeErr error) *countingBody {
	return &countingBody{reader: strings.NewReader(content), readErr: readErr, closeErr: closeErr}
}

func (b *countingBody) Read(p []byte) (int, error) {
	n, err := b.reader.Read(p)
	if err == io.EOF && b.readErr != nil {
		return n, b.readErr
	}
	return n, err
}

func (b *countingBody) Close() error {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.closes++
	return b.closeErr
}

func (b *countingBody) closeCount() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.closes
}

// bodyTransport answers every request with status, a JSON content type and body. When cancel is
// set it is called before the response is returned, as when the caller's context ends while the
// response is on its way.
type bodyTransport struct {
	status int
	body   *countingBody
	cancel context.CancelFunc
}

func (tr *bodyTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.Body != nil {
		_, _ = io.Copy(ioutil.Discard, req.Body)
		_ = req.Body.Close()
	}
	if tr.cancel != nil {
		tr.cancel()
	}
	header := make(http.Header)
	header.Set("Content-Type", "application/json")
	header.Set(CkoRequestId, "req-close")
	return &http.Response{
		StatusCode: tr.status,
		Status:     http.StatusText(tr.status),
		Header:     header,
		Body:       tr.body,
		Request:    req,
	}, nil
}

type closeCall struct {
	name string
	call func(ctx context.Context, c *ApiClient) error
}

func closeCalls() []closeCall {
	request := map[string]string{"reference": "close"}
	form := url.Values{"grant": []string{"value"}}
	return []closeCall{
		{"GET", func(ctx context.Context, c *ApiClient) error {
			var out common.IdResponse
			return c.GetWithContext(ctx, "/close", testAuth(), nil, &out)
		}},
		{"GET with headers", func(ctx context.Context, c *ApiClient) error {
			var out common.IdResponse
			return c.GetWithContext(ctx, "/close", testAuth(), &request, &out)
		}},
		{"POST", func(ctx context.Context, c *ApiClient) error {
			var out common.IdResponse
			return c.PostWithContext(ctx, "/close", testAuth(), request, &out, nil)
		}},
		{"PUT", func(ctx context.Context, c *ApiClient) error {
			var out common.IdResponse
			return c.PutWithContext(ctx, "/close", testAuth(), request, &out, nil)
		}},
		{"PATCH", func(ctx context.Context, c *ApiClient) error {
			var out common.IdResponse
			return c.PatchWithContext(ctx, "/close", testAuth(), request, &out)
		}},
		{"DELETE", func(ctx context.Context, c *ApiClient) error {
			var out common.IdResponse
			return c.DeleteWithContext(ctx, "/close", testAuth(), &out)
		}},
		{"POST form", func(ctx context.Context, c *ApiClient) error {
			var out common.IdResponse
			return c.PostFormWithContext(ctx, "/close", testAuth(), form, &out)
		}},
	}
}

type closeClient struct {
	name      string
	timeout   time.Duration
	telemetry bool
}

func closeClients() []closeClient {
	return []closeClient{
		{name: "plain"},
		{name: "telemetry", telemetry: true},
		{name: "client timeout", timeout: 5 * time.Second},
		{name: "client timeout and telemetry", timeout: 5 * time.Second, telemetry: true},
	}
}

func newCloseClient(cc closeClient, transport http.RoundTripper, logs *bytes.Buffer) *ApiClient {
	return &ApiClient{
		HttpClient:          http.Client{Transport: transport, Timeout: cc.timeout},
		BaseUri:             "https://api.example.com",
		EnableTelemetry:     cc.telemetry,
		RequestMetricsQueue: *common.NewTelemetryQueue(),
		Log:                 log.New(logs, "", 0),
	}
}

type closeCase struct {
	name     string
	status   int
	content  string
	readErr  error
	closeErr error
	cancel   bool
	check    func(t *testing.T, err error)
}

func closeCases() []closeCase {
	failedRead := stderrors.New("connection reset")
	failedClose := stderrors.New("close failed")
	return []closeCase{
		{name: "2xx JSON", status: http.StatusOK, content: `{"id":"ok"}`,
			check: func(t *testing.T, err error) { assert.NoError(t, err) }},
		{name: "2xx JSON null", status: http.StatusOK, content: `null`,
			check: func(t *testing.T, err error) { assert.NoError(t, err) }},
		{name: "2xx empty", status: http.StatusOK, content: ``,
			check: func(t *testing.T, err error) { assert.NoError(t, err) }},
		{name: "2xx not JSON", status: http.StatusOK, content: `<html>` + bodyMarker,
			check: func(t *testing.T, err error) {
				var decoding errors.CheckoutDecodingError
				assert.True(t, stderrors.As(err, &decoding), "got %T: %v", err, err)
			}},
		{name: "2xx wrong shape", status: http.StatusOK, content: `{"id":["` + bodyMarker + `"]}`,
			check: func(t *testing.T, err error) {
				var decoding errors.CheckoutDecodingError
				assert.True(t, stderrors.As(err, &decoding), "got %T: %v", err, err)
			}},
		{name: "4xx", status: http.StatusUnprocessableEntity, content: `{"error_type":"request_invalid"}`,
			check: func(t *testing.T, err error) {
				var apiErr errors.CheckoutAPIError
				require.True(t, stderrors.As(err, &apiErr), "got %T: %v", err, err)
				assert.Equal(t, http.StatusUnprocessableEntity, apiErr.StatusCode)
			}},
		{name: "truncated body", status: http.StatusOK, content: `{"id":"` + bodyMarker, readErr: io.ErrUnexpectedEOF,
			check: func(t *testing.T, err error) {
				var transport errors.CheckoutTransportError
				assert.True(t, stderrors.As(err, &transport), "got %T: %v", err, err)
				assert.True(t, stderrors.Is(err, io.ErrUnexpectedEOF), "got %v", err)
			}},
		{name: "read error on a 4xx", status: http.StatusBadRequest, content: bodyMarker, readErr: failedRead,
			check: func(t *testing.T, err error) {
				assert.True(t, stderrors.Is(err, failedRead), "got %v", err)
			}},
		{name: "read error and close error", status: http.StatusOK, content: bodyMarker, readErr: failedRead, closeErr: failedClose,
			check: func(t *testing.T, err error) {
				assert.True(t, stderrors.Is(err, failedRead), "the read error is returned, got %v", err)
				assert.False(t, stderrors.Is(err, failedClose), "got %v", err)
			}},
		{name: "close error after a full read keeps the result", status: http.StatusOK, content: `{"id":"ok"}`, closeErr: failedClose,
			check: func(t *testing.T, err error) { assert.NoError(t, err) }},
		{name: "context done before the body is read", status: http.StatusOK, content: `{"id":"` + bodyMarker + `"}`, cancel: true,
			check: func(t *testing.T, err error) {
				var transport errors.CheckoutTransportError
				assert.True(t, stderrors.As(err, &transport), "got %T: %v", err, err)
				assert.True(t, stderrors.Is(err, context.Canceled), "got %v", err)
			}},
		{name: "context done on a 4xx", status: http.StatusNotFound, content: bodyMarker, cancel: true,
			check: func(t *testing.T, err error) {
				assert.True(t, stderrors.Is(err, context.Canceled), "got %v", err)
			}},
	}
}

// TestApiClientClosesTheResponseBodyOnEveryPath checks that every response the API client
// receives has its body closed exactly once, whatever the request method, the client settings
// and the outcome, and that no error or log line carries response text it did not decode.
func TestApiClientClosesTheResponseBodyOnEveryPath(t *testing.T) {
	for _, cc := range closeClients() {
		for _, call := range closeCalls() {
			for _, tc := range closeCases() {
				cc, call, tc := cc, call, tc
				t.Run(cc.name+"/"+call.name+"/"+tc.name, func(t *testing.T) {
					ctx, cancel := context.WithCancel(context.Background())
					defer cancel()
					body := newCountingBody(tc.content, tc.readErr, tc.closeErr)
					transport := &bodyTransport{status: tc.status, body: body}
					if tc.cancel {
						transport.cancel = cancel
					}
					var logs bytes.Buffer
					c := newCloseClient(cc, transport, &logs)

					err := call.call(ctx, c)

					tc.check(t, err)
					assert.Equal(t, 1, body.closeCount(), "response body closes")
					if err != nil && tc.status < http.StatusBadRequest {
						assert.NotContains(t, err.Error(), bodyMarker)
					}
					assert.NotContains(t, logs.String(), bodyMarker)
				})
			}
		}
	}
}

// TestUploadClosesTheResponseBodyOnEveryPath checks the multipart upload path the same way.
func TestUploadClosesTheResponseBodyOnEveryPath(t *testing.T) {
	for _, cc := range closeClients() {
		for _, tc := range closeCases() {
			cc, tc := cc, tc
			t.Run(cc.name+"/"+tc.name, func(t *testing.T) {
				ctx, cancel := context.WithCancel(context.Background())
				defer cancel()
				body := newCountingBody(tc.content, tc.readErr, tc.closeErr)
				transport := &bodyTransport{status: tc.status, body: body}
				if tc.cancel {
					transport.cancel = cancel
				}
				var logs bytes.Buffer
				c := newCloseClient(cc, transport, &logs)
				upload := multipartUpload(t)

				var out common.IdResponse
				err := c.UploadWithContext(ctx, "/files", testAuth(), upload, &out)

				tc.check(t, err)
				assert.Equal(t, 1, body.closeCount(), "response body closes")
			})
		}
	}
}

// TestHandleResponseClosesTheBody checks handleResponse on its own, the function every response
// of the API client goes through: the body is closed once on every path, the 3xx refusal and a
// context already done included.
func TestHandleResponseClosesTheBody(t *testing.T) {
	failedRead := stderrors.New("connection reset")
	cases := []struct {
		name    string
		status  int
		readErr error
		cancel  bool
		wantErr func(error) bool
	}{
		{name: "read in full", status: http.StatusOK, wantErr: func(err error) bool { return err == nil }},
		{name: "read error", status: http.StatusOK, readErr: failedRead,
			wantErr: func(err error) bool { return stderrors.Is(err, failedRead) }},
		{name: "context done", status: http.StatusOK, cancel: true,
			wantErr: func(err error) bool { return stderrors.Is(err, context.Canceled) }},
		{name: "3xx", status: http.StatusFound, wantErr: func(err error) bool {
			var apiErr errors.CheckoutAPIError
			return stderrors.As(err, &apiErr) && apiErr.StatusCode == http.StatusFound
		}},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			if tc.cancel {
				cancel()
			}
			body := newCountingBody(`{"id":"ok"}`, tc.readErr, nil)
			c := newCloseClient(closeClient{name: "plain"}, nil, &bytes.Buffer{})

			var out common.IdResponse
			err := c.handleResponse(ctx, &http.Response{StatusCode: tc.status, Header: make(http.Header), Body: body}, &out)

			assert.True(t, tc.wantErr(err), "got %T: %v", err, err)
			assert.Equal(t, 1, body.closeCount(), "response body closes")
		})
	}
}

func multipartUpload(t *testing.T) *common.FileUploadRequest {
	t.Helper()
	file, err := ioutil.TempFile("", "upload-*.pdf")
	require.NoError(t, err)
	t.Cleanup(func() { _ = os.Remove(file.Name()) })
	_, err = file.WriteString("%PDF-1.4\n%close test\n")
	require.NoError(t, err)
	require.NoError(t, file.Close())

	upload, err := common.BuildFileUploadRequest(&common.File{File: file.Name(), Purpose: common.DisputesEvidence})
	require.NoError(t, err)
	return upload
}

// responseAndErrorTransport returns a response together with an error, which the RoundTripper
// contract does not allow; net/http then ignores the response.
type responseAndErrorTransport struct{ body *countingBody }

func (tr *responseAndErrorTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return &http.Response{StatusCode: http.StatusOK, Header: make(http.Header), Body: tr.body, Request: req},
		stderrors.New("transport failed")
}

// TestApiClientClosesTheBodyOfAResponseReturnedWithAnError checks a Transport that returns a
// response and an error together: the call fails and the response body is still closed.
func TestApiClientClosesTheBodyOfAResponseReturnedWithAnError(t *testing.T) {
	for _, cc := range closeClients() {
		for _, call := range closeCalls() {
			cc, call := cc, call
			t.Run(cc.name+"/"+call.name, func(t *testing.T) {
				body := newCountingBody(`{"id":"`+bodyMarker+`"}`, nil, nil)
				var logs bytes.Buffer
				c := newCloseClient(cc, &responseAndErrorTransport{body: body}, &logs)

				err := call.call(context.Background(), c)

				var transport errors.CheckoutTransportError
				assert.True(t, stderrors.As(err, &transport), "got %T: %v", err, err)
				assert.NotContains(t, err.Error(), bodyMarker)
				assert.Equal(t, 1, body.closeCount(), "response body closes")
			})
		}
	}
}
