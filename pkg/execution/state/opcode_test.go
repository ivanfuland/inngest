package state

import (
	"testing"

	"github.com/inngest/inngest/pkg/enums"
	"github.com/stretchr/testify/require"
)

// TestDeferAddOpts pins down the first real behavior of OpcodeDeferAdd:
// the SDK emits a GeneratorOpcode whose Opts field carries the target
// companion ID and the user input passed to `step.defer(...)`, and the
// executor needs a typed accessor to read them.
//
// This mirrors the pattern used by every other opcode with options —
// see InvokeFunctionOpts(), WaitForEventOpts(), SignalOpts() in opcode.go.
//
// To make this pass:
//  1. Add a DeferAddOpts struct with `companion_id` and `input` JSON fields.
//  2. Add an UnmarshalAny method on it (copy the shape of InvokeFunctionOpts).
//  3. Add a DeferAddOpts() method on GeneratorOpcode that parses g.Opts.
func TestDeferAddOpts(t *testing.T) {
	g := GeneratorOpcode{
		Op: enums.OpcodeDeferAdd,
		ID: "deferred-step",
		Opts: map[string]any{
			"companion_id": "score",
			"input":        map[string]any{"user_id": "u_123"},
		},
	}

	opts, err := g.DeferAddOpts()
	require.NoError(t, err)
	require.Equal(t, "score", opts.CompanionID)
	require.JSONEq(t, `{"user_id":"u_123"}`, string(opts.Input))
}

func TestDeferCancelOpts(t *testing.T) {
	g := GeneratorOpcode{
		Op: enums.OpcodeDeferCancel,
		ID: "deferred-step",
		Opts: map[string]any{
			"companion_id":     "score",
			"target_hashed_id": "1bbc125d9bcd5b2a07d7d2ea2f0bb42cc721268b",
		},
	}

	opts, err := g.DeferCancelOpts()
	require.NoError(t, err)
	require.Equal(t, "score", opts.CompanionID)
	require.Equal(t, "1bbc125d9bcd5b2a07d7d2ea2f0bb42cc721268b", opts.TargetHashedID)
}
