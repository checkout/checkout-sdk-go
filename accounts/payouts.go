package accounts

import (
	"bytes"
	"encoding/json"

	"github.com/checkout/checkout-sdk-go/v3/common"
	"github.com/checkout/checkout-sdk-go/v3/errors"
)

// Frequency indicates how often funds should be paid out to a sub-entity.
type Frequency string

const (
	// Weekly pays out on the configured days of the week. SaaS seller (ISV)
	// sub-entities accept working days only, Monday to Friday: a schedule set
	// to a Saturday or Sunday is rejected. Standard sub-entities accept any day.
	Weekly Frequency = "weekly"
	// Daily pays out every day for standard sub-entities. For SaaS seller (ISV)
	// sub-entities it runs on working days only, Monday to Friday, with no
	// payout at weekends, based on the available balance as of 00:00 in the
	// sub-entity's time zone.
	Daily Frequency = "daily"
	// Monthly pays out on the configured days of the month. Standard
	// sub-entities accept any day from 1 to 28. SaaS seller (ISV) sub-entities
	// accept only these combinations, in any order: [1], [15], [1, 15] or [1, 16].
	Monthly Frequency = "monthly"
)

// DaySchedule is a day of the week on which a weekly payout takes place. SaaS seller (ISV)
// sub-entities accept Monday to Friday only.
type DaySchedule string

const (
	// Monday is the value "monday".
	Monday DaySchedule = "monday"
	// Tuesday is the value "tuesday".
	Tuesday DaySchedule = "tuesday"
	// Wednesday is the value "wednesday".
	Wednesday DaySchedule = "wednesday"
	// Thursday is the value "thursday".
	Thursday DaySchedule = "thursday"
	// Friday is the value "friday".
	Friday DaySchedule = "friday"
	// Saturday is the value "saturday"; not accepted for SaaS seller (ISV) sub-entities.
	Saturday DaySchedule = "saturday"
	// Sunday is the value "sunday"; not accepted for SaaS seller (ISV) sub-entities.
	Sunday DaySchedule = "sunday"
)

type (
	// Recurrence is how often a payout takes place. Its values are made by
	// NewScheduleFrequencyDailyRequest, NewScheduleFrequencyWeeklyRequest and
	// NewScheduleFrequencyMonthlyRequest.
	Recurrence interface {
		// GetSchedule returns the frequency of the recurrence.
		GetSchedule() Frequency
	}

	scheduleFrequencyDaily struct {
		Frequency
	}

	scheduleFrequencyWeekly struct {
		Frequency
		// ByDay is the day or days of the week the payout should take place.
		// [Required]
		ByDay []DaySchedule `json:"by_day,omitempty"`
	}

	scheduleFrequencyMonthly struct {
		Frequency
		// ByMonthDay is the day or days of the month the payout should take place. SaaS seller
		// (ISV) sub-entities accept only [1], [15], [1, 15] or [1, 16], in any order.
		// [Required]
		// min 1
		// max 28
		ByMonthDay []int `json:"by_month_day,omitempty"`
	}
)

// NewScheduleFrequencyDailyRequest returns the Recurrence of a daily payout.
func NewScheduleFrequencyDailyRequest() scheduleFrequencyDaily {
	return scheduleFrequencyDaily{
		Frequency: Daily,
	}
}

// NewScheduleFrequencyWeeklyRequest returns the Recurrence of a weekly payout on days (by_day).
func NewScheduleFrequencyWeeklyRequest(days []DaySchedule) scheduleFrequencyWeekly {
	return scheduleFrequencyWeekly{
		Frequency: Weekly,
		ByDay:     days,
	}
}

// NewScheduleFrequencyMonthlyRequest returns the Recurrence of a monthly payout on the days of the
// month in days (by_month_day).
func NewScheduleFrequencyMonthlyRequest(days []int) scheduleFrequencyMonthly {
	return scheduleFrequencyMonthly{
		Frequency:  Monthly,
		ByMonthDay: days,
	}
}

func (s scheduleFrequencyDaily) GetSchedule() Frequency {
	return s.Frequency
}

func (s scheduleFrequencyWeekly) GetSchedule() Frequency {
	return s.Frequency
}

func (s scheduleFrequencyMonthly) GetSchedule() Frequency {
	return s.Frequency
}

type (
	// CurrencySchedule is the payout schedule of one currency: the value sent for that currency in
	// PUT /accounts/entities/{id}/payout-schedules, and the value read for it from the GET response.
	CurrencySchedule struct {
		// Enabled indicates whether the payout schedule is enabled.
		// [Optional]
		Enabled bool `json:"enabled,omitempty"`
		// Threshold is the minimum available balance, in the minor units of the schedule's
		// currency, required for a payout to take place. If the balance is below it, no payout
		// instruction is sent. Defaults to 0 if not set.
		// [Optional]
		Threshold int `json:"threshold,omitempty"`
		// PaymentInstrumentId is the ID of the platforms payment instrument used
		// as the payout destination for this schedule. Optional for SaaS seller
		// (ISV) schedules; if included, it must reference a verified payment
		// instrument, otherwise the request fails.
		// [Optional]
		PaymentInstrumentId string `json:"payment_instrument_id,omitempty"`
		// BalanceMinimum is the amount, in the minor units of the schedule's
		// currency, to retain in the sub-entity's available balance. Only the
		// funds above this are paid out, and no payout is generated if there are
		// none. Defaults to 0 if not set. SaaS seller (ISV) schedules only.
		// [Optional]
		// min 0
		BalanceMinimum *int64 `json:"balance_minimum,omitempty"`
		// CarryForwardEnabled indicates whether to carry forward any balance
		// below the configured minimum to the next payout. Always returned for
		// SaaS sellers, and defaults to false if not set. SaaS seller (ISV)
		// schedules only.
		// [Optional]
		CarryForwardEnabled *bool `json:"carry_forward_enabled,omitempty"`
		// Recurrence is how often the payout takes place: the result of
		// NewScheduleFrequencyDailyRequest, NewScheduleFrequencyWeeklyRequest or
		// NewScheduleFrequencyMonthlyRequest. Required if Enabled is true.
		// [Optional]
		Recurrence Recurrence `json:"recurrence,omitempty"`
	}

	// PayoutSchedule is the response of GET /accounts/entities/{id}/payout-schedules: the payout
	// schedule of each currency of a sub-entity.
	//
	// The specification nests enabled, threshold, balance_minimum, carry_forward_enabled and
	// payment_instrument_id under recurrence, with the frequency under recurrence.schedule; this
	// SDK has also always read them at the level of the currency, with the frequency in
	// recurrence. Both shapes give the same CurrencySchedule. Links inside a currency object
	// are not read; Links holds the links at the top level of the response.
	PayoutSchedule struct {
		// HttpMetadata is the HTTP metadata of the response.
		HttpMetadata common.HttpMetadata `json:"http_metadata,omitempty"`
		// Currency holds the payout schedule of each currency, by its ISO 4217 code.
		Currency map[common.Currency]CurrencySchedule
		// Links are the links of the response.
		Links map[string]common.Link `json:"_links"`
	}
)

// UnmarshalJSON reads every currency of the response, in either shape (see PayoutSchedule), and
// the links. A schedule whose frequency is missing or not daily, weekly or monthly is an error.
func (p *PayoutSchedule) UnmarshalJSON(data []byte) error {
	var currencies map[common.Currency]json.RawMessage
	if err := json.Unmarshal(data, &currencies); err != nil {
		return err
	}

	p.Currency = make(map[common.Currency]CurrencySchedule)
	for code, raw := range currencies {
		if code == "_links" {
			continue
		}
		schedule, err := unmarshalCurrencySchedule(raw)
		if err != nil {
			return err
		}
		p.Currency[code] = schedule
	}

	var links linksUnmarshaler
	if err := json.Unmarshal(data, &links); err != nil {
		return err
	}
	p.Links = links.Links

	return nil
}

// unmarshalCurrencySchedule reads the schedule of one currency. When its recurrence has no
// frequency of its own and its schedule is a JSON object (the shape of the specification), the fields
// are read from recurrence and the frequency from recurrence.schedule, and the fields at the level
// of the currency are not used; otherwise the fields are read at the level of the currency and the
// frequency from recurrence, as this SDK always has.
func unmarshalCurrencySchedule(raw json.RawMessage) (CurrencySchedule, error) {
	var currency currencyUnmarshaler
	if err := json.Unmarshal(raw, &currency); err != nil {
		return CurrencySchedule{}, err
	}
	schedule, frequency := CurrencySchedule(currency.currencyFields), currency.Recurrence

	if len(currency.Recurrence) > 0 {
		var shape recurrenceShape
		if err := json.Unmarshal(currency.Recurrence, &shape); err != nil {
			return CurrencySchedule{}, err
		}
		if shape.Frequency == nil && isObject(shape.Schedule) {
			var nested nestedRecurrenceUnmarshaler
			if err := json.Unmarshal(currency.Recurrence, &nested); err != nil {
				return CurrencySchedule{}, err
			}
			schedule, frequency = CurrencySchedule(nested.currencyFields), shape.Schedule
		}
	}

	recurrence, err := unmarshalRecurrence(frequency)
	if err != nil {
		return CurrencySchedule{}, err
	}
	schedule.Recurrence = recurrence
	return schedule, nil
}

// isObject reports whether raw is a JSON object.
func isObject(raw json.RawMessage) bool {
	trimmed := bytes.TrimLeft(raw, " \t\r\n")
	return len(trimmed) > 0 && trimmed[0] == '{'
}

// unmarshalRecurrence reads a frequency object into the Recurrence of its frequency. A frequency
// that is missing or not daily, weekly or monthly gives errors.UnsupportedTypeError; a value that
// is not a frequency object gives the JSON error.
func unmarshalRecurrence(raw json.RawMessage) (Recurrence, error) {
	var kind struct {
		Frequency Frequency `json:"frequency"`
	}
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &kind); err != nil {
			return nil, err
		}
	}

	switch kind.Frequency {
	case Daily:
		var recurrence scheduleFrequencyDaily
		err := json.Unmarshal(raw, &recurrence)
		return recurrence, err
	case Weekly:
		var recurrence scheduleFrequencyWeekly
		err := json.Unmarshal(raw, &recurrence)
		return recurrence, err
	case Monthly:
		var recurrence scheduleFrequencyMonthly
		err := json.Unmarshal(raw, &recurrence)
		return recurrence, err
	default:
		return nil, errors.UnsupportedTypeError("payout frequency unsupported")
	}
}

type (
	// currencyFields is CurrencySchedule without its methods, so that its fields other than
	// Recurrence decode with encoding/json while the unmarshalers below shadow Recurrence.
	currencyFields CurrencySchedule

	// currencyUnmarshaler reads a currency schedule with its fields at the level of the currency,
	// keeping its recurrence undecoded.
	currencyUnmarshaler struct {
		currencyFields
		Recurrence json.RawMessage `json:"recurrence,omitempty"`
	}

	// recurrenceShape reads only what tells the two shapes of a recurrence apart.
	recurrenceShape struct {
		Frequency *json.RawMessage `json:"frequency,omitempty"`
		Schedule  json.RawMessage  `json:"schedule,omitempty"`
	}

	// nestedRecurrenceUnmarshaler reads the fields of a schedule held in its recurrence (the shape
	// of the specification).
	nestedRecurrenceUnmarshaler struct {
		currencyFields
		Recurrence json.RawMessage `json:"recurrence,omitempty"`
	}

	linksUnmarshaler struct {
		Links map[string]common.Link `json:"_links"`
	}
)
