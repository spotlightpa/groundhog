package groundhogapp_test

import (
	"strings"
	"testing"

	"github.com/earthboundkid/assert"
	"github.com/spotlightpa/groundhog/internal/groundhogapp"
)

func TestCLI(t *testing.T) {
	for _, tc := range []struct {
		in  string
		out int
	}{
		{"-h", 2},
		{"-blah", 2},
		{"-addr XYZ", 1},
	} {
		assert.Run(t, "", func(be assert.TB) {
			be.Equal(groundhogapp.CLI(strings.Fields(tc.in)), tc.out)
		})
	}
}
