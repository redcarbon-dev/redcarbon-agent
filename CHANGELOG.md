# Changelog

## [0.5.0](https://github.com/redcarbon-dev/redcarbon-agent/compare/v0.4.0...v0.5.0) (2026-12-03)


### Features

* **update:** verify checksums signature when present, bind archive to tag (SLC-331) ([#43](https://github.com/redcarbon-dev/redcarbon-agent/issues/43)) ([9c7d9c8](https://github.com/redcarbon-dev/redcarbon-agent/commit/9c7d9c8578a6393cbf57328b93e7bf8dc4aeafd3))

## [0.4.0](https://github.com/redcarbon-dev/redcarbon-agent/compare/v0.3.0...v0.4.0) (2026-11-12)


### ⚠ BREAKING CHANGES

* the agent no longer runs QRadar, SentinelOne or FortiSIEM jobs; data is ingested only through the agent proxy.

### Features

* remove agent jobs and their checkpoint config (OPE-2692, OPE-2693) ([#39](https://github.com/redcarbon-dev/redcarbon-agent/issues/39)) ([fde7572](https://github.com/redcarbon-dev/redcarbon-agent/commit/fde757227ba2a9940e9fbdc528ff8d9d3af8de76))

## [0.3.0](https://github.com/redcarbon-dev/redcarbon-agent/compare/v0.2.2...v0.3.0) (2026-11-12)


### Features

* **hz:** report the agent build version on every heartbeat (OPE-2686) ([756e5d3](https://github.com/redcarbon-dev/redcarbon-agent/commit/756e5d321f42f5e6b3cec84b8a370ea7987438e1))


### Bug Fixes

* **proxy:** keep vendor credentials out of the request log ([ff751fe](https://github.com/redcarbon-dev/redcarbon-agent/commit/ff751fe240d06fb87991a91417a13c224a53f6dc))
* **proxy:** keep vendor credentials out of the request log ([a58cea7](https://github.com/redcarbon-dev/redcarbon-agent/commit/a58cea78e2c3ae323873feb69aeadd114d376864))


### Dependencies

* **deps:** replace go-github with a minimal internal GitHub client ([#25](https://github.com/redcarbon-dev/redcarbon-agent/issues/25)) ([aea4494](https://github.com/redcarbon-dev/redcarbon-agent/commit/aea4494528f98f2f53c9e6852ca7e9bb7bfba9b9))
* **deps:** replace go-update with internal/selfupdate ([#28](https://github.com/redcarbon-dev/redcarbon-agent/issues/28)) ([49673a9](https://github.com/redcarbon-dev/redcarbon-agent/commit/49673a9851a0e252752cbee7f681809ce832f73c))
* **deps:** replace gocron and google/uuid with stdlib-based code ([#24](https://github.com/redcarbon-dev/redcarbon-agent/issues/24)) ([3f0011a](https://github.com/redcarbon-dev/redcarbon-agent/commit/3f0011a9c319cf724ffeb68fb6bae422bd694933))
* **deps:** replace logrus with log/slog ([#26](https://github.com/redcarbon-dev/redcarbon-agent/issues/26)) ([1b83669](https://github.com/redcarbon-dev/redcarbon-agent/commit/1b836695d83434dbdba9bbefda37726dffc580e9))
* **deps:** replace viper with go.yaml.in/yaml/v3 ([#27](https://github.com/redcarbon-dev/redcarbon-agent/issues/27)) ([380e224](https://github.com/redcarbon-dev/redcarbon-agent/commit/380e22436d79d910582fc5697db9ca98918ef034))
