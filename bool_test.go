package checkout

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestBool(t *testing.T) {
	f := Bool(false)
	tr := Bool(true)

	assert.NotNil(t, f)
	assert.False(t, *f)
	assert.NotNil(t, tr)
	assert.True(t, *tr)
	assert.NotSame(t, Bool(true), Bool(true))
}
