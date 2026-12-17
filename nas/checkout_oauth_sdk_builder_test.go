package nas

import (
	"io/ioutil"
	"net/http"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/checkout/checkout-sdk-go/v3/configuration"
)

type recordingRoundTripper struct {
	mutex sync.Mutex
	urls  []string
}

func (r *recordingRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	r.mutex.Lock()
	r.urls = append(r.urls, req.URL.String())
	r.mutex.Unlock()

	body := `{}`
	if strings.HasSuffix(req.URL.Path, "/connect/token") {
		body = `{"access_token":"token","token_type":"Bearer","expires_in":3600}`
	}
	return &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body:       ioutil.NopCloser(strings.NewReader(body)),
		Request:    req,
	}, nil
}

func (r *recordingRoundTripper) recorded() []string {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	return append([]string(nil), r.urls...)
}

// Build sends the token request to the access host without a Private Link pl- prefix, while API
// requests keep the subdomain as given.
func TestOAuthBuildSendsTheTokenRequestWithoutThePrivateLinkPrefix(t *testing.T) {
	cases := []struct {
		name              string
		environment       configuration.Environment
		subdomain         string
		expectedTokenUrl  string
		expectedApiPrefix string
	}{
		{"sandbox private link", configuration.Sandbox(), "pl-abc123", "https://abc123.access.sandbox.checkout.com/connect/token", "https://pl-abc123.api.sandbox.checkout.com/"},
		{"production private link", configuration.Production(), "pl-abc123", "https://abc123.access.checkout.com/connect/token", "https://pl-abc123.api.checkout.com/"},
		{"sandbox", configuration.Sandbox(), "abc123", "https://abc123.access.sandbox.checkout.com/connect/token", "https://abc123.api.sandbox.checkout.com/"},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			transport := &recordingRoundTripper{}
			builder := &CheckoutOAuthSdkBuilder{}
			api, err := builder.
				WithClientCredentials("client_id", "client_secret").
				WithEnvironment(tc.environment).
				WithEnvironmentSubdomain(tc.subdomain).
				WithHttpClient(&http.Client{Transport: transport}).
				Build()

			if !assert.Nil(t, err) || !assert.NotNil(t, api) {
				return
			}
			_, _ = api.Payments.GetPaymentDetails("pay_abc")

			urls := transport.recorded()
			if assert.Len(t, urls, 2) {
				assert.Equal(t, tc.expectedTokenUrl, urls[0])
				assert.True(t, strings.HasPrefix(urls[1], tc.expectedApiPrefix),
					"API request %q must start with %q", urls[1], tc.expectedApiPrefix)
			}
		})
	}
}
