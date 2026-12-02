package payments

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

// processingSettingsAllProperties sets every ProcessingSettings property, using the
// PaymentRequestProcessing property examples from the spec where it has one.
const processingSettingsAllProperties = `{
	"order_id":"123456789",
	"tax_amount":3000,
	"surcharge_amount":200,
	"discount_amount":10,
	"duty_amount":20,
	"shipping_amount":300,
	"shipping_tax_amount":100,
	"aft":true,
	"preferred_scheme":"visa",
	"merchant_initiated_reason":"Delayed_charge",
	"campaign_id":12345,
	"product_type":"QR Code",
	"open_id":"oUpF8uMuAJO_M2pxb1Q9zNjWeS6o",
	"original_order_amount":10,
	"receipt_id":"10",
	"terminal_type":"WEB",
	"os_type":"ANDROID",
	"invoice_id":"INV-1",
	"brand_name":"Acme Corporation",
	"locale":"en-US",
	"shipping_preference":"no_shipping",
	"user_action":"pay_now",
	"set_transaction_context":[{"key":"value"}],
	"airline_data":[{"ticket":{"number":"045-21351455613"}}],
	"accommodation_data":[{"name":"Grand Hotel"}],
	"otp_value":"123456",
	"purchase_country":"GB",
	"custom_payment_method_ids":["promo_1"],
	"merchant_callback_url":"https://merchant.example/callback",
	"shipping_delay":5,
	"shipping_info":"standard",
	"line_of_business":"Flights",
	"pan_preference":"fpan",
	"service_type":"standard",
	"provision_network_token":false,
	"senderInformation":{"reference":"ref-1","firstName":"John","lastName":"Smith"},
	"purpose":"donations",
	"dlocal":{"country":"BR","payer":{"name":"John Smith","email":"john@example.com","document":"123"},"installments":{"count":"3"}},
	"partner_customer_risk_data":{"key":"risk_key","value":"risk_value"},
	"affiliate_id":"AFF123",
	"affiliate_url":"https://affiliate.example",
	"partner_code":"123456",
	"scheme_transaction_link_id":"MTL-XYZ-789",
	"aggregator":{"sub_merchant_id":"sub_1","aggregator_id_visa":"visa_1","aggregator_id_mc":"mc_1"},
	"card_type":"credit",
	"foreign_retailer_amount":500,
	"reconciliation_id":"recon_1"
}`

func TestProcessingSettings_AllPropertiesRoundtrip(t *testing.T) {
	var settings ProcessingSettings
	assert.NoError(t, json.Unmarshal([]byte(processingSettingsAllProperties), &settings))

	// The payload must name every json key of the struct, so a new property cannot be
	// added without being covered here.
	var payload map[string]interface{}
	assert.NoError(t, json.Unmarshal([]byte(processingSettingsAllProperties), &payload))
	settingsType := reflect.TypeOf(settings)
	for i := 0; i < settingsType.NumField(); i++ {
		key := strings.Split(settingsType.Field(i).Tag.Get("json"), ",")[0]
		_, present := payload[key]
		assert.True(t, present, "payload is missing %q", key)
	}
	assert.Equal(t, settingsType.NumField(), len(payload))

	assert.Equal(t, "123456789", settings.OrderId)
	assert.Equal(t, 3000.0, settings.TaxAmount)
	assert.Equal(t, int64(200), settings.SurchargeAmount)
	assert.Equal(t, PreferredSchema("visa"), settings.PreferredScheme)
	assert.Equal(t, "en-US", settings.Locale)
	assert.NotNil(t, settings.ProvisionNetworkToken)
	assert.False(t, *settings.ProvisionNetworkToken)
	assert.Equal(t, "045-21351455613", settings.AirlineData[0].Ticket.Number)
	assert.Equal(t, "visa_1", settings.Aggregator.AggregatorIdVisa)
	assert.Equal(t, ProcessingCardType("credit"), settings.CardType)
	assert.Equal(t, int64(500), settings.ForeignRetailerAmount)
	assert.Equal(t, "recon_1", settings.ReconciliationId)

	body, err := json.Marshal(settings)
	assert.NoError(t, err)
	assert.JSONEq(t, processingSettingsAllProperties, string(body))
}
