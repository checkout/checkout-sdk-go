package payment_sessions

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/checkout/checkout-sdk-go/v3/common"
	"github.com/checkout/checkout-sdk-go/v3/payments"
	"github.com/checkout/checkout-sdk-go/v3/payments/nas"
)

// Verifies the fields recently aligned with the Checkout.com swagger spec
// (CreatePaymentSessionsBaseRequest) serialize to their snake_case wire names.
//   - authorization_type
//   - payment_plan
func TestPaymentSessionsRequest_AuthorizationTypeAndPaymentPlan(t *testing.T) {
	request := PaymentSessionsRequest{
		AuthorizationType: nas.EstimatedAuthorizationType,
		PaymentPlan: &payments.PaymentPlan{
			AmountVariability:   payments.FixedAVT,
			DaysBetweenPayments: 28,
		},
	}

	marshalled, err := json.Marshal(request)

	assert.NoError(t, err)
	assert.Contains(t, string(marshalled), `"authorization_type":"Estimated"`)
	assert.Contains(t, string(marshalled), `"payment_plan":`)
	assert.Contains(t, string(marshalled), `"days_between_payments":28`)
}

// Verifies the new fields are omitted when unset.
func TestPaymentSessionsRequest_OmitsNewFieldsWhenUnset(t *testing.T) {
	marshalled, err := json.Marshal(PaymentSessionsRequest{})

	assert.NoError(t, err)
	assert.NotContains(t, string(marshalled), "authorization_type")
	assert.NotContains(t, string(marshalled), "payment_plan")
}

func TestPaymentSessionsRequest_CustomerRetryOnlySendsMaxAttempts(t *testing.T) {
	maxAttempts := 2
	request := PaymentSessionsRequest{CustomerRetry: &payments.CustomerRetry{MaxAttempts: &maxAttempts}}

	marshalled, err := json.Marshal(request)
	assert.NoError(t, err)

	var raw map[string]interface{}
	assert.NoError(t, json.Unmarshal(marshalled, &raw))
	assert.Equal(t, map[string]interface{}{"max_attempts": float64(2)}, raw["customer_retry"])
}

// Roundtrip of the documented scalar properties using the swagger field examples.
func TestPaymentSessionsRequest_RoundtripsSwaggerExampleValues(t *testing.T) {
	maxAttempts := 2
	capture := true
	request := PaymentSessionsRequest{
		Amount:              1000,
		Currency:            common.USD,
		PaymentType:         payments.Regular,
		Reference:           "ORD-123A",
		Description:         "Payment for gold necklace",
		ProcessingChannelId: "pc_q4dbxom5jbgudnjzjpz7j2z6uq",
		SuccessUrl:          "https://example.com/payments/success",
		FailureUrl:          "https://example.com/payments/failure",
		Locale:              payments.EnGBLT,
		Capture:             &capture,
		CustomerRetry:       &payments.CustomerRetry{MaxAttempts: &maxAttempts},
		AuthorizationType:   nas.EstimatedAuthorizationType,
		IpAddress:           "90.197.169.245",
	}

	marshalled, err := json.Marshal(request)
	assert.NoError(t, err)
	assert.Contains(t, string(marshalled), `"customer_retry":{"max_attempts":2}`)
	assert.Contains(t, string(marshalled), `"ip_address":"90.197.169.245"`)

	var roundtrip PaymentSessionsRequest
	assert.NoError(t, json.Unmarshal(marshalled, &roundtrip))
	assert.Equal(t, request, roundtrip)
}

func TestPaymentSessionsRequest_CustomerRetrySendsZeroMaxAttempts(t *testing.T) {
	zero := 0
	marshalled, err := json.Marshal(PaymentSessionsRequest{CustomerRetry: &payments.CustomerRetry{MaxAttempts: &zero}})
	assert.NoError(t, err)
	assert.Contains(t, string(marshalled), `"customer_retry":{"max_attempts":0}`)
}

func TestPaymentSessionsRequest_SerializesEveryPaymentMethodValue(t *testing.T) {
	expected := []string{
		"alipay_cn", "alipay_hk", "alma", "applepay", "bancontact", "benefit", "bizum", "blik", "card", "dana",
		"eps", "gcash", "googlepay", "ideal", "kakaopay", "klarna", "knet", "mbway", "mobilepay", "multibanco",
		"octopus", "p24", "paynow", "paypal", "plaid", "qpay", "remember_me", "sepa", "stcpay", "stored_card",
		"swish", "tabby", "tamara", "tng", "truemoney", "twint", "vipps", "wechatpay",
	}
	methods := []PaymentMethodsType{
		AlipayCnPMT, AlipayHkPMT, AlmaPMT, ApplepayPMT, BancontactPMT, BenefitPMT, BizumPMT, BlikPMT, CardPMT, DanaPMT,
		EPSPMT, GcashPMT, GooglepayPMT, IdealPMT, KakaopayPMT, KlarnaPMT, KNetPMT, MbwayPMT, MobilepayPMT, MultibancoPMT,
		OctopusPMT, P24PMT, PaynowPMT, PaypalPMT, PlaidPMT, QpayPMT, RememberMePMT, SepaPMT, StcpayPMT, StoredCardPMT,
		SwishPMT, TabbyPMT, TamaraPMT, TngPMT, TruemoneyPMT, TwintPMT, VippsPMT, WechatpayPMT,
	}
	request := PaymentSessionsRequest{EnabledPaymentMethods: methods, DisabledPaymentMethods: methods}

	marshalled, err := json.Marshal(request)
	assert.NoError(t, err)

	var raw struct {
		Enabled  []string `json:"enabled_payment_methods"`
		Disabled []string `json:"disabled_payment_methods"`
	}
	assert.NoError(t, json.Unmarshal(marshalled, &raw))
	assert.Equal(t, expected, raw.Enabled)
	assert.Equal(t, expected, raw.Disabled)

	var roundtrip PaymentSessionsRequest
	assert.NoError(t, json.Unmarshal(marshalled, &roundtrip))
	assert.Equal(t, request, roundtrip)
}

func TestPaymentSessionPaymentResponse_DeserializesActionRequiredSwishPayment(t *testing.T) {
	body := `{
		"id": "pay_mbabizu24mvu3mela5njyhpit4",
		"status": "Action Required",
		"type": "swish",
		"action": {"type": "redirect", "url": "https://example.com/redirect"},
		"payment_session_id": "ps_2Un6I6lRpIAiIEwQIyxWVnV9CqQ",
		"payment_session_secret": "pss_9823241e-2cec-4c98-b23d-7b29ow4e2e34"
	}`

	var response PaymentSessionPaymentResponse
	assert.NoError(t, json.Unmarshal([]byte(body), &response))
	assert.Equal(t, "pay_mbabizu24mvu3mela5njyhpit4", response.Id)
	assert.Equal(t, "Action Required", response.Status)
	assert.Equal(t, SwishPMT, response.Type)
	assert.Equal(t, map[string]interface{}{"type": "redirect", "url": "https://example.com/redirect"}, response.Action)
	assert.Equal(t, "ps_2Un6I6lRpIAiIEwQIyxWVnV9CqQ", response.PaymentSessionId)
	assert.Equal(t, "pss_9823241e-2cec-4c98-b23d-7b29ow4e2e34", response.PaymentSessionSecret)
}

// The deprecated field keeps its wire shape until it is removed in the next major version.
func TestPaymentSessionsWithPaymentRequest_DeprecatedPaymentMethodConfigurationStillSerializes(t *testing.T) {
	request := PaymentSessionsWithPaymentRequest{
		SessionData: "session_data",
		Amount:      1000,
		Currency:    common.GBP,
		PaymentMethodConfiguration: &payments.PaymentMethodConfiguration{
			Card: &payments.Card{StorePaymentDetails: payments.Enabled},
		},
	}

	marshalled, err := json.Marshal(request)
	assert.NoError(t, err)
	assert.Contains(t, string(marshalled), `"payment_method_configuration":{"card":{"store_payment_details":"enabled"}}`)
}

// Deserializes the 201 examples of POST /payment-sessions/{id}/submit and POST /payment-sessions/complete.
func TestPaymentSessionPaymentResponse_DeserializesSwagger201Examples(t *testing.T) {
	cases := []struct {
		name     string
		body     string
		expected PaymentSessionPaymentResponse
	}{
		{
			name: "submit approved",
			body: `{"id":"pay_mbabizu24mvu3mela5njyhpit4","status":"Approved","type":"card"}`,
			expected: PaymentSessionPaymentResponse{
				Id: "pay_mbabizu24mvu3mela5njyhpit4", Status: "Approved", Type: CardPMT,
			},
		},
		{
			name: "submit declined",
			body: `{"id":"pay_mbabizu24mvu3mela5njyhpit4","status":"Declined","type":"card","decline_reason":"insufficient_funds"}`,
			expected: PaymentSessionPaymentResponse{
				Id: "pay_mbabizu24mvu3mela5njyhpit4", Status: "Declined", Type: CardPMT, DeclineReason: "insufficient_funds",
			},
		},
		{
			name: "complete approved",
			body: `{"id":"pay_mbabizu24mvu3mela5njyhpit4","status":"Approved","type":"card",` +
				`"payment_session_id":"ps_2Un6I6lRpIAiIEwQIyxWVnV9CqQ",` +
				`"payment_session_secret":"pss_9823241e-2cec-4c98-b23d-7b29ow4e2e34"}`,
			expected: PaymentSessionPaymentResponse{
				Id: "pay_mbabizu24mvu3mela5njyhpit4", Status: "Approved", Type: CardPMT,
				PaymentSessionId:     "ps_2Un6I6lRpIAiIEwQIyxWVnV9CqQ",
				PaymentSessionSecret: "pss_9823241e-2cec-4c98-b23d-7b29ow4e2e34",
			},
		},
		{
			name: "complete declined",
			body: `{"id":"pay_mbabizu24mvu3mela5njyhpit4","status":"Declined","type":"card","decline_reason":"insufficient_funds"}`,
			expected: PaymentSessionPaymentResponse{
				Id: "pay_mbabizu24mvu3mela5njyhpit4", Status: "Declined", Type: CardPMT, DeclineReason: "insufficient_funds",
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var response PaymentSessionPaymentResponse
			assert.NoError(t, json.Unmarshal([]byte(tc.body), &response))
			assert.Equal(t, tc.expected, response)
		})
	}
}
