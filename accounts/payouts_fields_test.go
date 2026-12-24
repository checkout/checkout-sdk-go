package accounts

import (
	"encoding/json"
	stderrors "errors"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/checkout/checkout-sdk-go/v3/common"
	"github.com/checkout/checkout-sdk-go/v3/errors"
)

// Verifies CurrencySchedule aligned with the 2026-08-05 Checkout.com swagger delta:
// balance_minimum and carry_forward_enabled (SaaS seller ISV variant) plus
// payment_instrument_id on both the update request and the retrieve response.

func TestCurrencySchedule_MarshalNewFieldsPresentWhenSet(t *testing.T) {
	balanceMinimum := int64(500)
	carryForward := false

	schedule := CurrencySchedule{
		Enabled:             true,
		Threshold:           100,
		PaymentInstrumentId: "ppi_w4jelhppmfiufdnatam37wrfc4",
		BalanceMinimum:      &balanceMinimum,
		CarryForwardEnabled: &carryForward,
		Recurrence:          NewScheduleFrequencyWeeklyRequest([]DaySchedule{Monday}),
	}

	marshalled, err := json.Marshal(schedule)
	assert.NoError(t, err)
	body := string(marshalled)
	assert.Contains(t, body, `"payment_instrument_id":"ppi_w4jelhppmfiufdnatam37wrfc4"`)
	assert.Contains(t, body, `"balance_minimum":500`)
	assert.Contains(t, body, `"carry_forward_enabled":false`)
}

func TestCurrencySchedule_MarshalNewFieldsAbsentWhenUnset(t *testing.T) {
	schedule := CurrencySchedule{
		Enabled:    true,
		Threshold:  100,
		Recurrence: NewScheduleFrequencyDailyRequest(),
	}

	marshalled, err := json.Marshal(schedule)
	assert.NoError(t, err)
	body := string(marshalled)
	assert.NotContains(t, body, "payment_instrument_id")
	assert.NotContains(t, body, "balance_minimum")
	assert.NotContains(t, body, "carry_forward_enabled")
}

func TestPayoutSchedule_UnmarshalNewFieldsPresent(t *testing.T) {
	payload := `{
		"GBP": {
			"enabled": true,
			"threshold": 100,
			"balance_minimum": 500,
			"carry_forward_enabled": true,
			"payment_instrument_id": "ppi_w4jelhppmfiufdnatam37wrfc4",
			"recurrence": {
				"frequency": "weekly",
				"by_day": ["monday"]
			}
		},
		"_links": {
			"self": {
				"href": "https://api.checkout.com/accounts/entities/ent_wxglze3wwywujg4nna5fb7ldli"
			}
		}
	}`

	var schedule PayoutSchedule
	assert.NoError(t, json.Unmarshal([]byte(payload), &schedule))

	gbp := schedule.Currency["GBP"]
	assert.True(t, gbp.Enabled)
	assert.Equal(t, 100, gbp.Threshold)
	assert.Equal(t, "ppi_w4jelhppmfiufdnatam37wrfc4", gbp.PaymentInstrumentId)
	if assert.NotNil(t, gbp.BalanceMinimum) {
		assert.Equal(t, int64(500), *gbp.BalanceMinimum)
	}
	if assert.NotNil(t, gbp.CarryForwardEnabled) {
		assert.True(t, *gbp.CarryForwardEnabled)
	}
}

func TestPayoutSchedule_UnmarshalNewFieldsAbsent(t *testing.T) {
	payload := `{
		"USD": {
			"enabled": true,
			"threshold": 100,
			"recurrence": {
				"frequency": "monthly",
				"by_month_day": [1, 15]
			}
		},
		"_links": {}
	}`

	var schedule PayoutSchedule
	assert.NoError(t, json.Unmarshal([]byte(payload), &schedule))

	usd := schedule.Currency["USD"]
	assert.Empty(t, usd.PaymentInstrumentId)
	assert.Nil(t, usd.BalanceMinimum)
	assert.Nil(t, usd.CarryForwardEnabled)
}

// The OpenAPI spec (GetScheduleResponse / GetScheduleResponseIsv) nests enabled, threshold,
// balance_minimum, carry_forward_enabled and payment_instrument_id under "recurrence", with the
// frequency under an inner "schedule" object. The tests above use the flat shape this SDK has
// always decoded. Both shapes decode into the same CurrencySchedule.

func TestPayoutSchedule_UnmarshalNestedShape(t *testing.T) {
	balanceMinimum := int64(500)
	carryForward := true
	cases := []struct {
		name     string
		payload  string
		currency common.Currency
		want     CurrencySchedule
	}{
		{
			name: "standard, spec example",
			payload: `{
				"GBP": {
					"recurrence": {
						"enabled": true,
						"threshold": 100,
						"payment_instrument_id": "ppi_w4jelhppmfiufdnatam37wrfc4",
						"schedule": {"frequency": "weekly", "by_day": ["monday"]}
					},
					"_links": {"self": {"href": "https://api.checkout.com/accounts/entities/ent_wxglze3wwywujg4nna5fb7ldli"}}
				}
			}`,
			currency: common.GBP,
			want: CurrencySchedule{
				Enabled:             true,
				Threshold:           100,
				PaymentInstrumentId: "ppi_w4jelhppmfiufdnatam37wrfc4",
				Recurrence:          NewScheduleFrequencyWeeklyRequest([]DaySchedule{Monday}),
			},
		},
		{
			name: "SaaS seller, spec example",
			payload: `{
				"GBP": {
					"recurrence": {
						"enabled": true,
						"threshold": 100,
						"balance_minimum": 500,
						"carry_forward_enabled": true,
						"payment_instrument_id": "ppi_w4jelhppmfiufdnatam37wrfc4",
						"schedule": {"frequency": "weekly", "by_day": ["monday"]}
					}
				},
				"_links": {"self": {"href": "https://api.checkout.com/accounts/entities/ent_wxglze3wwywujg4nna5fb7ldli"}}
			}`,
			currency: common.GBP,
			want: CurrencySchedule{
				Enabled:             true,
				Threshold:           100,
				PaymentInstrumentId: "ppi_w4jelhppmfiufdnatam37wrfc4",
				BalanceMinimum:      &balanceMinimum,
				CarryForwardEnabled: &carryForward,
				Recurrence:          NewScheduleFrequencyWeeklyRequest([]DaySchedule{Monday}),
			},
		},
		{
			name:     "daily",
			payload:  `{"USD": {"recurrence": {"enabled": true, "threshold": 1000, "schedule": {"frequency": "daily"}}}}`,
			currency: common.USD,
			want:     CurrencySchedule{Enabled: true, Threshold: 1000, Recurrence: NewScheduleFrequencyDailyRequest()},
		},
		{
			name:     "monthly",
			payload:  `{"EUR": {"recurrence": {"enabled": false, "schedule": {"frequency": "monthly", "by_month_day": [1, 15]}}}}`,
			currency: common.EUR,
			want:     CurrencySchedule{Recurrence: NewScheduleFrequencyMonthlyRequest([]int{1, 15})},
		},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			var schedule PayoutSchedule
			assert.NoError(t, json.Unmarshal([]byte(tc.payload), &schedule))
			assert.Len(t, schedule.Currency, 1)
			assert.Equal(t, tc.want, schedule.Currency[tc.currency])
		})
	}
}

func TestPayoutSchedule_UnmarshalBothShapesToTheSameValues(t *testing.T) {
	flat := `{
		"GBP": {
			"enabled": true,
			"threshold": 100,
			"balance_minimum": 500,
			"carry_forward_enabled": false,
			"payment_instrument_id": "ppi_w4jelhppmfiufdnatam37wrfc4",
			"recurrence": {"frequency": "monthly", "by_month_day": [1, 16]}
		},
		"USD": {"enabled": true, "threshold": 10, "recurrence": {"frequency": "daily"}},
		"_links": {"self": {"href": "https://api.checkout.com/accounts/entities/ent_wxglze3wwywujg4nna5fb7ldli"}}
	}`
	nested := `{
		"GBP": {
			"recurrence": {
				"enabled": true,
				"threshold": 100,
				"balance_minimum": 500,
				"carry_forward_enabled": false,
				"payment_instrument_id": "ppi_w4jelhppmfiufdnatam37wrfc4",
				"schedule": {"frequency": "monthly", "by_month_day": [1, 16]}
			}
		},
		"USD": {"enabled": true, "threshold": 10, "recurrence": {"frequency": "daily"}},
		"_links": {"self": {"href": "https://api.checkout.com/accounts/entities/ent_wxglze3wwywujg4nna5fb7ldli"}}
	}`

	var fromFlat, fromNested PayoutSchedule
	assert.NoError(t, json.Unmarshal([]byte(flat), &fromFlat))
	assert.NoError(t, json.Unmarshal([]byte(nested), &fromNested))

	assert.Len(t, fromNested.Currency, 2)
	assert.Equal(t, fromFlat.Currency, fromNested.Currency)
	assert.Equal(t, fromFlat.Links, fromNested.Links)
	assert.Equal(t, NewScheduleFrequencyMonthlyRequest([]int{1, 16}), fromNested.Currency[common.GBP].Recurrence)
	assert.Equal(t, NewScheduleFrequencyDailyRequest(), fromNested.Currency[common.USD].Recurrence)
}

func TestPayoutSchedule_UnmarshalRefusesAScheduleWithoutAKnownFrequency(t *testing.T) {
	payloads := map[string]string{
		"nested, unknown frequency":   `{"GBP": {"recurrence": {"enabled": true, "schedule": {"frequency": "yearly"}}}}`,
		"nested, no frequency":        `{"GBP": {"recurrence": {"enabled": true, "schedule": {"by_day": ["monday"]}}}}`,
		"nested, schedule not object": `{"GBP": {"recurrence": {"enabled": true, "schedule": "weekly"}}}`,
		"flat, unknown frequency":     `{"GBP": {"enabled": true, "recurrence": {"frequency": "yearly"}}}`,
		"flat, no recurrence":         `{"GBP": {"enabled": true, "threshold": 100}}`,
		"nested, threshold not int":   `{"GBP": {"recurrence": {"threshold": 1e99, "schedule": {"frequency": "daily"}}}}`,
	}
	for name, payload := range payloads {
		payload := payload
		t.Run(name, func(t *testing.T) {
			var schedule PayoutSchedule
			assert.Error(t, json.Unmarshal([]byte(payload), &schedule))
		})
	}
}

func TestPayoutSchedule_UnmarshalNestedShapeReadsTheFieldsUnderRecurrence(t *testing.T) {
	payload := `{"GBP": {"enabled": true, "threshold": 5, "recurrence": {"threshold": 100, "schedule": {"frequency": "daily"}}}}`

	var schedule PayoutSchedule
	assert.NoError(t, json.Unmarshal([]byte(payload), &schedule))

	assert.Equal(t, CurrencySchedule{Threshold: 100, Recurrence: NewScheduleFrequencyDailyRequest()}, schedule.Currency[common.GBP])
}

// TestPayoutSchedule_UnmarshalNestedShapeReturnsItsDecodingError checks that a nested schedule
// whose fields cannot be decoded returns that error, not an unsupported frequency.
func TestPayoutSchedule_UnmarshalNestedShapeReturnsItsDecodingError(t *testing.T) {
	payload := `{"GBP": {"recurrence": {"threshold": 1e99, "schedule": {"frequency": "daily"}}}}`

	var schedule PayoutSchedule
	err := json.Unmarshal([]byte(payload), &schedule)

	var typeErr *json.UnmarshalTypeError
	assert.True(t, stderrors.As(err, &typeErr), "got %T: %v", err, err)
}

// TestPayoutSchedule_UnmarshalFlatShapeKeepsItsDecodingErrors checks that a flat recurrence that
// cannot be decoded returns the JSON error it always has.
func TestPayoutSchedule_UnmarshalFlatShapeKeepsItsDecodingErrors(t *testing.T) {
	payloads := map[string]string{
		"recurrence not an object": `{"GBP": {"enabled": true, "recurrence": "weekly"}}`,
		"frequency not a string":   `{"GBP": {"enabled": true, "recurrence": {"frequency": 7}}}`,
	}
	for name, payload := range payloads {
		payload := payload
		t.Run(name, func(t *testing.T) {
			var schedule PayoutSchedule
			err := json.Unmarshal([]byte(payload), &schedule)

			var typeErr *json.UnmarshalTypeError
			assert.True(t, stderrors.As(err, &typeErr), "got %T: %v", err, err)
		})
	}
}

// TestPayoutSchedule_UnmarshalFlatRecurrenceWithAFrequencyStaysFlat checks that a recurrence with
// its own frequency is read as the flat shape, whatever other keys it holds.
func TestPayoutSchedule_UnmarshalFlatRecurrenceWithAFrequencyStaysFlat(t *testing.T) {
	payload := `{"GBP": {"enabled": true, "threshold": 5, "recurrence": {"enabled": false, "frequency": "daily", "schedule": {"frequency": "weekly", "by_day": ["monday"]}}}}`

	var schedule PayoutSchedule
	assert.NoError(t, json.Unmarshal([]byte(payload), &schedule))

	assert.Equal(t, CurrencySchedule{Enabled: true, Threshold: 5, Recurrence: NewScheduleFrequencyDailyRequest()}, schedule.Currency[common.GBP])
}

// CurrencySchedule stays usable as a map key and with ==, as it always has been.
var _ = map[CurrencySchedule]bool{}

// TestPayoutSchedule_UnmarshalFlatShapeIgnoresOtherRecurrenceKeys checks that keys of a flat
// recurrence other than its frequency and days are ignored, as they always have been.
func TestPayoutSchedule_UnmarshalFlatShapeIgnoresOtherRecurrenceKeys(t *testing.T) {
	payload := `{"USD": {"enabled": true, "recurrence": {"frequency": "daily", "enabled": 5, "threshold": "x", "_links": 1}}}`

	var schedule PayoutSchedule
	assert.NoError(t, json.Unmarshal([]byte(payload), &schedule))

	assert.Equal(t, CurrencySchedule{Enabled: true, Recurrence: NewScheduleFrequencyDailyRequest()}, schedule.Currency[common.USD])
}

func TestPayoutSchedule_UnmarshalFlatRecurrenceWithoutAFrequencyIsUnsupported(t *testing.T) {
	var schedule PayoutSchedule
	err := json.Unmarshal([]byte(`{"USD": {"recurrence": {"enabled": 88}}}`), &schedule)

	assert.Equal(t, errors.UnsupportedTypeError("payout frequency unsupported"), err)
}

// TestPayoutSchedule_UnmarshalIgnoresTheLinksOfACurrency checks that links inside a currency
// object, whatever their shape, do not affect decoding.
func TestPayoutSchedule_UnmarshalIgnoresTheLinksOfACurrency(t *testing.T) {
	for _, links := range []string{`5`, `[]`, `"x"`, `{"self": [{"href": "x"}]}`, `{"self": {"href": 5}}`} {
		links := links
		t.Run(links, func(t *testing.T) {
			payload := `{"USD": {"enabled": true, "recurrence": {"frequency": "daily"}, "_links": ` + links + `}}`

			var schedule PayoutSchedule
			assert.NoError(t, json.Unmarshal([]byte(payload), &schedule))

			assert.Equal(t, CurrencySchedule{Enabled: true, Recurrence: NewScheduleFrequencyDailyRequest()}, schedule.Currency[common.USD])
		})
	}
}

// TestPayoutSchedule_UnmarshalAScheduleThatIsNotAnObjectIsUnsupported checks that a recurrence
// without a frequency whose schedule is not an object gives the unsupported frequency error, as
// it always has.
func TestPayoutSchedule_UnmarshalAScheduleThatIsNotAnObjectIsUnsupported(t *testing.T) {
	for _, value := range []string{`[1, 15]`, `"daily"`, `5`, `true`} {
		value := value
		t.Run(value, func(t *testing.T) {
			var schedule PayoutSchedule
			err := json.Unmarshal([]byte(`{"USD": {"recurrence": {"schedule": `+value+`}}}`), &schedule)

			assert.Equal(t, errors.UnsupportedTypeError("payout frequency unsupported"), err)
		})
	}
}
