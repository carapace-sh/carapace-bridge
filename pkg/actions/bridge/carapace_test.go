package bridge

import (
	"testing"

	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace/pkg/assert"
)

// exceeding maxDelegationDepth returns an error message instead of spawning
// another completion process (carapace-bin#4041: unbounded bridge recursion
// fork-bombed the system)
func TestGuardDelegation(t *testing.T) {
	expected := carapace.ActionMessage("completion delegation too deep")

	assert.Equal(t,
		expected.Invoke(carapace.Context{}),
		ActionCarapace("somecommand", "somearg").Invoke(carapace.Context{Env: []string{"CARAPACE_DEPTH=32"}}),
	)
	assert.Equal(t,
		expected.Invoke(carapace.Context{}),
		ActionCarapaceBin("somecommand", "somearg").Invoke(carapace.Context{Env: []string{"CARAPACE_DEPTH=32"}}),
	)
	assert.Equal(t,
		expected.Invoke(carapace.Context{}),
		ActionMacro("somecommand", "somemacro").Invoke(carapace.Context{Env: []string{"CARAPACE_DEPTH=32"}}),
	)
}
