package checkout

// Bool returns a pointer to the given bool. Use it to set optional boolean request fields,
// where nil means the field is not sent and the API applies its default, for example
// ProvisionNetworkToken: checkout.Bool(false).
func Bool(v bool) *bool {
	return &v
}
