# Checkout.com Golang SDK

[![build-status](https://github.com/checkout/checkout-sdk-go/workflows/build-master/badge.svg)](https://github.com/checkout/checkout-sdk-go/actions/workflows/build-master.yml)
![CodeQL](https://github.com/checkout/checkout-sdk-go/workflows/CodeQL/badge.svg)

[![build-status](https://github.com/checkout/checkout-sdk-go/workflows/build-release/badge.svg)](https://github.com/checkout/checkout-sdk-go/actions/workflows/build-release.yml)
[![GitHub release](https://img.shields.io/github/release/checkout/checkout-sdk-go.svg)](https://github.com/checkout/checkout-sdk-go/releases/)
[![Go Reference](https://pkg.go.dev/badge/github.com/checkout/checkout-sdk-go/v3.svg)](https://pkg.go.dev/github.com/checkout/checkout-sdk-go/v3)

[![GitHub license](https://img.shields.io/github/license/checkout/checkout-sdk-go.svg)](https://github.com/checkout/checkout-sdk-go/blob/master/LICENSE.md)

## Getting started

> **Version 3.0.0 is here!**
>
> The module path is now `github.com/checkout/checkout-sdk-go/v3`, so update your imports when you upgrade.
> Your merchant-specific subdomain is now required: call `WithEnvironmentSubdomain()`, or the deprecated `WithLegacyDomain()` to keep using the shared hosts.
> `context.Context` support from 2.0.0 is unchanged: every client method still has a `*WithContext` variant, and the plain methods keep working.

### Module installer
Make sure your project is using Go Modules:
```sh
# For v3.x (current)
go get github.com/checkout/checkout-sdk-go/v3

# For v1.x (legacy)
go get github.com/checkout/checkout-sdk-go@v1.9.0
```
Then import the library into your code:
```sh
# For v3.x
import "github.com/checkout/checkout-sdk-go/v3"

# For v1.x
import "github.com/checkout/checkout-sdk-go"
```

### :rocket: Please check in [GitHub releases](https://github.com/checkout/checkout-sdk-go/releases) for all the versions available.

### :book: Checkout our official documentation.

* [Official Docs (Default)](https://docs.checkout.com/)
* [Official Docs (Previous)](https://docs.checkout.com/previous)

### :books: Check out our official API documentation guide, where you can also find more usage examples.

* [API Reference (Default)](https://api-reference.checkout.com/)
* [API Reference (Previous)](https://api-reference.checkout.com/previous)

## How to use the SDK

This SDK can be used with two different pair of API keys provided by Checkout. However, using different API keys imply
using specific API features. </br>
Please find in the table below the types of keys that can be used within this SDK.

| Account System | Public Key (example)                    | Secret Key (example)                    |
|----------------|-----------------------------------------|-----------------------------------------|
| Default        | pk_pkhpdtvabcf7hdgpwnbhw7r2uic          | sk_m73dzypy7cf3gf5d2xr4k7sxo4e          |
| Previous       | pk_g650ff27-7c42-4ce1-ae90-5691a188ee7b | sk_gk3517a8-3z01-45fq-b4bd-4282384b0a64 |

Note: sandbox keys have a `sbox_` or `test_` identifier, for Default and Previous accounts respectively.

If you don't have your own API keys, you can sign up for a test
account [here](https://www.checkout.com/get-test-account).

**PLEASE NEVER SHARE OR PUBLISH YOUR CHECKOUT CREDENTIALS.**

### Subdomain value

Requests must be made through your merchant-specific subdomain (MSSD): the first 8 characters of your client ID (excluding `cli_`). For example, if your client ID is `cli_vkuhvk4vjn2edkps7dfsq6emqm`, your subdomain is `vkuhvk4v`. When `WithEnvironmentSubdomain` is set the SDK sends requests to `https://vkuhvk4v.api.checkout.com`. See [Base URLs](https://api-reference.checkout.com/#section/Base-URLs) and [API endpoints](https://www.checkout.com/docs/developer-resources/api/api-endpoints) for further details, and for where to find your unique client ID. Private Link merchants use their pl- prefixed subdomain (for example pl-vkuhvk4v), which the SDK also accepts. Private Link covers the API host only, so the OAuth token request uses the subdomain without `pl-` (for example `https://vkuhvk4v.access.checkout.com/connect/token`).

### Default

Default keys client instantiation can be done as follows:

```go
import (
    "github.com/checkout/checkout-sdk-go/v3"
    "github.com/checkout/checkout-sdk-go/v3/configuration"
)

api, err := checkout.Builder().
                     StaticKeys().
                     WithEnvironment(configuration.Sandbox()).
                     WithEnvironmentSubdomain("subdomain"). // required, the first 8 characters of your client ID
                     WithSecretKey("secret_key").
                     WithPublicKey("public_key"). // optional, only required for operations related with tokens
                     Build()
```

### Default OAuth

The SDK supports client credentials OAuth, when initialized as follows:

```go
import (
    "github.com/checkout/checkout-sdk-go/v3"
    "github.com/checkout/checkout-sdk-go/v3/configuration"
)

api, err := checkout.Builder().
                     OAuth().
                     WithClientCredentials("client_id", "client_secret").
                     WithEnvironment(configuration.Sandbox()).
                     WithEnvironmentSubdomain("subdomain"). // required, the first 8 characters of your client ID
                     WithScopes(getOAuthScopes()).
                     Build()
```

### Previous

If your pair of keys matches the previous system type, this is how the SDK should be used:

```go
import (
    "github.com/checkout/checkout-sdk-go/v3"
    "github.com/checkout/checkout-sdk-go/v3/configuration"
)

api, err := checkout.Builder().
                     Previous().
                     WithEnvironment(configuration.Sandbox()).
                     WithEnvironmentSubdomain("subdomain"). // optional for the Previous platform
                     WithSecretKey("secret_key").
                     WithPublicKey("public_key"). // optional, only required for operations related with tokens
                     Build()
```

Then just get any client, and start making requests:

```go
import (
    "github.com/checkout/checkout-sdk-go/v3/payments"
    "github.com/checkout/checkout-sdk-go/v3/payments/nas"
)

request := nas.PaymentRequest{}
response, err := api.Payments.RequestPayment(request)
```

## Error Handling

All the API responses that do not fall in the 2** status codes will return a `errors.CheckoutAPIError`. The error
encapsulates the `StatusCode`, `Status` and the `Data` (an `errors.ErrorDetails`), if available.

A value that cannot be sent as a request path segment (empty, `.` or `..`, or one containing a slash, a backslash,
an ASCII control character or invalid UTF-8) returns an `errors.CheckoutArgumentError` before any request is sent.
Check the error type (for example with a type switch) instead of asserting `errors.CheckoutAPIError` directly.

When a request cannot be sent or its response cannot be read (connection failure, TLS error, timeout, cancelled
context), the SDK returns an `errors.CheckoutTransportError`. It wraps the `net/http` error, so `errors.Is(err,
context.DeadlineExceeded)` and `errors.As` with `*url.Error` keep working, and its `Timeout()` method reports timeouts.

When a successful response cannot be decoded into the response type (a body that is not JSON or does not match the
type, or a CSV or PDF reply the response type cannot hold), the SDK returns an `errors.CheckoutDecodingError` with the
`StatusCode` and the media type. An `errors.UnsupportedTypeError` from a response type with several variants (issuing
cards and controls, payout schedules) stays reachable with `errors.As`. A JSON `null` body gives an empty response with
its `HttpMetadata` set.

Some OAuth token responses return an `errors.CheckoutAuthorizationError`. The authorization URI must be an
absolute `https` URI without user information; `http` is accepted only for a loopback host (`localhost`,
`127.0.0.0/8`, `::1`, or a loopback address in IPv4-mapped form), and any other value returns an
`errors.CheckoutArgumentError` before the token request is sent.

## Custom Http Client
Go SDK supports your own configuration for `http client` using `http.Client` from the standard library. You can pass it through when instantiating the SDK as follows. With OAuth, the token requests use the settings of the same client except its `CheckRedirect` (the client itself is not changed; a custom Transport applies its own behaviour); if it has no `Timeout`, they are limited to 5 seconds. API requests also use a copy of the client with the SDK's own policy. Some API responses return an `errors.CheckoutAPIError` with their status code; the report file download uses the API's download link over `https` (`http` only for a loopback host) with the SDK's own policy.

```go
import (
    "net/http"
    "time"

    "github.com/checkout/checkout-sdk-go/v3"
    "github.com/checkout/checkout-sdk-go/v3/configuration"
)

httpClient := http.Client{
    Timeout: time.Duration(20) * time.Second,
}

api, err := checkout.Builder().
                     StaticKeys().
                     WithEnvironment(configuration.Sandbox()).
                     WithHttpClient(&httpClient).
                     WithSecretKey("secret_key").
                     WithPublicKey("public_key"). // optional, only required for operations related with tokens
                     Build()
```

## Logging

The SDK supports custom Log provider. You can provide your log configuration via SDK initialization. By default, the SDK uses the `log` package from the standard library.

```go
import (
    "log"	
	
    "github.com/checkout/checkout-sdk-go/v3"
    "github.com/checkout/checkout-sdk-go/v3/configuration"
)

logger := log.New(os.Stderr, "checkout-sdk-go - ", log.LstdFlags)

api, err := checkout.Builder().
                     StaticKeys().
                     WithEnvironment(configuration.Sandbox()).
                     WithSecretKey("secret_key")).
                     WithPublicKey("public_key")). // optional, only required for operations related with tokens
                     WithLogger(logger) // your own custom configuration
                     Build()
```

## Custom Environment
In case that you want to use an integrator or mock server, you can specify your own URI configuration as follows:

```go
import (
    "github.com/checkout/checkout-sdk-go/v3"
    "github.com/checkout/checkout-sdk-go/v3/configuration"
)

environment := configuration.NewEnvironment(
	"https://the.base.uri/", // the uri for all CKO operations
	"https://the.oauth.uri/connect/token", // the uri used for OAUTH authorization, only required for OAuth operations
	"https://the.files.uri/", // the uri used for Files operations, only required for Accounts module
	"https://the.transfers.uri/", // the uri used for Transfer operations, only required for Transfers module
	"https://the.balances.uri/", // the uri used for Balances operations, only required for Balances module
	"https://the.forward.uri/", // the uri used for Forward operations, only required for Forward module
	"https://the.identity.uri/", // the uri used for Identity operations, only required for Identity modules (applicants, identity-verifications, aml-verifications, face-authentications, id-document-verifications)
	false, // isSandbox
)

api, err := checkout.Builder().
                     StaticKeys().
                     WithEnvironment(environment).
                     WithSecretKey("secret_key")).
                     WithPublicKey("public_key")). // optional, only required for operations related with tokens
                     Build()
```

## Building from source

Once you check out the code from GitHub, the project can be built using:

```sh
go mod tidy

go build
```

The execution of integration tests require the following environment variables set in your system:

* For default account systems (NAS): `CHECKOUT_DEFAULT_PUBLIC_KEY` & `CHECKOUT_DEFAULT_SECRET_KEY`
* For default account systems (OAuth): `CHECKOUT_DEFAULT_OAUTH_CLIENT_ID` & `CHECKOUT_DEFAULT_OAUTH_CLIENT_SECRET`
* For Previous account systems (ABC): `CHECKOUT_PREVIOUS_PUBLIC_KEY` & `CHECKOUT_PREVIOUS_SECRET_KEY`

## Telemetry
Request telementry is enabled by default in the Go SDK. Request latency is included in the telemetry data. Recording the request latency allows Checkout.com to continuously monitor and imporove the merchant experience.

Request telemetry can be disabled by opting out during checkout_sdk_builder builder step:

```
api := checkout.Builder().
    Previous().
    WithSecretKey("CHECKOUT_PREVIOUS_SECRET_KEY").
    WithEnvironment(configuration.Sandbox()).
    WithEnableTelemetry(false).
    Build()
```

## Legacy domain (emergency use only)

> :warning: **Only use if merchant specific sub domains are causing issues.** Connecting through your merchant-specific subdomain (see [Subdomain value](#subdomain-value)) is the supported way of using the Checkout.com API, and non-subdomain usage will be deprecated.

If, in exceptional circumstances, you cannot use your merchant-specific subdomain, you can explicitly opt out by calling `WithLegacyDomain()` instead of `WithEnvironmentSubdomain(...)`:

```go
api, err := checkout.Builder().
                     StaticKeys().
                     WithEnvironment(configuration.Sandbox()).
                     WithSecretKey("secret_key").
                     WithLegacyDomain(). // deprecated, emergency fallback only
                     Build()
```

This routes requests to `api.checkout.com` (or `api.sandbox.checkout.com`) and `access.checkout.com` (or `access.sandbox.checkout.com`). The method carries a `Deprecated:` doc comment, so `staticcheck` (SA1019) and editors will flag it. Exactly one of `WithEnvironmentSubdomain(...)` or `WithLegacyDomain()` must be set: `Build()` returns a `CheckoutArgumentError` if both, or neither, are. The Previous (ABC) platform predates merchant-specific subdomains and is exempt from this requirement.

## Code of Conduct

Please refer to [Code of Conduct](CODE_OF_CONDUCT.md)

## Licensing

[MIT](LICENSE.md)
