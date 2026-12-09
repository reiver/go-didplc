package didplc

import (
	"strings"
)

// Normalize returns the normalized (canonical) form of a DID Placeholder.
//
// Normalize returns an empty string if what it is given is not a DID Placeholder.
//
// For example:
//
//	var did string = "DID:plc:EWVI7NXZYOUN6ZHXRHS64OIZ"
//
//	normalized := didplc.Normalize(did)
//
//	// normalized == "did:plc:ewvi7nxzyoun6zhxrhs64oiz"
//
// Normalizing a DID Placeholder means making all of it lower-case:
//
//	• the "did:" scheme is case-insensitive — URI / URL / IRI schemes are,
//	• the "plc" DID method-name must be lower-case already,
//	• and the identifier "is lower-case (and should be normalized to lower-case)" — from the DID Placeholder specification.
//
// Note that Normalize accepts the "did:" scheme in any letter-case, even though [IsDIDPlaceholder] does not.
//
// Note also that Normalize does NOT validate the identifier. It only makes a DID Placeholder canonical.
func Normalize(did string) string {
	const didPart string = "did:"
	const plcPart string = "plc:"

	if len(did) < len(didPart) + len(plcPart) {
		return ""
	}

	// URL / URI / IRI schemes are case-insensitive.
	//
	// I.e., these DID Placeholders are the same:
	//
	//	• did:plc:ewvi7nxzyoun6zhxrhs64oiz
	//	• DID:plc:ewvi7nxzyoun6zhxrhs64oiz
	if !strings.HasPrefix(strings.ToLower(did[:len(didPart)]), didPart) {
		return ""
	}

	// DID methods (including the "plc" DID method) must be lower-case.
	if !strings.HasPrefix(did[len(didPart):len(didPart)+len(plcPart)], plcPart) {
		return ""
	}

	// Every part of a DID Placeholder is lower-case.
	return strings.ToLower(did)
}
