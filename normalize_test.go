package didplc_test

import (
	"github.com/reiver/go-didplc"

	"testing"
)

func TestNormalize(t *testing.T) {

	tests := []struct{
		DID string
		Expected string
	}{
		{
			DID: "",
			Expected: "",
		},



		{
			DID: "apple",
			Expected: "",
		},
		{
			DID: "banana",
			Expected: "",
		},
		{
			DID: "cherry",
			Expected: "",
		},



		{
			DID: "did:once:one",
			Expected: "",
		},
		{
			DID: "did:twice:two",
			Expected: "",
		},
		{
			DID: "did:web:example.com",
			Expected: "",
		},



		// A DID method-name must be lower-case. Normalizing cannot fix that.
		{
			DID: "did:PLC:ewvi7nxzyoun6zhxrhs64oiz",
			Expected: "",
		},
		{
			DID: "DID:PLC:ewvi7nxzyoun6zhxrhs64oiz",
			Expected: "",
		},
		{
			DID: "did:Plc:ewvi7nxzyoun6zhxrhs64oiz",
			Expected: "",
		},



		// Already normalized.
		{
			DID: "did:plc:ewvi7nxzyoun6zhxrhs64oiz",
			Expected: "did:plc:ewvi7nxzyoun6zhxrhs64oiz",
		},
		{
			DID: "did:plc:7iza6de2dwap2sbkpav7c6c6",
			Expected: "did:plc:7iza6de2dwap2sbkpav7c6c6",
		},



		// URI schemes are case-insensitive.
		{
			DID: "DID:plc:ewvi7nxzyoun6zhxrhs64oiz",
			Expected: "did:plc:ewvi7nxzyoun6zhxrhs64oiz",
		},
		{
			DID: "dId:plc:ewvi7nxzyoun6zhxrhs64oiz",
			Expected: "did:plc:ewvi7nxzyoun6zhxrhs64oiz",
		},
		{
			DID: "DiD:plc:ewvi7nxzyoun6zhxrhs64oiz",
			Expected: "did:plc:ewvi7nxzyoun6zhxrhs64oiz",
		},



		// A DID Placeholder identifier is lower-case.
		{
			DID: "did:plc:EWVI7NXZYOUN6ZHXRHS64OIZ",
			Expected: "did:plc:ewvi7nxzyoun6zhxrhs64oiz",
		},
		{
			DID: "did:plc:EwVi7NxZyOuN6ZhXrHs64OiZ",
			Expected: "did:plc:ewvi7nxzyoun6zhxrhs64oiz",
		},
		{
			DID: "DID:plc:EWVI7NXZYOUN6ZHXRHS64OIZ",
			Expected: "did:plc:ewvi7nxzyoun6zhxrhs64oiz",
		},



		// Normalize does not validate the identifier.
		{
			DID: "did:plc:",
			Expected: "did:plc:",
		},
		{
			DID: "did:plc:NOPE",
			Expected: "did:plc:nope",
		},
	}

	for testNumber, test := range tests {

		actual := didplc.Normalize(test.DID)
		expected := test.Expected

		if expected != actual {
			t.Errorf("For test #%d, the actual normalized DID Placeholder was not what was expected.", testNumber)
			t.Logf("DID:      %q", test.DID)
			t.Logf("EXPECTED: %q", expected)
			t.Logf("ACTUAL:   %q", actual)
			continue
		}
	}
}

// TestNormalize_idempotent makes sure that normalizing an already normalized DID Placeholder changes nothing.
func TestNormalize_idempotent(t *testing.T) {

	tests := []struct{
		DID string
	}{
		{
			DID: "did:plc:ewvi7nxzyoun6zhxrhs64oiz",
		},
		{
			DID: "DID:plc:EWVI7NXZYOUN6ZHXRHS64OIZ",
		},
		{
			DID: "did:plc:",
		},
	}

	for testNumber, test := range tests {

		once := didplc.Normalize(test.DID)
		twice := didplc.Normalize(once)

		if once != twice {
			t.Errorf("For test #%d, normalizing an already normalized DID Placeholder changed it.", testNumber)
			t.Logf("DID:   %q", test.DID)
			t.Logf("ONCE:  %q", once)
			t.Logf("TWICE: %q", twice)
			continue
		}
	}
}

// TestNormalize_isDIDPlaceholder makes sure that whatever Normalize returns is still a DID Placeholder.
func TestNormalize_isDIDPlaceholder(t *testing.T) {

	tests := []struct{
		DID string
	}{
		{
			DID: "did:plc:ewvi7nxzyoun6zhxrhs64oiz",
		},
		{
			DID: "DID:plc:EWVI7NXZYOUN6ZHXRHS64OIZ",
		},
	}

	for testNumber, test := range tests {

		normalized := didplc.Normalize(test.DID)

		if "" == normalized {
			t.Errorf("For test #%d, expected a DID Placeholder to be normalized, but it was not.", testNumber)
			t.Logf("DID: %q", test.DID)
			continue
		}

		if !didplc.IsDIDPlaceholder(normalized) {
			t.Errorf("For test #%d, the normalized DID Placeholder is not a DID Placeholder.", testNumber)
			t.Logf("DID:        %q", test.DID)
			t.Logf("NORMALIZED: %q", normalized)
			continue
		}
	}
}
