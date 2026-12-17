package configuration

import (
	"net/url"
	"regexp"
	"strings"

	"github.com/checkout/checkout-sdk-go/v3/errors"
)

type Environment interface {
	BaseUri() string
	AuthorizationUri() string
	FilesUri() string
	TransfersUri() string
	BalancesUri() string
	ForwardUri() string
	IdentityUri() string
	IsSandbox() bool
}

// subdomainRegex matches a merchant-specific subdomain, optionally carrying the pl- prefix used
// by Private Link merchants.
var subdomainRegex = regexp.MustCompile("^(?:pl-)?[a-z0-9]+$")

// privateLinkPrefix marks a Private Link subdomain. Private Link covers the API host only.
const privateLinkPrefix = "pl-"

// EnvironmentSubdomain holds the URLs built from a merchant-specific subdomain. A Private Link
// pl- prefix applies to the API host only: the token URL uses the subdomain without it.
type EnvironmentSubdomain struct {
	// ApiUrl is the API base URL with the subdomain, as given, prepended to the host; for
	// example https://pl-abc123.api.checkout.com for the Private Link subdomain pl-abc123.
	ApiUrl string
	// AuthorizationUrl is the OAuth token URL with the subdomain prepended to the host. A Private
	// Link pl- prefix applies to the API host only, so it is left out here; for example
	// https://abc123.access.checkout.com/connect/token for the subdomain pl-abc123.
	AuthorizationUrl string
}

// NewEnvironmentSubdomain builds the API and OAuth token URLs of environment for the
// merchant-specific subdomain. The subdomain is validated as given. A Private Link pl- prefix is
// kept on the API URL and left off the token URL, because Private Link covers the API host only.
// It returns an errors.CheckoutArgumentError when the subdomain is not valid or an environment URI
// cannot be parsed.
func NewEnvironmentSubdomain(environment Environment, subdomain string) (*EnvironmentSubdomain, error) {
	// The API URL is built first, so the subdomain is validated as given, before the trim below.
	apiUrl, err := createUrlWithSubdomain(environment.BaseUri(), subdomain)
	if err != nil {
		return nil, err
	}
	authorizationUrl, err := createUrlWithSubdomain(environment.AuthorizationUri(), strings.TrimPrefix(subdomain, privateLinkPrefix))
	if err != nil {
		return nil, err
	}
	return &EnvironmentSubdomain{
		ApiUrl:           apiUrl,
		AuthorizationUrl: authorizationUrl,
	}, nil
}

// createUrlWithSubdomain applies subdomain transformation to any given URI, prepending the given
// subdomain to the host unchanged (callers strip a Private Link prefix first where it does not
// apply). It returns an error when the subdomain is not a valid merchant-specific
// subdomain, rather than quietly falling back to the shared host, and an errors.CheckoutArgumentError
// that does not repeat the URI when the URI cannot be parsed.
func createUrlWithSubdomain(originalUrl, subdomain string) (string, error) {
	if !subdomainRegex.MatchString(subdomain) {
		return "", errors.CheckoutArgumentError(
			"invalid environment subdomain - provide your merchant-specific subdomain, typically " +
				"your client ID excluding the cli_ prefix (see " +
				"https://api-reference.checkout.com/#section/Base-URLs)")
	}

	merchantUrl, err := url.Parse(originalUrl)
	if err != nil {
		return "", errors.CheckoutArgumentError("invalid environment URI")
	}
	merchantUrl.Host = subdomain + "." + merchantUrl.Host
	return merchantUrl.String(), nil
}

type CheckoutEnv struct {
	baseUri          string
	authorizationUri string
	filesUri         string
	transfersUri     string
	balancesUri      string
	forwardUri       string
	identityUri      string
	isSandbox        bool
}

func (e *CheckoutEnv) BaseUri() string {
	return e.baseUri
}

func (e *CheckoutEnv) AuthorizationUri() string {
	return e.authorizationUri
}

func (e *CheckoutEnv) FilesUri() string {
	return e.filesUri
}

func (e *CheckoutEnv) TransfersUri() string {
	return e.transfersUri
}

func (e *CheckoutEnv) BalancesUri() string {
	return e.balancesUri
}

func (e *CheckoutEnv) ForwardUri() string {
	return e.forwardUri
}

func (e *CheckoutEnv) IdentityUri() string {
	return e.identityUri
}

func (e *CheckoutEnv) IsSandbox() bool {
	return e.isSandbox
}

func NewEnvironment(
	baseUri string,
	authorizationUri string,
	filesUri string,
	transfersUri string,
	balancesUri string,
	forwardUri string,
	identityUri string,
	isSandbox bool,
) *CheckoutEnv {
	return &CheckoutEnv{
		baseUri:          baseUri,
		authorizationUri: authorizationUri,
		filesUri:         filesUri,
		transfersUri:     transfersUri,
		balancesUri:      balancesUri,
		forwardUri:       forwardUri,
		identityUri:      identityUri,
		isSandbox:        isSandbox}
}

func Sandbox() *CheckoutEnv {
	return NewEnvironment(
		"https://api.sandbox.checkout.com",
		"https://access.sandbox.checkout.com/connect/token",
		"https://files.sandbox.checkout.com",
		"https://transfers.sandbox.checkout.com",
		"https://balances.sandbox.checkout.com",
		"https://forward.sandbox.checkout.com",
		"https://identity-verification.sandbox.checkout.com",
		true)
}

func Production() *CheckoutEnv {
	return NewEnvironment(
		"https://api.checkout.com",
		"https://access.checkout.com/connect/token",
		"https://files.checkout.com",
		"https://transfers.checkout.com",
		"https://balances.checkout.com",
		"https://forward.checkout.com",
		"https://identity-verification.checkout.com",
		false)
}
