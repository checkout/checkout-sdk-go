package nas

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/checkout/checkout-sdk-go/v3/common"
)

// Marketplace is deprecated in favour of AmountAllocations. These tests pin that the deprecated field
// still serializes exactly as before and that both fields carry the same sub-entity allocation.

func TestPaymentRequest_DeprecatedMarketplaceSerializesUnchanged(t *testing.T) {
	request := PaymentRequest{
		Amount:   10,
		Currency: common.GBP,
		Marketplace: &common.MarketplaceData{
			SubEntityId: "ent_ocw5i74vowfg2edpy66izhts2u",
			SubEntities: []common.AmountAllocations{{Id: "ent_ocw5i74vowfg2edpy66izhts2u", Amount: 10}},
		},
	}

	marshalled, err := json.Marshal(request)
	assert.NoError(t, err)
	assert.Equal(t, `{"currency":"GBP","amount":10,"payment_plan":{},"merchant_initiated":false,"capture":false,`+
		`"marketplace":{"sub_entity_id":"ent_ocw5i74vowfg2edpy66izhts2u",`+
		`"sub_entities":[{"id":"ent_ocw5i74vowfg2edpy66izhts2u","amount":10}]}}`, string(marshalled))
	assert.NotContains(t, string(marshalled), "amount_allocations")
}

func TestPaymentRequest_AmountAllocationsSerializesWithoutMarketplace(t *testing.T) {
	request := PaymentRequest{
		Amount:   10,
		Currency: common.GBP,
		AmountAllocations: []common.AmountAllocations{
			{Id: "ent_ocw5i74vowfg2edpy66izhts2u", Amount: 10, Reference: "ORD-5023-4E89"},
		},
	}

	marshalled, err := json.Marshal(request)
	assert.NoError(t, err)
	assert.Contains(t, string(marshalled),
		`"amount_allocations":[{"id":"ent_ocw5i74vowfg2edpy66izhts2u","amount":10,"reference":"ORD-5023-4E89"}]`)
	assert.NotContains(t, string(marshalled), "marketplace")

	var roundtrip PaymentRequest
	assert.NoError(t, json.Unmarshal(marshalled, &roundtrip))
	assert.Equal(t, request.AmountAllocations, roundtrip.AmountAllocations)
	assert.Nil(t, roundtrip.Marketplace)
}

func TestCaptureRequest_MarketplaceAndAmountAllocationsSerialize(t *testing.T) {
	marshalled, err := json.Marshal(CaptureRequest{
		Amount:      10,
		Marketplace: &common.MarketplaceData{SubEntityId: "ent_ocw5i74vowfg2edpy66izhts2u"},
	})
	assert.NoError(t, err)
	assert.Equal(t, `{"amount":10,"marketplace":{"sub_entity_id":"ent_ocw5i74vowfg2edpy66izhts2u"}}`, string(marshalled))

	marshalled, err = json.Marshal(CaptureRequest{
		Amount:            10,
		CaptureType:       FinalCaptureType,
		AmountAllocations: []common.AmountAllocations{{Id: "ent_ocw5i74vowfg2edpy66izhts2u", Amount: 10}},
	})
	assert.NoError(t, err)
	assert.Equal(t, `{"amount":10,"capture_type":"Final",`+
		`"amount_allocations":[{"id":"ent_ocw5i74vowfg2edpy66izhts2u","amount":10}]}`, string(marshalled))
}

func TestGetPaymentResponse_MarketplaceAndAmountAllocationsReadTheSameAllocation(t *testing.T) {
	// Shape returned by GET /payments/{id} for a payment allocated to a sub-entity.
	payload := `{"id":"pay_mbabizu24mvu3mela5njyhpit4",` +
		`"marketplace":{"sub_entity_id":"ent_ocw5i74vowfg2edpy66izhts2u",` +
		`"sub_entities":[{"amount":10,"id":"ent_ocw5i74vowfg2edpy66izhts2u"}]},` +
		`"amount_allocations":[{"amount":10,"id":"ent_ocw5i74vowfg2edpy66izhts2u"}]}`

	var response GetPaymentResponse
	assert.NoError(t, json.Unmarshal([]byte(payload), &response))
	assert.Equal(t, "pay_mbabizu24mvu3mela5njyhpit4", response.Id)
	assert.Equal(t, []common.AmountAllocations{{Id: "ent_ocw5i74vowfg2edpy66izhts2u", Amount: 10}}, response.AmountAllocations)
	if assert.NotNil(t, response.Marketplace) {
		assert.Equal(t, "ent_ocw5i74vowfg2edpy66izhts2u", response.Marketplace.SubEntityId)
		assert.Equal(t, response.AmountAllocations, response.Marketplace.SubEntities)
		assert.Equal(t, response.AmountAllocations[0].Id, response.Marketplace.SubEntityId)
	}
}
