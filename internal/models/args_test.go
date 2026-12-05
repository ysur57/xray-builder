package models_test

import (
	"testing"

	"xray-builder/internal/models"

	"github.com/stretchr/testify/require"
)

func TestParseArgs_Validate(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		expectedError error
		name          string
		input         models.Args
	}{
		{
			name:          "empty args",
			input:         models.Args{},
			expectedError: models.ErrMissingSubcommand,
		},
		{
			name: "user is required",
			input: models.Args{
				Share: &models.ShareArgs{Format: "link", Dest: "example.com:443"},
				User:  "",
			},
			expectedError: models.ErrUserIsRequired,
		},
		{
			name: "invalid share format",
			input: models.Args{
				Share: &models.ShareArgs{Format: "invalid", Dest: "example.com:443"},
				User:  "user",
			},
			expectedError: models.ErrInvalidShareFormat,
		},
		// TODO: more data
		// {
		// 	name: "invalid dest",
		// 	input: models.Args{
		// 		Share: &models.ShareArgs{Format: "link", Dest: "invalid_url"},
		// 		User:  "user",
		// 	},
		// 	expectedError: models.ErrInvalidDest,
		// },
		{
			name: "dry run without mutation",
			input: models.Args{
				Share:  &models.ShareArgs{Format: "link", Dest: "valid"},
				DryRun: true,
				User:   "user",
			},
			expectedError: models.ErrDryRunRequiresMutation,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			err := tc.input.Validate()
			require.ErrorIs(t, tc.expectedError, err)
		})
	}
}
