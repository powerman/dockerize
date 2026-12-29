# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [0.26.1] - 2026-12-29

[0.26.1]: https://github.com/powerman/dockerize/compare/v0.26.0..v0.26.1

## [0.26.0] - 2026-12-28

### 🚀 Added

- Support postgres and postgresql URLs in -wait by @powerman in [24b3080]

[0.26.0]: https://github.com/powerman/dockerize/compare/v0.25.7..v0.26.0
[24b3080]: https://github.com/powerman/dockerize/commit/24b30804485d0847b578d5791fba7ce7cca8360d

## [0.25.7] - 2026-12-27

### 🐛 Fixed

- Pass decoded credentials of mysql -wait URL to driver by @powerman in [327ba96]

[0.25.7]: https://github.com/powerman/dockerize/compare/v0.25.6..v0.25.7
[327ba96]: https://github.com/powerman/dockerize/commit/327ba96255812c6c027b490fe1561787bb2ccdc0

## [0.25.6] - 2026-12-26

### 🐛 Fixed

- Do not print passwords of -wait URLs by @ezintz in [#415]

### 📦️ Dependencies

- **(deps)** Upgrade tools by @powerman in [3c36df9]
- **(deps)** Upgrade tools by @powerman in [bd1f74b]
- **(deps)** Upgrade go modules by @powerman in [2f7c1b0]
- **(deps)** Upgrade alpine to 3.25.1 by @powerman in [1e0d6e8]

[0.25.6]: https://github.com/powerman/dockerize/compare/v0.25.5..v0.25.6
[3c36df9]: https://github.com/powerman/dockerize/commit/3c36df932200a7ad8f49aa97af94282893695ada
[#415]: https://github.com/powerman/dockerize/pull/415
[bd1f74b]: https://github.com/powerman/dockerize/commit/bd1f74b4efe6eb4cd1b916ef001ff9cf890348df
[2f7c1b0]: https://github.com/powerman/dockerize/commit/2f7c1b062e82ed8a690392e0b07f08bc25d9fb9b
[1e0d6e8]: https://github.com/powerman/dockerize/commit/1e0d6e88e944b0f81f60d805edf15508baa96bea

## [0.25.5] - 2026-12-11

### 🔔 Changed

- Order tasks in mise.toml like the template by @powerman in [31ae78e]

### 🐛 Fixed

- Build with Go 1.27.3 by @powerman in [35a8c1f]
- Build with Go 1.27.5 by @powerman in [9fef440]

### 📦️ Dependencies

- **(deps)** Upgrade go modules by @powerman in [6d59c20]
- **(deps)** Upgrade go and golangci-lint by @powerman in [6c04df6]
- **(deps)** Mise up by @powerman in [ad37e1a]
- **(deps)** Upgrade go modules by @powerman in [31c72af]

[0.25.5]: https://github.com/powerman/dockerize/compare/v0.25.4..v0.25.5
[6d59c20]: https://github.com/powerman/dockerize/commit/6d59c20024ee386d3fa4cd12a584a990de5e6947
[6c04df6]: https://github.com/powerman/dockerize/commit/6c04df6f3203c5b41d2c833d1568ea72e2b9fe6e
[35a8c1f]: https://github.com/powerman/dockerize/commit/35a8c1f269de556affe57380a27cf0f463b11f8d
[ad37e1a]: https://github.com/powerman/dockerize/commit/ad37e1a7d6845e16aaa28877e37235498b7ce734
[31ae78e]: https://github.com/powerman/dockerize/commit/31ae78e0ed5845e732b815daca055b46c2749748
[9fef440]: https://github.com/powerman/dockerize/commit/9fef44089d56876fb996e570e16dc98d48a900a0
[31c72af]: https://github.com/powerman/dockerize/commit/31c72af78b5abacffd98069f0cd7878e071831e6

## [0.25.4] - 2026-10-11

### 🐛 Fixed

- Bump x/crypto to 0.57.0 and rabbitmq/amqp091-go to 1.14.0 by @log0u7 in [#410]

[0.25.4]: https://github.com/powerman/dockerize/compare/v0.25.3..v0.25.4
[#410]: https://github.com/powerman/dockerize/pull/410

## [0.25.3] - 2026-10-10

### 🛡️ Security

- Build with Go 1.27.2 to fix stdlib DoS CVEs by @powerman in [#407]

[0.25.3]: https://github.com/powerman/dockerize/compare/v0.25.2..v0.25.3
[#407]: https://github.com/powerman/dockerize/pull/407

## [0.25.2] - 2026-08-15

### 🐛 Fixed

- Disable UPX by @powerman in [#397]

[0.25.2]: https://github.com/powerman/dockerize/compare/v0.25.1..v0.25.2
[#397]: https://github.com/powerman/dockerize/pull/397

## [0.25.1] - 2026-07-12

### 📦️ Dependencies

- **(deps)** Bump github.com/powerman/check v1.9.1→v1.13.0, github.com/rabbitmq/amqp091-go v1.11.0→v1.12.0 by @powerman in [e9847c6]
- **(deps)** Bump alpine from 3.24.0 to 3.24.1 by @dependabot[bot] in [#387]

[0.25.1]: https://github.com/powerman/dockerize/compare/v0.25.0..v0.25.1
[e9847c6]: https://github.com/powerman/dockerize/commit/e9847c66d04057d5df43e280324c7497f4476e2e
[#387]: https://github.com/powerman/dockerize/pull/387

## [0.25.0] - 2026-06-10

### 🚀 Added

- Add mysql wait support by @powerman in [c28a556]

### 📚 Documentation

- Add mysql to list of supported protocols in README by @powerman in [1c9e632]
- Add mysql wait usage example in README by @powerman in [f19b924]

### 📦️ Dependencies

- **(deps)** Upgrade dependencies by @powerman in [82f6e16]

[0.25.0]: https://github.com/powerman/dockerize/compare/v0.24.3..v0.25.0
[82f6e16]: https://github.com/powerman/dockerize/commit/82f6e161c2c1ecf7e0597cb8ef2a1ac2d5c79537
[c28a556]: https://github.com/powerman/dockerize/commit/c28a556c1088f51971f6f0254171419b75e9ac55
[1c9e632]: https://github.com/powerman/dockerize/commit/1c9e632c7997766eeba658bbc29231e439648bc9
[f19b924]: https://github.com/powerman/dockerize/commit/f19b924fb826d5db4bf0c13fda750c5e84b637f1

## [0.24.3] - 2026-04-07

### 📦️ Dependencies

- **(deps)** Upgrade by @powerman in [e793e76]

[0.24.3]: https://github.com/powerman/dockerize/compare/v0.24.2..v0.24.3
[e793e76]: https://github.com/powerman/dockerize/commit/e793e761c230ed5019b7f8706c1f4463dc90e336

## [0.24.2] - 2026-02-23

[0.24.2]: https://github.com/powerman/dockerize/compare/v0.24.1..v0.24.2

## [0.24.1] - 2026-02-23

### 📦️ Dependencies

- **(deps)** Bump alpine from 3.22.1 to 3.22.2 by @dependabot[bot] in [#363]
- **(deps)** Bump alpine from 3.22.2 to 3.23.3 by @dependabot[bot] in [#371]

[0.24.1]: https://github.com/powerman/dockerize/compare/v0.24.0..v0.24.1
[#363]: https://github.com/powerman/dockerize/pull/363
[#371]: https://github.com/powerman/dockerize/pull/371

## [0.24.0] - 2025-08-24

### 🚀 Added

- Add Windows compatibility by @powerman in [#360]

### 📦️ Dependencies

- **(deps)** Upgrade by @powerman in [#357]
- **(deps)** Upgrade by @powerman in [0ddb7a7]

[0.24.0]: https://github.com/powerman/dockerize/compare/v0.23.2..v0.24.0
[#357]: https://github.com/powerman/dockerize/pull/357
[0ddb7a7]: https://github.com/powerman/dockerize/commit/0ddb7a7308532649691acc26a9b24051780fc9d9
[#360]: https://github.com/powerman/dockerize/pull/360

## [0.23.2] - 2025-08-17

[0.23.2]: https://github.com/powerman/dockerize/compare/v0.23.1..v0.23.2

## [0.23.1] - 2025-07-17

### 📦️ Dependencies

- **(deps)** Bump alpine from 3.22.0 to 3.22.1 by @dependabot[bot] in [#347]

[0.23.1]: https://github.com/powerman/dockerize/compare/v0.23.0..v0.23.1
[#347]: https://github.com/powerman/dockerize/pull/347

## [0.23.0] - 2025-07-14

### 🔔 Changed

- Use version from VCS info by @powerman in [61d1e7d]

### 📚 Documentation

- Update by @powerman in [a33d4ad]

[0.23.0]: https://github.com/powerman/dockerize/compare/v0.22.2..v0.23.0
[a33d4ad]: https://github.com/powerman/dockerize/commit/a33d4ad47d4bd85664d8166aa99a77a26bf6abda
[61d1e7d]: https://github.com/powerman/dockerize/commit/61d1e7dedb380bc8e51da0985bb3c26648849053

## [0.22.2] - 2025-07-12

[0.22.2]: https://github.com/powerman/dockerize/compare/v0.22.1..v0.22.2

## [0.22.1] - 2025-07-12

### 🐛 Fixed

- **(docker)** Entrypoint by @powerman in [aa6cc55]

[0.22.1]: https://github.com/powerman/dockerize/compare/v0.22.0..v0.22.1
[aa6cc55]: https://github.com/powerman/dockerize/commit/aa6cc55d1d49a5515e8c15d344f45129053461a5

## [0.22.0] - 2025-07-12

### 🔔 Changed

- Use reproducible builds by @powerman in [92b93ec]

[0.22.0]: https://github.com/powerman/dockerize/compare/v0.21.1..v0.22.0
[92b93ec]: https://github.com/powerman/dockerize/commit/92b93ecd03e04f2df2816be91be402606da98a94

## [0.21.1] - 2025-07-12

[0.21.1]: https://github.com/powerman/dockerize/compare/v0.21.0..v0.21.1

## [0.21.0] - 2025-07-12

### 🔔 Changed

- **(docker)** Use binary from GitHub Releases by @powerman in [220684e]

[0.21.0]: https://github.com/powerman/dockerize/compare/v0.20.4..v0.21.0
[220684e]: https://github.com/powerman/dockerize/commit/220684e5ddf4df0a4cea15cc3f4366fe5fd77864

## [0.20.4] - 2025-07-12

[0.20.4]: https://github.com/powerman/dockerize/compare/v0.20.3..v0.20.4

## [0.20.3] - 2025-07-12

### 📚 Documentation

- Drop outdated info about PGP signature by @powerman in [5766f2f]

### 📦️ Dependencies

- **(deps)** Replace depecated streadway/amqp by @powerman in [a63b301]

[0.20.3]: https://github.com/powerman/dockerize/compare/v0.20.2..v0.20.3
[a63b301]: https://github.com/powerman/dockerize/commit/a63b301ffcdf07fe7509a4d62a450c799b544ae0
[5766f2f]: https://github.com/powerman/dockerize/commit/5766f2f09cc640b3f3f929e32cc7d7dee2307f5f

## [0.20.2] - 2024-10-25

[0.20.2]: https://github.com/powerman/dockerize/compare/v0.20.1..v0.20.2

## [0.20.1] - 2024-10-20

### 📦️ Dependencies

- **(deps)** Bump golang from 1.23.0-alpine3.20 to 1.23.1-alpine3.20 by @dependabot[bot] in [#316]
- **(deps)** Bump alpine from 3.20.2 to 3.20.3 by @dependabot[bot] in [#318]

[0.20.1]: https://github.com/powerman/dockerize/compare/v0.20.0..v0.20.1
[#316]: https://github.com/powerman/dockerize/pull/316
[#318]: https://github.com/powerman/dockerize/pull/318

## [0.20.0] - 2024-08-30

### 📦️ Dependencies

- **(deps)** Bump github.com/Masterminds/sprig/v3 from 3.2.3 to 3.3.0 by @dependabot[bot] in [#315]
- **(deps)** Bump golang from 1.22.5-alpine3.20 to 1.23.0-alpine3.20 by @dependabot[bot] in [#314]
- **(deps)** Bump alpine from 3.20.1 to 3.20.2 by @dependabot[bot] in [#311]

[0.20.0]: https://github.com/powerman/dockerize/compare/v0.19.3..v0.20.0
[#315]: https://github.com/powerman/dockerize/pull/315
[#314]: https://github.com/powerman/dockerize/pull/314
[#311]: https://github.com/powerman/dockerize/pull/311

## [0.19.3] - 2024-07-07

### 📦️ Dependencies

- **(deps)** Bump alpine from 3.20.0 to 3.20.1 by @dependabot[bot] in [#307]
- **(deps)** Bump golang from 1.22.4-alpine3.20 to 1.22.5-alpine3.20 by @dependabot[bot] in [#309]

[0.19.3]: https://github.com/powerman/dockerize/compare/v0.19.2..v0.19.3
[#307]: https://github.com/powerman/dockerize/pull/307
[#309]: https://github.com/powerman/dockerize/pull/309

## [0.19.2] - 2024-06-10

### 🐛 Fixed

- **(CI)** Docker images tags by @powerman in [d7f7509]

[0.19.2]: https://github.com/powerman/dockerize/compare/v0.19.1..v0.19.2
[d7f7509]: https://github.com/powerman/dockerize/commit/d7f75092367e5f3954360e20d1e20fce0bc39f3b

## [0.19.1] - 2024-06-10

### 📚 Documentation

- **(README)** Add Dockerfile example by @trim21 in [#277]

[0.19.1]: https://github.com/powerman/dockerize/compare/v0.19.0..v0.19.1
[#277]: https://github.com/powerman/dockerize/pull/277

## [0.19.0] - 2023-02-28

### 🔔 Changed

- Minimize binary size by @powerman in [#272]

[0.19.0]: https://github.com/powerman/dockerize/compare/v0.18.3..v0.19.0
[#272]: https://github.com/powerman/dockerize/pull/272

## [0.18.3] - 2023-02-28

### 🔔 Changed

- Build multi-architecture docker images by @gilbsgilbs in [#268]

[0.18.3]: https://github.com/powerman/dockerize/compare/v0.18.2..v0.18.3
[#268]: https://github.com/powerman/dockerize/pull/268

## [0.18.2] - 2023-02-28

### 📦️ Dependencies

- **(deps)** Bump golang from 1.19.5-alpine3.17 to 1.20.1-alpine3.17 by @dependabot[bot] in [#266]
- **(deps)** Bump alpine from 3.17.1 to 3.17.2 by @dependabot[bot] in [#265]

[0.18.2]: https://github.com/powerman/dockerize/compare/v0.18.1..v0.18.2
[#266]: https://github.com/powerman/dockerize/pull/266
[#265]: https://github.com/powerman/dockerize/pull/265

## [0.18.1] - 2023-01-25

### 🐛 Fixed

- -exec handle 1st arg by @powerman in [#262]

[0.18.1]: https://github.com/powerman/dockerize/compare/v0.18.0..v0.18.1
[#262]: https://github.com/powerman/dockerize/pull/262

## [0.18.0] - 2023-01-25

### 🚀 Added

- Add -exec by @powerman in [#261]

[0.18.0]: https://github.com/powerman/dockerize/compare/v0.17.1..v0.18.0
[#261]: https://github.com/powerman/dockerize/pull/261

## [0.17.1] - 2023-01-20

[0.17.1]: https://github.com/powerman/dockerize/compare/v0.17.0..v0.17.1

## [0.17.0] - 2022-12-04

### 🔔 Changed

- Use proxy settings from env by @powerman in [#253]

### 📦️ Dependencies

- **(deps)** Bump gopkg.in/ini.v1 from 1.66.6 to 1.67.0 by @dependabot[bot] in [#238]

[0.17.0]: https://github.com/powerman/dockerize/compare/v0.16.5..v0.17.0
[#253]: https://github.com/powerman/dockerize/pull/253
[#238]: https://github.com/powerman/dockerize/pull/238

## [0.16.5] - 2022-11-11

[0.16.5]: https://github.com/powerman/dockerize/compare/v0.16.4..v0.16.5

## [0.16.4] - 2022-11-08

[0.16.4]: https://github.com/powerman/dockerize/compare/v0.16.3..v0.16.4

## [0.16.3] - 2022-07-26

### 🐛 Fixed

- **(doc)** README badge by @powerman in [#232]

[0.16.3]: https://github.com/powerman/dockerize/compare/v0.16.2..v0.16.3
[#232]: https://github.com/powerman/dockerize/pull/232

## [0.16.2] - 2022-07-24

[0.16.2]: https://github.com/powerman/dockerize/compare/v0.16.1..v0.16.2

## [0.16.1] - 2022-07-24

### 🔔 Changed

- Document the `-wait-retry-interval` argument by @DevDavido in [#176]

[0.16.1]: https://github.com/powerman/dockerize/compare/v0.16.0..v0.16.1
[#176]: https://github.com/powerman/dockerize/pull/176

## [0.16.0] - 2021-12-22

### 🚀 Added

- Add -wait-list flag by @Galorhallen in [#167]

### 📦️ Dependencies

- **(deps)** Bump github.com/smartystreets/goconvey from 1.6.4 to 1.7.2 by @dependabot[bot] in [#155]
- **(deps)** Bump gotest.tools/gotestsum from 0.6.0 to 1.7.0 by @dependabot[bot] in [#160]
- **(deps)** Bump alpine from 3.14 to 3.15.0 by @dependabot[bot] in [#161]
- **(deps)** Bump golang from 1.17.2-alpine3.14 to 1.17.5-alpine3.14 by @dependabot[bot] in [#165]

[0.16.0]: https://github.com/powerman/dockerize/compare/v0.15.4..v0.16.0
[#167]: https://github.com/powerman/dockerize/pull/167
[#155]: https://github.com/powerman/dockerize/pull/155
[#160]: https://github.com/powerman/dockerize/pull/160
[#161]: https://github.com/powerman/dockerize/pull/161
[#165]: https://github.com/powerman/dockerize/pull/165

## [0.15.4] - 2021-10-21

[0.15.4]: https://github.com/powerman/dockerize/compare/v0.15.3..v0.15.4

## [0.15.3] - 2021-10-21

[0.15.3]: https://github.com/powerman/dockerize/compare/v0.15.2..v0.15.3

## [0.15.2] - 2021-10-21

[0.15.2]: https://github.com/powerman/dockerize/compare/v0.15.1..v0.15.2

## [0.15.1] - 2021-07-09

### 🐛 Fixed

- Update Dockerfile by @powerman in [#120]

[0.15.1]: https://github.com/powerman/dockerize/compare/v0.15.0..v0.15.1
[#120]: https://github.com/powerman/dockerize/pull/120

## [0.15.0] - 2021-07-09

### 🚀 Added

- Add amqp:// and amqps:// by @powerman in [#119]

[0.15.0]: https://github.com/powerman/dockerize/compare/v0.14.0..v0.15.0
[#119]: https://github.com/powerman/dockerize/pull/119

## [0.14.0] - 2021-04-21

### 🚀 Added

- Add -exit-code flag by @powerman in [#105]

[0.14.0]: https://github.com/powerman/dockerize/compare/v0.13.1..v0.14.0
[#105]: https://github.com/powerman/dockerize/pull/105

## [0.13.1] - 2020-11-13

[0.13.1]: https://github.com/powerman/dockerize/compare/v0.13.0..v0.13.1

## [0.13.0] - 2020-11-11

### 🚀 Added

- Add -cacert by @powerman in [#62]

### 📚 Documentation

- Update TOC by @github-actions[bot] in [#61]

[0.13.0]: https://github.com/powerman/dockerize/compare/v0.12.0..v0.13.0
[#61]: https://github.com/powerman/dockerize/pull/61
[#62]: https://github.com/powerman/dockerize/pull/62

## [0.12.0] - 2020-08-25

### 🔔 Changed

- Update sprig by @powerman in [#53]

[0.12.0]: https://github.com/powerman/dockerize/compare/v0.11.8..v0.12.0
[#53]: https://github.com/powerman/dockerize/pull/53

## [0.11.8] - 2020-08-25

### 🐛 Fixed

- CI release by @powerman in [#52]

[0.11.8]: https://github.com/powerman/dockerize/compare/v0.11.7..v0.11.8
[#52]: https://github.com/powerman/dockerize/pull/52

## [0.11.7] - 2020-08-25

[0.11.7]: https://github.com/powerman/dockerize/compare/v0.11.6..v0.11.7

## [0.11.6] - 2020-05-20

[0.11.6]: https://github.com/powerman/dockerize/compare/v0.11.5..v0.11.6

## [0.11.5] - 2020-05-19

[0.11.5]: https://github.com/powerman/dockerize/compare/v0.11.4..v0.11.5

## [0.11.4] - 2020-05-19

[0.11.4]: https://github.com/powerman/dockerize/compare/v0.11.3..v0.11.4

## [0.11.3] - 2020-05-19

[0.11.3]: https://github.com/powerman/dockerize/compare/v0.11.2..v0.11.3

## [0.11.2] - 2020-01-27

### 🔔 Changed

- Update linter by @powerman in [caa44b3]

[0.11.2]: https://github.com/powerman/dockerize/compare/v0.11.1..v0.11.2
[caa44b3]: https://github.com/powerman/dockerize/commit/caa44b368b8b9ec5b2ca58e1fec9d2e566abd8c1

## [0.11.1] - 2019-08-30

### 🔔 Changed

- Update README by @powerman in [ac429d1]

[0.11.1]: https://github.com/powerman/dockerize/compare/v0.11.0..v0.11.1
[ac429d1]: https://github.com/powerman/dockerize/commit/ac429d1d51531279c1c3e76b1e407cfa99365e38

## [0.11.0] - 2018-12-30

### 🔔 Changed

- Added envValue & readFile to template functions. by @apollo13 in [46b849c]
- Make readFile return an empty string if the file does not exist. by @apollo13 in [dbde1ef]
- Update README by @powerman in [5912617]

[0.11.0]: https://github.com/powerman/dockerize/compare/v0.10.0..v0.11.0
[46b849c]: https://github.com/powerman/dockerize/commit/46b849c9871ebbe0c902d4b54a9c0cb7e92ee5a6
[dbde1ef]: https://github.com/powerman/dockerize/commit/dbde1ef38ceef44d419555b527a0ff505d2a09f2
[5912617]: https://github.com/powerman/dockerize/commit/591261706d24f808e480419783787df1170d1853

## [0.10.0] - 2018-12-01

### 🚀 Added

- Add -template-strict by @powerman in [6492afc]

[0.10.0]: https://github.com/powerman/dockerize/compare/v0.9.2..v0.10.0
[6492afc]: https://github.com/powerman/dockerize/commit/6492afc78a3772684a395d45b9dbc8e4d112aec3

## [0.9.2] - 2018-11-30

### 🔔 Changed

- Update README by @powerman in [52822a4]
- Fix typo by @powerman in [ef15884]

### 🐛 Fixed

- Docker -version report unknown by @powerman in [c5df90e]

[0.9.2]: https://github.com/powerman/dockerize/compare/v0.9.1..v0.9.2
[52822a4]: https://github.com/powerman/dockerize/commit/52822a45ff863cf455adff0ff7ce313043b4c1e1
[ef15884]: https://github.com/powerman/dockerize/commit/ef158840e829f60c741a5855e2d75fcfb6e1ae89
[c5df90e]: https://github.com/powerman/dockerize/commit/c5df90efd95954e205b7b844ce6ccc78314c1436

## [0.9.1] - 2018-11-30

### 🐛 Fixed

- -version report unknown by @powerman in [058b312]

[0.9.1]: https://github.com/powerman/dockerize/compare/v0.9.0..v0.9.1
[058b312]: https://github.com/powerman/dockerize/commit/058b312ebc08355625ede90555448607da6fcb7d

## [0.9.0] - 2018-11-30

### 🔔 Changed

- Add CODEOWNERS by @powerman in [e923e9e]
- Add CONTRIBUTING by @powerman in [31c5ad6]
- Add note about this fork by @powerman in [a4cd8c8]
- Use exit codes 123 and 124 by @powerman in [8111f85]
- Update README by @powerman in [36b4d86]
- Update example Dockerfile by @powerman in [3fa58cc]

### 🐛 Fixed

- Relative url in CONTRIBUTING by @powerman in [2fd651b]
- Replace tail pkg by @powerman in [1117050]
- Start tail before cmd by @powerman in [8a2194d]

[0.9.0]: https://github.com/powerman/dockerize/compare/v0.8.0..v0.9.0
[e923e9e]: https://github.com/powerman/dockerize/commit/e923e9ea8928ac6c55bca7fb3e9d71e012bb25f5
[31c5ad6]: https://github.com/powerman/dockerize/commit/31c5ad6e2e02b17dc91beed581e0c7035cb5f3d9
[2fd651b]: https://github.com/powerman/dockerize/commit/2fd651b94ed424503daa24937795048004cb5baa
[a4cd8c8]: https://github.com/powerman/dockerize/commit/a4cd8c8a8fcc0fa3fd885faf6a9add003006277c
[1117050]: https://github.com/powerman/dockerize/commit/11170507fb4a683a488052ac9c4a9bd572204b85
[8a2194d]: https://github.com/powerman/dockerize/commit/8a2194df7dc4514dbef2b94c29c8b5f9946832c0
[8111f85]: https://github.com/powerman/dockerize/commit/8111f85cd5b8458308e8b69a0459df3e05c8b149
[36b4d86]: https://github.com/powerman/dockerize/commit/36b4d86d7ac50ce5d059a190b260dca56b6983a9
[3fa58cc]: https://github.com/powerman/dockerize/commit/3fa58cccbb8476da27bc7215077ec79fee54747e

## [0.8.0] - 2018-11-21

### 🚀 Added

- Add linux-arm64 by @powerman in [68d2b0e]

### 🔔 Changed

- Add --wait-http-skip-redirect and --wait-http-status-code by Moshe Immerman in [ff294f2]
- Add new flags by @powerman in [006b427]

[0.8.0]: https://github.com/powerman/dockerize/compare/v0.7.0..v0.8.0
[68d2b0e]: https://github.com/powerman/dockerize/commit/68d2b0e58550750aa4afbe6c10ab3203eae3081a
[ff294f2]: https://github.com/powerman/dockerize/commit/ff294f254fba92d5187d7d0871a74c8895d0595b
[006b427]: https://github.com/powerman/dockerize/commit/006b427b2b64b8d8eb209bb007237773327f74f1

## [0.7.0] - 2018-11-18

### 🔔 Changed

- Create LICENSE by @powerman in [e3c230f]
- Update README by @powerman in [93e237d]
- Update repo name to this fork by @powerman in [f97e127]
- Fix conflation of line.Err and t.Err by @sychan in [14d2e83]
- Zero the error counter after successful tail line by @sychan in [6f0e736]
- Fixed up some of the golint warnings, added ability to inject content of INI file into environment before template generation and execution of wrapped program by @sychan in [9c4d877]
- Enable HTTP fetch of environment using custom headers by @sychan in [76a9eac]
- Some cosmetic cleanup, apply validateCert to dependency polling as well by @sychan in [e099856]
- Tweak verbiage by @sychan in [7187c93]
- Set default transport to http.DefaultTransport, docs claim nil will result in DefaultTransport, but actually results in seg fault by @sychan in [dd7aa3a]
- Add options to set uid and gid by @sychan in [7230dac]
- Use alternate implementation of Setuid/Setgid by @sychan in [8f01f95]
- Add a logging message by @sychan in [121378c]
- Move setuid/setguid to goroutine context for program to be run by @sychan in [e76ceb2]
- Move binaries to the master branch by @sychan in [ee103db]
- Get rid of code that bails out after too many failures on tail. by @sychan in [264ece8]
- Get rid of stylistic warnings by @sychan in [39348e3]
- Fix errors in how errors were being handled by @sychan in [f15f0d2]
- Add support for multiline INI entries in -env file by @sychan in [9f36c67]
- Rebuild binaries by @sychan in [68be968]
- Build new binaries by @sychan in [1c2a8d8]
- Rebuilt binaries after merge by @sychan in [010adb9]
- Remove sychan binaries by @powerman in [821067a]
- Drop -euid/-egid flags by @powerman in [f7dbb0c]
- Document features added from sychan fork by @powerman in [f2c8e77]
- Forked and moved over to dep by @calind in [44c9631]
- Recusrsive template generation by @calind in [1273b22]
- Add support for sprig function library by @calind in [4b54fe1]
- Replace hpcloud/tail with tail from google/cadvisor by @calind in [09c6844]
- Add option to skip TLS verification when waiting for https by @calind in [d9cab35]
- Document features added from presslabs fork by @powerman in [e5f81be]
- Release 0.7.0 by @powerman in [04d8042]

[0.7.0]: https://github.com/powerman/dockerize/compare/v0.6.2..v0.7.0
[e3c230f]: https://github.com/powerman/dockerize/commit/e3c230fb96b50eb8e109c1c7ce35a2e264460ce3
[93e237d]: https://github.com/powerman/dockerize/commit/93e237d24f1d9f3003c4fb893bb1f525e4298c55
[f97e127]: https://github.com/powerman/dockerize/commit/f97e1273e43d9592341d50cd9cffe7551d384f45
[14d2e83]: https://github.com/powerman/dockerize/commit/14d2e837a302c0bd0b02daf24a7366b70805f31d
[6f0e736]: https://github.com/powerman/dockerize/commit/6f0e7362f358795b963f1470fa712320d3c7024f
[9c4d877]: https://github.com/powerman/dockerize/commit/9c4d877482fb970584d87e879b631c13bd422e40
[76a9eac]: https://github.com/powerman/dockerize/commit/76a9eacc531befa53c8cc92b76692cad5386b4f4
[e099856]: https://github.com/powerman/dockerize/commit/e0998561245a4bc8e286ffeb4f814b6bd7400bc8
[7187c93]: https://github.com/powerman/dockerize/commit/7187c93565be7358b1cca6a891927497d11c1c68
[dd7aa3a]: https://github.com/powerman/dockerize/commit/dd7aa3a80a6513c6439f424c784e7641b666015e
[7230dac]: https://github.com/powerman/dockerize/commit/7230dac09657808002223cd6844d07979c2591f3
[8f01f95]: https://github.com/powerman/dockerize/commit/8f01f951a8ca70541e992737f8256cb71fc6f5ae
[121378c]: https://github.com/powerman/dockerize/commit/121378c503103ffeebda9fcbaf8a0ec1d4a3f1b4
[e76ceb2]: https://github.com/powerman/dockerize/commit/e76ceb279f6937be3258fb426068f80ceb7d5a38
[ee103db]: https://github.com/powerman/dockerize/commit/ee103db837c5ea3155e28e8e14d93b036260bc84
[264ece8]: https://github.com/powerman/dockerize/commit/264ece831070ddd75f537b4c4ed0c3ffcf224702
[39348e3]: https://github.com/powerman/dockerize/commit/39348e368d8d302ff22796934a7294b6aaabd963
[f15f0d2]: https://github.com/powerman/dockerize/commit/f15f0d2c62165ebbbc3fd13c143934dfa26d884e
[9f36c67]: https://github.com/powerman/dockerize/commit/9f36c673d7cdef057c20cb2a3b876cf2d5208807
[68be968]: https://github.com/powerman/dockerize/commit/68be9687804cbaceb67f666b7df1dc06312508d7
[1c2a8d8]: https://github.com/powerman/dockerize/commit/1c2a8d81f8b0793fab2d1dd80420f0c382a5fe1f
[010adb9]: https://github.com/powerman/dockerize/commit/010adb98cc0bad9bba0b7ac1a9eab52a39c70669
[821067a]: https://github.com/powerman/dockerize/commit/821067ae2fb328ffe10dee41c5264e67f03d0412
[f7dbb0c]: https://github.com/powerman/dockerize/commit/f7dbb0c6ccc31bc6a4e47926195a29a477e932e8
[f2c8e77]: https://github.com/powerman/dockerize/commit/f2c8e773317aaa069cb37e0f2ca296a153e5bccf
[44c9631]: https://github.com/powerman/dockerize/commit/44c96313f453dc68b78f718da7c0e4cad81ee9c6
[1273b22]: https://github.com/powerman/dockerize/commit/1273b22d3a8d2e93388e5c74ad5e6412eb96ec60
[4b54fe1]: https://github.com/powerman/dockerize/commit/4b54fe1f95a53200e12f83d1334e12a0202d234b
[09c6844]: https://github.com/powerman/dockerize/commit/09c6844f1ff7f8698e496fbfbaf18ce444c32c27
[d9cab35]: https://github.com/powerman/dockerize/commit/d9cab354a85d5a73969befa31b985ee6777f41a1
[e5f81be]: https://github.com/powerman/dockerize/commit/e5f81be9285c96c7311340d693661c14f84dc86c
[04d8042]: https://github.com/powerman/dockerize/commit/04d8042332beb2ada17c2caaddf215a232606baf

## [0.6.2] - 2018-11-18

### 🔔 Changed

- Checking for creation of logfile, without CPU spin, but bail if too many errors by @sychan in [28ad938]
- Lower the retry count to 30 by @sychan in [aecc6fc]
- Update to Go 1.11 modules by @powerman in [8d6425a]
- Automate releases with CircleCI and ghr by @powerman in [bf65c72]

[0.6.2]: https://github.com/powerman/dockerize/compare/v0.6.1..v0.6.2
[28ad938]: https://github.com/powerman/dockerize/commit/28ad938ac86db44f4ae5323419b408be43582b56
[aecc6fc]: https://github.com/powerman/dockerize/commit/aecc6fcf2f04bf977f8d3ee41ac7d477cebfb626
[8d6425a]: https://github.com/powerman/dockerize/commit/8d6425a996fb7d285750f88eb6b76bc009be82c1
[bf65c72]: https://github.com/powerman/dockerize/commit/bf65c729187095cbfbea1ff2371395267d79aa9d

## [0.6.1] - 2018-03-24

### 🔔 Changed

- Update v0.6.0 by @jwilder in [b852967]
- Add build for i386 architecture by @jacobmassey in [85a884e]
- Fix 100% cpu util when tailing file by @jwilder in [4c86ed7]
- Fix #100 allowing to tail named pipes by Brice Figureau in [0400d2c]
- Update v0.6.1 by @jwilder in [7c5cd7c]

[0.6.1]: https://github.com/powerman/dockerize/compare/v0.6.0..v0.6.1
[b852967]: https://github.com/powerman/dockerize/commit/b852967876e106958dcfd3205623defe8589e4f8
[85a884e]: https://github.com/powerman/dockerize/commit/85a884efae87ef681823edf0c02008de85e713b5
[4c86ed7]: https://github.com/powerman/dockerize/commit/4c86ed7fc174282230a92f151c65e69ee4704bf3
[0400d2c]: https://github.com/powerman/dockerize/commit/0400d2c630b27acf8dc821e7c87233ff3fc176d8
[7c5cd7c]: https://github.com/powerman/dockerize/commit/7c5cd7c34dcf1c81f6b4db132ebceabdaae17153

## [0.6.0] - 2017-11-21

### 🔔 Changed

- Update hpcloud/tail dep by @jwilder in [14524ea]
- Don't trap sigquit so that a stack trace can be forced by @jwilder in [b16c4dd]
- Replace -force w/ -no-overwrite by @jwilder in [5366a45]
- Add file wait by @cloverstd in [492e1c8]
- Fix some problems by @cloverstd in [cf3fde4]
- Add file to help usage by @jwilder in [f1ec3af]

[0.6.0]: https://github.com/powerman/dockerize/compare/v0.5.0..v0.6.0
[14524ea]: https://github.com/powerman/dockerize/commit/14524ea660f840b546720b9b9e3300a1ccdfb1cc
[b16c4dd]: https://github.com/powerman/dockerize/commit/b16c4ddb23f9ebf2211f8394184c6f9145ff083c
[5366a45]: https://github.com/powerman/dockerize/commit/5366a4581f8c6e608f7d448d21884d7a370cca35
[492e1c8]: https://github.com/powerman/dockerize/commit/492e1c8bc66dcc751be57e25c5fbe912ffacbf97
[cf3fde4]: https://github.com/powerman/dockerize/commit/cf3fde4fe410ae92ddf4dfd94d6d8ac1e4d12ff8
[f1ec3af]: https://github.com/powerman/dockerize/commit/f1ec3af610ad5e96d6349984e93e1df0b447dbd5

## [0.5.0] - 2017-06-13

### 🔔 Changed

- Add installation for Alpine images by @mstrzele in [5ec5b8d]
- Update readme description by @jwilder in [c35e064]
- Add link to alpine binaries by @jwilder in [bc533cc]
- Make the image usable as a standalone app by @ArturGajowy in [a19676d]
- Update alpine image version by @jwilder in [887fccc]
- Fix markdown typo in README.md by @PuKoren in [89a111e]
- Add OSX build by @jwilder in [6a43782]
- Use multi-stage build by @jwilder in [041ba57]
- Add for loop support by @jwilder in [c49af6b]
- Avoid generation if the file exists by @aacebedo in [6c5a23d]
- Passed gofmt by @aacebedo in [09fe6ae]
- Added -force flag on README by @aacebedo in [c968f13]
- Remove commented code by @jwilder in [71df599]
- Update v0.5.0 by @jwilder in [0ea82f3]

[0.5.0]: https://github.com/powerman/dockerize/compare/v0.4.0..v0.5.0
[5ec5b8d]: https://github.com/powerman/dockerize/commit/5ec5b8d52310bed50bd521e7b2ddbc3f30c58c5c
[c35e064]: https://github.com/powerman/dockerize/commit/c35e0644909d9a7ca0067040e849959e4de600f1
[bc533cc]: https://github.com/powerman/dockerize/commit/bc533cc7d20f8beae139a1a661a2756bb55d1e51
[a19676d]: https://github.com/powerman/dockerize/commit/a19676dc43e74c4858f787b879cd7495133bd3d1
[887fccc]: https://github.com/powerman/dockerize/commit/887fcccfa2a166c81b4c32d6d9b46b11c21ef136
[89a111e]: https://github.com/powerman/dockerize/commit/89a111e442b76fabafb1bdc496f3d12be8ebb448
[6a43782]: https://github.com/powerman/dockerize/commit/6a43782b23036429cc9253a26f7393d529771c67
[041ba57]: https://github.com/powerman/dockerize/commit/041ba57dd631cb56a6612cf138c75a10fe112380
[c49af6b]: https://github.com/powerman/dockerize/commit/c49af6b9a16efbadba45187d138c24111bbf4d48
[6c5a23d]: https://github.com/powerman/dockerize/commit/6c5a23da73182a559c5a8606906afa762332c2ca
[09fe6ae]: https://github.com/powerman/dockerize/commit/09fe6ae82552437eba8615ec43e5d31ff76791ea
[c968f13]: https://github.com/powerman/dockerize/commit/c968f138018563bb54424a1851ba6e5c551a9502
[71df599]: https://github.com/powerman/dockerize/commit/71df5993cbd1360a6a2335554f72ba504dde6dc2
[0ea82f3]: https://github.com/powerman/dockerize/commit/0ea82f3f26bb1f5629e16dccd66e46508f861b5f

## [0.4.0] - 2017-04-04

### 🔔 Changed

- Add alpine linux support by @jwilder in [5ce77d2]
- Fix base image instructions by @jwilder in [e5e60a8]
- Rename dockerize.go to main.go by @jwilder in [f60f2f9]
- Fix failed http wait not waiting by @jwilder in [3f7d362]
- Add -wait-retry-interval by @jwilder in [0a48b87]
- Update v0.4.0 by @jwilder in [3cf2fbe]

### 🐛 Fixed

- Fixed http wait variable scope error by @cloverstd in [9c137ec]

[0.4.0]: https://github.com/powerman/dockerize/compare/v0.3.0..v0.4.0
[5ce77d2]: https://github.com/powerman/dockerize/commit/5ce77d2a8b66dfff1d5c338e6b4f3fda9b21912c
[e5e60a8]: https://github.com/powerman/dockerize/commit/e5e60a8cbaf70a9a452b332e1d0741752890ae8c
[9c137ec]: https://github.com/powerman/dockerize/commit/9c137ecec6460fa1ddf0f65ac99f8500f1551a78
[f60f2f9]: https://github.com/powerman/dockerize/commit/f60f2f9d705c5bf047be206ed8001fd98b8a1a86
[3f7d362]: https://github.com/powerman/dockerize/commit/3f7d362e7dc2b5a7b9cf97ef8e1076ad8db3aea5
[0a48b87]: https://github.com/powerman/dockerize/commit/0a48b87796a9bbe393ddc9fcdf698919d0cce1b2
[3cf2fbe]: https://github.com/powerman/dockerize/commit/3cf2fbeb0f7bc77b0d96ef6254c0cc7515b16605

## [0.3.0] - 2016-12-01

### 🔔 Changed

- Add waiting for udp, udp4 and udp6 ports. by @metmajer in [a10a6a1]
- Add https to list of supported schemes in log message. by @metmajer in [628e449]
- Revert "Add waiting for udp, udp4 and udp6 ports." by @jwilder in [33d77d5]
- Implement functions atoi and add by @metamode in [4fe0312]
- Remove needless atoi function by @metamode in [1bd841d]
- Update doc, env version and syntax highlignt by @xizhibei in [c5a6e69]
- Add timeout information to README by @samjarrett in [86bf4ef]
- Add unit to timeout information example by Kevin Wittek in [cfe430a]
- Create isTrue function and make it available to templates. by Christoph E. Driessen in [052064d]
- Add documentation for isTrue, upper and lower to the README. by Christoph E. Driessen in [22347c7]
- Rename argument bool to s and reformat code. by Christoph E. Driessen in [161d786]
- Add optional header flag for web requests by @w4tson in [4e8fb88]
- Gofmt formatting by @w4tson in [4c37d5c]
- Rename headers to wait-http-headers by @w4tson in [c9c6092]
- TrimSpace on header and value by @w4tson in [fe8f520]
- Validate when headers are provided with no wait option by @w4tson in [670307a]
- Update readme to include renamed header by @w4tson in [18bed81]
- If host could not be resolved, the loop starts an infinite loop of dns queries by @adrianlzt in [e0e1b0b]
- Fixed bug with layers in Dockerfile. Simplified RUN commands to reduce layers. by AndreasAugustin in [3560aa0]
- Access JSON Content by Lucas Bremgartner in [7378e07]
- Update GLOCKFILE by Lucas Bremgartner in [c3c850f]
- Use forked version of gojq by @jwilder in [3abf660]
- Remove dockerize tarball after installing by @neiljain in [289a226]
- Allow template to be a whole directory by Lucas Bremgartner in [4c2d7b1]
- Update README for template directory by Lucas Bremgartner in [68baa12]
- Moved generateDir code to separate func by Lucas Bremgartner in [e9ccc3c]
- Add deps target by @jwilder in [a16fa2c]
- Add unix socket waiting support by @jwilder in [8016f3f]
- Update v0.3.0 by @jwilder in [f4e513e]

[0.3.0]: https://github.com/powerman/dockerize/compare/v0.2.0..v0.3.0
[a10a6a1]: https://github.com/powerman/dockerize/commit/a10a6a1de3e122b361030c58edfb52c1f836e9c9
[628e449]: https://github.com/powerman/dockerize/commit/628e4495235f162d3cc17ee702392bc5f3712d21
[33d77d5]: https://github.com/powerman/dockerize/commit/33d77d5c33f1cdeda7dc123d9626e0e5ebaed36b
[4fe0312]: https://github.com/powerman/dockerize/commit/4fe0312623887ba800dc298c83e1818f231fcd20
[1bd841d]: https://github.com/powerman/dockerize/commit/1bd841d507e4240bbd52d0c641f3f1db97b49980
[c5a6e69]: https://github.com/powerman/dockerize/commit/c5a6e69979678c08a514560a56c8d15248302c42
[86bf4ef]: https://github.com/powerman/dockerize/commit/86bf4efdbad60e84b71d43d861ae2fe4db970766
[cfe430a]: https://github.com/powerman/dockerize/commit/cfe430af899209246f3ed5e58ba8b4f0b4751a81
[052064d]: https://github.com/powerman/dockerize/commit/052064dea11b93f4c5f7d60e48ba5033d1b9036b
[22347c7]: https://github.com/powerman/dockerize/commit/22347c7dd6015a15254e85d674084d8f93663570
[161d786]: https://github.com/powerman/dockerize/commit/161d7862dd4dc344e68962a651e6fd9e4fb887b3
[4e8fb88]: https://github.com/powerman/dockerize/commit/4e8fb8873a004a26412fae74d6bb9045c2b72f22
[4c37d5c]: https://github.com/powerman/dockerize/commit/4c37d5c838b024b142d51bcb3a596dc14458b6e2
[c9c6092]: https://github.com/powerman/dockerize/commit/c9c6092d0f442f2aaf6ed6739dc5bc0bf524e71e
[fe8f520]: https://github.com/powerman/dockerize/commit/fe8f520c6a9d0bb1d0767bc144101a2b803d96f1
[670307a]: https://github.com/powerman/dockerize/commit/670307a4f54960c79e57cd15c88074dea03a137b
[18bed81]: https://github.com/powerman/dockerize/commit/18bed812ef00f634ceb418ac9946b093763fe678
[e0e1b0b]: https://github.com/powerman/dockerize/commit/e0e1b0b68cd9a005b94068aa9fb1ce3305cca575
[3560aa0]: https://github.com/powerman/dockerize/commit/3560aa03abf650bd1836bd2fb7acc266f5a239c6
[7378e07]: https://github.com/powerman/dockerize/commit/7378e07b329e91f7ee4313de1e41cb28223dadfb
[c3c850f]: https://github.com/powerman/dockerize/commit/c3c850f2e447b1f5d6a365d38fd946ae3269d62c
[3abf660]: https://github.com/powerman/dockerize/commit/3abf6604b918f38e4c1ff740d4a295187e605249
[289a226]: https://github.com/powerman/dockerize/commit/289a22695f628f7fc2c1374418d40e8d2fd59e7d
[4c2d7b1]: https://github.com/powerman/dockerize/commit/4c2d7b1c30a1fb1b30effad5e907777d9b36b512
[68baa12]: https://github.com/powerman/dockerize/commit/68baa12bb27f99a33ad7370c62f502e3cd35ac45
[e9ccc3c]: https://github.com/powerman/dockerize/commit/e9ccc3c69280f855433efd9d89c649c3d2a8f2e4
[a16fa2c]: https://github.com/powerman/dockerize/commit/a16fa2cf65f25408922e292c16ae1b35c9941436
[8016f3f]: https://github.com/powerman/dockerize/commit/8016f3f8531e1d5c2d4a16512693d49888c0663b
[f4e513e]: https://github.com/powerman/dockerize/commit/f4e513ecc4b1917696a92ddf61a6e44b855997fe

## [0.2.0] - 2016-01-25

### 🔔 Changed

- Fix suspected typo - missing "not" in README by Gunnar Andersson in [4f51129]
- Add support for polling. On overlayfs inotify does not function properly this allows for a workaround. by @sstarcher in [f69a7c6]
- Update v0.2.0 by @jwilder in [1bdcc29]
- Fix panic when tailed file does not exist by @jwilder in [d5cf86a]

[0.2.0]: https://github.com/powerman/dockerize/compare/v0.0.4..v0.2.0
[4f51129]: https://github.com/powerman/dockerize/commit/4f511291451928e6e036936c31a751afb2f33819
[f69a7c6]: https://github.com/powerman/dockerize/commit/f69a7c6dcf15e6a70b33e0dc15039fab511e5ba8
[1bdcc29]: https://github.com/powerman/dockerize/commit/1bdcc2916332409d0b191a65875d99003244084f
[d5cf86a]: https://github.com/powerman/dockerize/commit/d5cf86a81ba8ac370f30dc613029c195f1209811

## [0.0.4] - 2015-10-27

### 🔔 Changed

- Fix build version compile warning by @jwilder in [e77f845]
- Complete template functions' documentation by @thomasleveil in [ef8a494]
- Imporve usage documentation by @jwilder in [efe541f]
- Allow to be rendered to stdout by @jwilder in [3854f2b]
- Make command optional by @jwilder in [401d864]
- Add stdout template rendering example to README by @jwilder in [1016085]
- Fix timeout when handling signals by @jwilder in [fade489]
- Update example Dockerfile to work with signals correctly by @jwilder in [d3f197a]

[0.0.4]: https://github.com/powerman/dockerize/compare/%40%7B10year%7D..v0.0.4
[e77f845]: https://github.com/powerman/dockerize/commit/e77f845c08cd84b0cf42e966f1743ad55a7ee29e
[ef8a494]: https://github.com/powerman/dockerize/commit/ef8a494412d9c614d6f0bbe9bcdbaede6228e304
[efe541f]: https://github.com/powerman/dockerize/commit/efe541f178a3191cf0b81d837cc9b272f255ff80
[3854f2b]: https://github.com/powerman/dockerize/commit/3854f2b52886ed5ea358f80d4442da092f4a80b3
[401d864]: https://github.com/powerman/dockerize/commit/401d864bd0ced51c4fad61277419e680690e33fb
[1016085]: https://github.com/powerman/dockerize/commit/1016085ecc199a503a90a07509c8c28052a821dc
[fade489]: https://github.com/powerman/dockerize/commit/fade4894b46fbd605d46589d03b9285fad372ad7
[d3f197a]: https://github.com/powerman/dockerize/commit/d3f197a8946a417fa3658eac048f6a61b874eb9a

## [0.0.3] - 2015-10-06

### 🔔 Changed

- Will now exit with status 0 when sub command finishes, even if tailing logs. Will also exit with the same exit status as sub process. See #4 by @ianneub in [8cde798]
- Added support for handling signals. If the subprocess does not terminate within 10 seconds of receiving the signal, it will be killed. The program will now exit cleanly on subcommand success (instead of forcing an os.Exit(0). by @ianneub in [6909d0e]
- Provide arm builds by @aegypius in [4e53efc]
- Fix go fmt by Jason Wilder in [1e45a4b]
- Fix tail Cleanup by @sebest in [4f79876]
- Update tail dependency by @jwilder in [d229938]
- Update for v0.0.3 by @jwilder in [7570247]

[0.0.3]: https://github.com/powerman/dockerize/compare/v0.0.2..v0.0.3
[8cde798]: https://github.com/powerman/dockerize/commit/8cde798e41317e807e853c14bd6c5a5494c7f6c2
[6909d0e]: https://github.com/powerman/dockerize/commit/6909d0e71943c597112b49a78411759e0cb1d572
[4e53efc]: https://github.com/powerman/dockerize/commit/4e53efcee904307cfe2740ee95169d5238b87c7b
[1e45a4b]: https://github.com/powerman/dockerize/commit/1e45a4b7900f942bc1974fd6561f3943b6bdce62
[4f79876]: https://github.com/powerman/dockerize/commit/4f7987685d15c1ee82793d1759533ae3a28735df
[d229938]: https://github.com/powerman/dockerize/commit/d2299387246b7b9d0b6c40b1a0f009206794f166
[7570247]: https://github.com/powerman/dockerize/commit/757024796c617caff7a4bca0ef97a4fd1356c963

## [0.0.2] - 2014-11-21

### 🔔 Changed

- Blog posts by Jason Wilder in [8ac2108]
- Deadlock fix by @jaycyb in [a4dbf30]
- Move wg.Done() to top of func by Jason Wilder in [91ee9fc]
- Update v0.0.2 links by Jason Wilder in [bbd8428]

[0.0.2]: https://github.com/powerman/dockerize/compare/v0.0.1..v0.0.2
[8ac2108]: https://github.com/powerman/dockerize/commit/8ac210809b81af308636b759289f6c26da6478e9
[a4dbf30]: https://github.com/powerman/dockerize/commit/a4dbf30a9c8822b1265141df18edd5f8562aabff
[91ee9fc]: https://github.com/powerman/dockerize/commit/91ee9fc405c1e9ce0654ffe7c624a75e1ecd8590
[bbd8428]: https://github.com/powerman/dockerize/commit/bbd842858a38b938ee1d6cdd241cfc8e0efad8db

## [0.0.1] - 2014-10-13

### 🔔 Changed

- Initial commit by Jason Wilder in [482f216]

[0.0.1]: https://github.com/powerman/dockerize/compare/%40%7B10year%7D..v0.0.1
[482f216]: https://github.com/powerman/dockerize/commit/482f216c924848f418d4d51e30b3123038e86bb5

<!-- generated by git-cliff -->
