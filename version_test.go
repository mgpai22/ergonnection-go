package ergonnection

import (
	"testing"
)

// TestParseValidVersions tests parsing valid version strings
func TestParseValidVersions(t *testing.T) {
	tests := []struct {
		input string
		major int
		minor int
		patch int
	}{
		{"1.2.3", 1, 2, 3},
		{"0.0.0", 0, 0, 0},
		{"5.0.14", 5, 0, 14},
		{"100.200.300", 100, 200, 300},
	}
	for _, tt := range tests {
		v, err := ParseVersion(tt.input)
		if err != nil {
			t.Errorf("ParseVersion(%q) error: %v", tt.input, err)
			continue
		}
		if v.Major != tt.major || v.Minor != tt.minor || v.Patch != tt.patch {
			t.Errorf("ParseVersion(%q) = %v, want %d.%d.%d", tt.input, v, tt.major, tt.minor, tt.patch)
		}
	}
}

// TestParseRejectsTooFewParts tests that too few parts are rejected
func TestParseRejectsTooFewParts(t *testing.T) {
	invalidInputs := []string{"1.2", "1", ""}
	for _, input := range invalidInputs {
		_, err := ParseVersion(input)
		if err == nil {
			t.Errorf("ParseVersion(%q) should return error", input)
		}
	}
}

// TestParseRejectsTooManyParts tests that too many parts are rejected
func TestParseRejectsTooManyParts(t *testing.T) {
	invalidInputs := []string{"1.2.3.4", "1.2.3.4.5"}
	for _, input := range invalidInputs {
		_, err := ParseVersion(input)
		if err == nil {
			t.Errorf("ParseVersion(%q) should return error", input)
		}
	}
}

// TestParseRejectsNonNumeric tests that non-numeric parts are rejected
func TestParseRejectsNonNumeric(t *testing.T) {
	invalidInputs := []string{"a.b.c", "1.2.x", "1.x.3", "x.2.3"}
	for _, input := range invalidInputs {
		_, err := ParseVersion(input)
		if err == nil {
			t.Errorf("ParseVersion(%q) should return error", input)
		}
	}
}

// TestParseHandlesLeadingZeros tests that leading zeros are accepted
func TestParseHandlesLeadingZeros(t *testing.T) {
	v, err := ParseVersion("01.02.03")
	if err != nil {
		t.Errorf("ParseVersion(\"01.02.03\") error: %v", err)
		return
	}
	if v.Major != 1 || v.Minor != 2 || v.Patch != 3 {
		t.Errorf("ParseVersion(\"01.02.03\") = %v, want 1.2.3", v)
	}
}

// TestParseRejectsWhitespace tests that whitespace is rejected
func TestParseRejectsWhitespace(t *testing.T) {
	invalidInputs := []string{" 1.2.3", "1. 2.3", "1.2.3 "}
	for _, input := range invalidInputs {
		_, err := ParseVersion(input)
		if err == nil {
			t.Errorf("ParseVersion(%q) should return error", input)
		}
	}
}

// TestVersionToString tests String() produces expected format
func TestVersionToString(t *testing.T) {
	tests := []struct {
		v        Version
		expected string
	}{
		{Version{1, 2, 3}, "1.2.3"},
		{Version{0, 0, 0}, "0.0.0"},
		{Version{5, 0, 14}, "5.0.14"},
		{Version{100, 200, 300}, "100.200.300"},
	}
	for _, tt := range tests {
		if got := tt.v.String(); got != tt.expected {
			t.Errorf("Version%v.String() = %q, want %q", tt.v, got, tt.expected)
		}
	}
}

// TestVersionRoundtrip tests parse from toString produces equal object
func TestVersionRoundtrip(t *testing.T) {
	versions := []string{"1.2.3", "0.0.0", "5.0.14", "100.200.300", "1.0.0", "0.1.0", "0.0.1"}
	for _, original := range versions {
		v, err := ParseVersion(original)
		if err != nil {
			t.Errorf("ParseVersion(%q) error: %v", original, err)
			continue
		}
		if v.String() != original {
			t.Errorf("Roundtrip failed for %q: got %q", original, v.String())
		}
	}
}

// TestEqualVersionsCompareToZero tests that equal versions compare to zero
func TestEqualVersionsCompareToZero(t *testing.T) {
	tests := []Version{
		{1, 2, 3},
		{0, 0, 0},
		{5, 0, 14},
	}
	for _, v := range tests {
		v2 := v
		if v.Compare(v2) != 0 {
			t.Errorf("Version%v.Compare(Version%v) should be 0", v, v2)
		}
	}
}

// TestMajorVersionPrecedence tests that major version takes precedence
func TestMajorVersionPrecedence(t *testing.T) {
	v1 := Version{2, 0, 0}
	v2 := Version{1, 9, 9}
	if v1.Compare(v2) <= 0 {
		t.Error("Version{2,0,0} should be > Version{1,9,9}")
	}
	if v2.Compare(v1) >= 0 {
		t.Error("Version{1,9,9} should be < Version{2,0,0}")
	}
}

// TestMinorVersionComparison tests minor version comparison when major is equal
func TestMinorVersionComparison(t *testing.T) {
	v1 := Version{1, 2, 0}
	v2 := Version{1, 1, 9}
	if v1.Compare(v2) <= 0 {
		t.Error("Version{1,2,0} should be > Version{1,1,9}")
	}
	if v2.Compare(v1) >= 0 {
		t.Error("Version{1,1,9} should be < Version{1,2,0}")
	}
}

// TestPatchVersionComparison tests patch version comparison
func TestPatchVersionComparison(t *testing.T) {
	v1 := Version{1, 2, 3}
	v2 := Version{1, 2, 2}
	if v1.Compare(v2) <= 0 {
		t.Error("Version{1,2,3} should be > Version{1,2,2}")
	}
	if v2.Compare(v1) >= 0 {
		t.Error("Version{1,2,2} should be < Version{1,2,3}")
	}
}

// TestTypicalVersionOrdering tests typical version ordering
func TestTypicalVersionOrdering(t *testing.T) {
	v100 := Version{1, 0, 0}
	v101 := Version{1, 0, 1}
	v110 := Version{1, 1, 0}
	v200 := Version{2, 0, 0}
	v5014 := Version{5, 0, 14}

	if v100.Compare(v101) >= 0 {
		t.Error("1.0.0 should be < 1.0.1")
	}
	if v101.Compare(v110) >= 0 {
		t.Error("1.0.1 should be < 1.1.0")
	}
	if v110.Compare(v200) >= 0 {
		t.Error("1.1.0 should be < 2.0.0")
	}
	if v200.Compare(v5014) >= 0 {
		t.Error("2.0.0 should be < 5.0.14")
	}

	// Reverse
	if v5014.Compare(v200) <= 0 {
		t.Error("5.0.14 should be > 2.0.0")
	}
	if v200.Compare(v110) <= 0 {
		t.Error("2.0.0 should be > 1.1.0")
	}
}

// TestVersionEquality tests equals works correctly
func TestVersionEquality(t *testing.T) {
	v1 := Version{1, 2, 3}
	v2 := Version{1, 2, 3}
	v3 := Version{1, 2, 4}

	if v1 != v2 {
		t.Error("Version{1,2,3} should equal Version{1,2,3}")
	}
	if v1 == v3 {
		t.Error("Version{1,2,3} should not equal Version{1,2,4}")
	}
}

