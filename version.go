package semver

// Version is a semantic version as defined by the Semantic Versions 2.0.0 standard (http://semver.org).
//
// This type provides only parsing and simple precedence comparison, since those are the only features
// required by the LaunchDarkly Go SDK.
type Version struct {
	major      int
	minor      int
	patch      int
	prerelease string
	build      string
}

// GetMajor returns the numeric major version component.
func (v Version) GetMajor() int {
	return v.major
}

// GetMinor returns the numeric minor version component.
func (v Version) GetMinor() int {
	return v.minor
}

// GetPatch returns the numeric patch version component.
func (v Version) GetPatch() int {
	return v.patch
}

// GetPrerelease returns the prerelease version component, or "" if there is none.
func (v Version) GetPrerelease() string {
	return v.prerelease
}

// GetBuild returns the build version component, or "" if there is none.
func (v Version) GetBuild() string {
	return v.build
}

// New returns a Version with the specified numeric components and no prerelease or build component.
// It is equivalent to parsing "major.minor.patch".
//
// If any component is negative, it returns a non-nil error as the second return value, and Version{}
// as the first.
func New(major, minor, patch int) (Version, error) {
	return NewWithPrerelease(major, minor, patch, "", "")
}

// NewWithPrerelease returns a Version with the specified components. An empty prerelease or build
// string means that component is absent. It is equivalent to parsing
// "major.minor.patch-prerelease+build".
//
// The prerelease and build strings are given without the leading "-" or "+", and must be valid
// according to the specification: one or more dot-separated identifiers containing only ASCII
// alphanumerics and hyphens, with no leading zeroes in numeric prerelease identifiers.
//
// If any numeric component is negative, or the prerelease or build string is invalid, it returns a
// non-nil error as the second return value, and Version{} as the first.
func NewWithPrerelease(major, minor, patch int, prerelease, build string) (Version, error) {
	if major < 0 || minor < 0 || patch < 0 {
		return Version{}, errInvalidSemver
	}
	if prerelease != "" && !validatePrerelease(prerelease) {
		return Version{}, errInvalidSemver
	}
	if build != "" && !validateBuild(build) {
		return Version{}, errInvalidSemver
	}
	return Version{major: major, minor: minor, patch: patch, prerelease: prerelease, build: build}, nil
}
