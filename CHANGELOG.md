# Change log

All notable changes to the project will be documented in this file. This project adheres to [Semantic Versioning](http://semver.org).

## [1.1.0](https://github.com/launchdarkly/go-semver/compare/v1.0.4...v1.1.0) (2026-12-09)


### Features

* Add New and NewWithPrerelease constructors for Version ([#36](https://github.com/launchdarkly/go-semver/issues/36)) ([6123f60](https://github.com/launchdarkly/go-semver/commit/6123f606e7955a720733909df415dcd083cdbc34))


### Bug Fixes

* **deps:** bump supported Go versions to 1.27 and 1.26 ([#30](https://github.com/launchdarkly/go-semver/issues/30)) ([ca955be](https://github.com/launchdarkly/go-semver/commit/ca955bee0ce6fe3bc08940804a4095dc738d6729))

## [1.0.4](https://github.com/launchdarkly/go-semver/compare/v1.0.3...v1.0.4) (2026-04-09)


### Bug Fixes

* Bump minimum go to 1.22 ([#21](https://github.com/launchdarkly/go-semver/issues/21)) ([bb359f0](https://github.com/launchdarkly/go-semver/commit/bb359f01ab96febd3f47643c462b1ac4fb1ad321))

## [1.0.3](https://github.com/launchdarkly/go-semver/compare/1.0.2...v1.0.3) (2024-08-21)


### Bug Fixes

* **deps:** bump supported Go versions to 1.23 and 1.22 ([960049e](https://github.com/launchdarkly/go-semver/commit/960049ef7fd30761cb931bcf6813bbb7ca21fd31))
* don't reference testing package from main module ([#11](https://github.com/launchdarkly/go-semver/issues/11)) ([272fb9c](https://github.com/launchdarkly/go-semver/commit/272fb9cb6a6b854ba94f09edc2590fafdc149e32))

## [1.0.2] - 2021-01-20
### Fixed:
- Valid semantic version strings were being rejected by the parser if they contained a zero digit in any position _after_ the first character of a numeric version component. For instance, &#34;0.1.2&#34; and &#34;1.2.3&#34; were accepted, and &#34;01.2.3&#34; was correctly rejected (leading zeroes for nonzero values are not allowed), but &#34;10.2.3&#34; was incorrectly rejected.

## [1.0.1] - 2020-09-18
### Fixed:
- Removed some unwanted package dependencies.
- Added CI build for Go 1.15 and removed build for 1.13; Go 1.13 is now EOL.

## [1.0.0] - 2020-06-15
Initial release.
