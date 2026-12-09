package semver

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewEqualsParsedVersion(t *testing.T) {
	for _, c := range []struct {
		s                   string
		major, minor, patch int
	}{
		{"0.0.0", 0, 0, 0},
		{"1.2.3", 1, 2, 3},
		{"10.20.30", 10, 20, 30},
	} {
		t.Run(c.s, func(t *testing.T) {
			v, err := New(c.major, c.minor, c.patch)
			require.NoError(t, err)
			assert.Equal(t, mustParse(t, c.s), v)
		})
	}
}

func TestNewRejectsNegativeComponents(t *testing.T) {
	for _, c := range [][3]int{{-1, 0, 0}, {0, -1, 0}, {0, 0, -1}} {
		v, err := New(c[0], c[1], c[2])
		assert.Error(t, err, "%v", c)
		assert.Equal(t, Version{}, v, "%v", c)
	}
}

func TestNewWithPrereleaseEqualsParsedVersion(t *testing.T) {
	for _, c := range []struct {
		s          string
		prerelease string
		build      string
	}{
		{"1.2.3", "", ""},
		{"1.2.3-alpha", "alpha", ""},
		{"1.2.3-alpha.1.x-y", "alpha.1.x-y", ""},
		{"1.2.3-0", "0", ""},
		{"1.2.3+build", "", "build"},
		{"1.2.3+001.sha-abc", "", "001.sha-abc"},
		{"1.2.3-rc.1+build.5", "rc.1", "build.5"},
	} {
		t.Run(c.s, func(t *testing.T) {
			v, err := NewWithPrerelease(1, 2, 3, c.prerelease, c.build)
			require.NoError(t, err)
			assert.Equal(t, mustParse(t, c.s), v)
		})
	}
}

func TestNewWithPrereleaseRejectsInvalidInput(t *testing.T) {
	for _, c := range []struct {
		name                string
		major, minor, patch int
		prerelease, build   string
	}{
		{"negative major", -1, 0, 0, "alpha", ""},
		{"negative minor", 0, -1, 0, "alpha", ""},
		{"negative patch", 0, 0, -1, "alpha", ""},
		{"empty prerelease identifier", 1, 0, 0, "a..b", ""},
		{"trailing dot in prerelease", 1, 0, 0, "a.", ""},
		{"leading zero in numeric prerelease identifier", 1, 0, 0, "01", ""},
		{"invalid character in prerelease", 1, 0, 0, "a_b", ""},
		{"non-ASCII prerelease", 1, 0, 0, "\xffa", ""},
		{"plus sign in prerelease", 1, 0, 0, "alpha+build", ""},
		{"empty build identifier", 1, 0, 0, "", "a..b"},
		{"invalid character in build", 1, 0, 0, "", "a_b"},
		{"non-ASCII build", 1, 0, 0, "", "\xffa"},
	} {
		t.Run(c.name, func(t *testing.T) {
			v, err := NewWithPrerelease(c.major, c.minor, c.patch, c.prerelease, c.build)
			assert.Error(t, err)
			assert.Equal(t, Version{}, v)
		})
	}
}

func mustParse(t *testing.T, s string) Version {
	v, err := Parse(s)
	require.NoError(t, err)
	return v
}
