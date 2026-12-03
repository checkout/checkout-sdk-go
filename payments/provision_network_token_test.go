package payments

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
)

// provision_network_token defaults to true in the API, so false must reach the wire and an
// unset value must be omitted.
func TestProcessingSettings_ProvisionNetworkTokenWire(t *testing.T) {
	falseValue, trueValue := false, true

	cases := []struct {
		name     string
		value    *bool
		expected interface{}
		present  bool
	}{
		{name: "nil is omitted", value: nil, present: false},
		{name: "true is sent", value: &trueValue, expected: true, present: true},
		{name: "false is sent", value: &falseValue, expected: false, present: true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			body, err := json.Marshal(ProcessingSettings{ProvisionNetworkToken: tc.value})
			assert.NoError(t, err)

			var wire map[string]interface{}
			assert.NoError(t, json.Unmarshal(body, &wire))

			value, present := wire["provision_network_token"]
			assert.Equal(t, tc.present, present)
			if tc.present {
				assert.Equal(t, tc.expected, value)
			}
		})
	}
}

func TestProcessingSettings_ProvisionNetworkTokenRoundtrip(t *testing.T) {
	var settings ProcessingSettings
	assert.NoError(t, json.Unmarshal([]byte(`{"provision_network_token":false}`), &settings))
	assert.NotNil(t, settings.ProvisionNetworkToken)
	assert.False(t, *settings.ProvisionNetworkToken)

	body, err := json.Marshal(settings)
	assert.NoError(t, err)
	assert.Contains(t, string(body), `"provision_network_token":false`)

	var absent ProcessingSettings
	assert.NoError(t, json.Unmarshal([]byte(`{}`), &absent))
	assert.Nil(t, absent.ProvisionNetworkToken)
}
