## [0.79.3](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.79.2...v0.79.3) (2027-01-02)

### :bug: Fixes

* **rules:** merge a rule's vulnerabilityAlerts into the inherited object ([7764335](https://git.ole-hartwig.eu/pinup/pinup/commit/7764335ee9afa31aaf7b5026e4bdbcafdaa09344))

### :white_check_mark: Tests

* **cmd:** read the security suffix of a lower-cased title ([afa7c0a](https://git.ole-hartwig.eu/pinup/pinup/commit/afa7c0aab4b9c6ac93132492dd8f3ea11e804756))

## [0.79.2](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.79.1...v0.79.2) (2027-01-01)

### :bug: Fixes

* **run:** skip a project with merge requests off or an empty repository ([bc05865](https://git.ole-hartwig.eu/pinup/pinup/commit/bc05865bb9d0f40aaf61a2079f7af21d04be5b2e))

## [0.79.1](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.79.0...v0.79.1) (2027-01-01)

### :bug: Fixes

* **runner:** leave a branch with foreign commits as a warning, not a failure ([c4e15f9](https://git.ole-hartwig.eu/pinup/pinup/commit/c4e15f97d274da1e98ddf511883229c6fff206a0))

### :white_check_mark: Tests

* **runner:** expect a held outcome for a branch with foreign commits ([2d31638](https://git.ole-hartwig.eu/pinup/pinup/commit/2d316387e077f784d939599947775647e2dfb8ce))

## [0.79.0](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.78.1...v0.79.0) (2027-01-01)

### :sparkles: Features

* **runner:** rebuild a failed security request once the default branch moved past it ([d1ad613](https://git.ole-hartwig.eu/pinup/pinup/commit/d1ad61311e2277f2ebd56a4c99d0f4f2ed2ba335))

### :white_check_mark: Tests

* **runner:** name the current prefix when a branch is under none ([31edc79](https://git.ole-hartwig.eu/pinup/pinup/commit/31edc7918b10920dc4d47abe66a43ad6bf84ebf8))

## [0.78.1](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.78.0...v0.78.1) (2027-01-01)

### :bug: Fixes

* **arm-watch:** arm only requests the bot opened, from its branch, signed by its key ([9f1258c](https://git.ole-hartwig.eu/pinup/pinup/commit/9f1258ca0a208b84905794c8927e3af980fae0db))

### :repeat: Continuous Integrations

* **deps:** update registry.ole-hartwig.eu/devops/images/pinup:0 docker digest to 92846e8 ([283f86b](https://git.ole-hartwig.eu/pinup/pinup/commit/283f86b5acd166bb0cb926666019d946566803c1))

## [0.78.0](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.77.0...v0.78.0) (2026-12-31)

### :sparkles: Features

* **customds:** read html documents, every <a href> a release ([bdb2746](https://git.ole-hartwig.eu/pinup/pinup/commit/bdb27464415e016913c7b2e5ceecb6d64de6ffe5)) ([!418](https://git.ole-hartwig.eu/pinup/pinup/merge_requests/418))

## [0.77.0](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.76.0...v0.77.0) (2026-12-31)

### :sparkles: Features

* **planner:** read extractVersion major/minor/patch groups ([6493746](https://git.ole-hartwig.eu/pinup/pinup/commit/6493746e56a0a7e98eae88fd7bcf761f90b62603))

## [0.76.0](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.75.1...v0.76.0) (2026-12-31)

### :sparkles: Features

* **npm:** honour @scope:registry from the nearest .npmrc for lookups ([b5f4049](https://git.ole-hartwig.eu/pinup/pinup/commit/b5f4049ce92fca2992df6b1e96e58f8b73accd90))

### :white_check_mark: Tests

* use neutral references in comments and test data ([7d30693](https://git.ole-hartwig.eu/pinup/pinup/commit/7d30693f83e4c319ba1d42a7cf743a3b61f6fc6f))

### :repeat: Continuous Integrations

* **deps:** update registry.ole-hartwig.eu/devops/images/pinup:0 docker digest to f49cd67 ([8244b6d](https://git.ole-hartwig.eu/pinup/pinup/commit/8244b6dcbfd1a954c4de023d61fd718e24ecfe63))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.5 docker digest to 2baae3a ([313c3ca](https://git.ole-hartwig.eu/pinup/pinup/commit/313c3ca1f056c0331c02b82aa28768a71153898e))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.5 docker digest to c6fae16 ([eb3f0d0](https://git.ole-hartwig.eu/pinup/pinup/commit/eb3f0d030f8546d1b795845948ec2135224e75cf))
* **deps:** update registry.ole-hartwig.eu/devops/images/pinup:0 docker digest to b953ec4 ([0c559d7](https://git.ole-hartwig.eu/pinup/pinup/commit/0c559d7907c5ae76f5ae1633e3903ea20ba9b3e0))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.5 docker digest to 16e4a9a ([20757cb](https://git.ole-hartwig.eu/pinup/pinup/commit/20757cb3d559906b71516eea2c5000152d825754))
* **deps:** update registry.ole-hartwig.eu/devops/images/pinup:0 docker digest to e640f7d ([994c072](https://git.ole-hartwig.eu/pinup/pinup/commit/994c072ccf5fcc557d6f2fe9d04102d0565a40ed))
* **deps:** update registry.ole-hartwig.eu/devops/images/pinup:0 docker digest to e2303e0 ([5bdea47](https://git.ole-hartwig.eu/pinup/pinup/commit/5bdea47d3d9e36e4748637bb2a4b1697d60647fd))
* **deps:** update registry.ole-hartwig.eu/devops/images/pinup:0 docker digest to 8f0f827 ([638ab3a](https://git.ole-hartwig.eu/pinup/pinup/commit/638ab3a1a442851e0aee3a3202455c14a1230989))
* **deps:** update registry.ole-hartwig.eu/devops/images/pinup:0 docker digest to 3d86c8a ([8411afc](https://git.ole-hartwig.eu/pinup/pinup/commit/8411afc742f386f54e5ce7016a900dbdf92971ca))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.5 docker digest to dd1ba3a ([a67683d](https://git.ole-hartwig.eu/pinup/pinup/commit/a67683d2b975e820278d60f3086afa97ac7ca582))
* **deps:** update registry.ole-hartwig.eu/devops/images/pinup:0 docker digest to 7f93b41 ([f58ded8](https://git.ole-hartwig.eu/pinup/pinup/commit/f58ded84bfd2861a5acc699975332e890fdbec22))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.5 docker digest to f1a9ba0 ([1d0ddb9](https://git.ole-hartwig.eu/pinup/pinup/commit/1d0ddb9262e85f8a313f4980ffc78549cbfd5c7b))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.5 docker digest to 1327340 ([76061e7](https://git.ole-hartwig.eu/pinup/pinup/commit/76061e71959e436393c05d4efc3da947a54c13f8))
* **deps:** update registry.ole-hartwig.eu/devops/images/pinup:0 docker digest to 0da47e4 ([07becaf](https://git.ole-hartwig.eu/pinup/pinup/commit/07becaf21d66cec7fe3008e5e540c04490d6b489))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.5 docker digest to 00f34bd ([a2dbbe6](https://git.ole-hartwig.eu/pinup/pinup/commit/a2dbbe673feb79563e5f4eea202879a0a873d52d))
* **deps:** update registry.ole-hartwig.eu/devops/images/pinup:0 docker digest to bcc7c72 ([03aedd1](https://git.ole-hartwig.eu/pinup/pinup/commit/03aedd12ece14d2c5d061088fb959199c533d355))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.5 docker digest to de5b925 ([b8e69d3](https://git.ole-hartwig.eu/pinup/pinup/commit/b8e69d346e96844b0affeb360846f3454407cb64))
* **deps:** update registry.ole-hartwig.eu/devops/images/pinup:0 docker digest to 1cb5ccd ([77f63c2](https://git.ole-hartwig.eu/pinup/pinup/commit/77f63c2ebca6589e461615d3ddbaab01932040db))
* start the runner fast lane with inputs, not variables ([b4e83cb](https://git.ole-hartwig.eu/pinup/pinup/commit/b4e83cb6dc3759ed159fbb16250f5056b84f5ab6))
* **update:** read the bot's write token from OpenBao ([fbb159d](https://git.ole-hartwig.eu/pinup/pinup/commit/fbb159dee37b05b0d78b462998e6e7d5af823336))
* **deps:** update registry.ole-hartwig.eu/devops/images/pinup:0 docker digest to c885c35 ([e6be13f](https://git.ole-hartwig.eu/pinup/pinup/commit/e6be13f7f11aa435331adf1a81709d153b55a780))

## [0.75.1](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.75.0...v0.75.1) (2026-12-21)

### :repeat: Chores

* **deps:** update dependency registry.ole-hartwig.eu/devops/images/franken-php/ci to v3.4.143-8.5 ([4f15788](https://git.ole-hartwig.eu/pinup/pinup/commit/4f157884c04a2ca78648f16e87caa344fe55d0a7))

## [0.75.0](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.74.6...v0.75.0) (2026-12-20)

### :sparkles: Features

* **security:** vulnerabilityAlerts.automergeMajorDelay waits before a major fix merges ([22e9e15](https://git.ole-hartwig.eu/pinup/pinup/commit/22e9e15b82f9078a807202cab00aa22cf53dc0b6))

### :repeat: Continuous Integrations

* **deps:** update registry.ole-hartwig.eu/devops/images/pinup:0 docker digest to f2c5ead ([d1938a3](https://git.ole-hartwig.eu/pinup/pinup/commit/d1938a3a9b5641e66c54a4c3753b5d8412c50b48))
* **deps:** update registry.ole-hartwig.eu/devops/images/pinup:0 docker digest to de819b2 ([7f5f6d7](https://git.ole-hartwig.eu/pinup/pinup/commit/7f5f6d7db43fc70828628b3701f9ffb958230dc2))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.5 docker digest to 68e51a1 ([156f648](https://git.ole-hartwig.eu/pinup/pinup/commit/156f648408bbfb2a9d209ab7b4c41cb60bb13a9d))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.5 docker digest to 300aaa8 ([4686999](https://git.ole-hartwig.eu/pinup/pinup/commit/468699967634eac69cab73e0db413813c9fe4792))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.5 docker digest to 6db4fad ([c44ce3c](https://git.ole-hartwig.eu/pinup/pinup/commit/c44ce3cbb4ee5fe90366ea8be87423a4b07b19bf))
* **deps:** update registry.ole-hartwig.eu/devops/images/pinup:0 docker digest to 306b40a ([3d16c70](https://git.ole-hartwig.eu/pinup/pinup/commit/3d16c70afb04ae595b867499e8f7a5418f42a42a))
* **deps:** update registry.ole-hartwig.eu/devops/images/pinup:0 docker digest to 339660e ([a89a986](https://git.ole-hartwig.eu/pinup/pinup/commit/a89a986e7b3f88eceeb201a8b8b76c629db0ebe9))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.5 docker digest to 97ac1df ([ce7da14](https://git.ole-hartwig.eu/pinup/pinup/commit/ce7da14631b72015d486da67f8b2bba39f7bcd40))
* GitHub mirror and release take their token from OpenBao ([11ef8dd](https://git.ole-hartwig.eu/pinup/pinup/commit/11ef8dd66a6d991d0a8a54d277d9ee228874ff99))

## [0.74.6](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.74.2...v0.74.6) (2026-12-16)

### :bug: Fixes

* **runner:** give the last slots to branches whose window is open ([049db1d](https://git.ole-hartwig.eu/pinup/pinup/commit/049db1d8b96edb9d7c0584d46f99ecf502ea2b6b))
* **runner:** co-resolve security refreshes that change nothing alone ([5a365ae](https://git.ole-hartwig.eu/pinup/pinup/commit/5a365ae4d0d15a7968033f03fa6c293012668809))

### :repeat: Continuous Integrations

* a failed GitHub mirror or release no longer withdraws the release ([43fc521](https://git.ole-hartwig.eu/pinup/pinup/commit/43fc52151a32d7213a4ecfd58aa55bb4084c02e3))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.5 docker digest to f219cb3 ([ea9474b](https://git.ole-hartwig.eu/pinup/pinup/commit/ea9474be5008382834f529d271ea6907bf98f6e1))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.5 docker digest to 22adb7e ([8c353c8](https://git.ole-hartwig.eu/pinup/pinup/commit/8c353c820a885ad9548aab5d703a3478679df3fc))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.5 docker digest to 782fd4e ([d761be7](https://git.ole-hartwig.eu/pinup/pinup/commit/d761be70aefc07830ddad2317a1469df5f55f35e))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.5 docker digest to d7234c3 ([119eca6](https://git.ole-hartwig.eu/pinup/pinup/commit/119eca6b5d180d805f87d1dcf15c4c5e8c284cf3))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.5 docker digest to 625c506 ([97364b8](https://git.ole-hartwig.eu/pinup/pinup/commit/97364b87c17f62c04421ca073df31a71686e728a))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.5 docker digest to c17489a ([a76e602](https://git.ole-hartwig.eu/pinup/pinup/commit/a76e602dc66e0f21bdea9270ef6163387727e61a))

## [0.74.5](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.74.4...v0.74.5) (2026-12-16)

### :bug: Fixes

* **runner:** give the last slots to branches whose window is open ([049db1d](https://git.ole-hartwig.eu/pinup/pinup/commit/049db1d8b96edb9d7c0584d46f99ecf502ea2b6b))
* **runner:** co-resolve security refreshes that change nothing alone ([5a365ae](https://git.ole-hartwig.eu/pinup/pinup/commit/5a365ae4d0d15a7968033f03fa6c293012668809))

### :repeat: Continuous Integrations

* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.5 docker digest to f219cb3 ([ea9474b](https://git.ole-hartwig.eu/pinup/pinup/commit/ea9474be5008382834f529d271ea6907bf98f6e1))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.5 docker digest to 22adb7e ([8c353c8](https://git.ole-hartwig.eu/pinup/pinup/commit/8c353c820a885ad9548aab5d703a3478679df3fc))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.5 docker digest to 782fd4e ([d761be7](https://git.ole-hartwig.eu/pinup/pinup/commit/d761be70aefc07830ddad2317a1469df5f55f35e))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.5 docker digest to d7234c3 ([119eca6](https://git.ole-hartwig.eu/pinup/pinup/commit/119eca6b5d180d805f87d1dcf15c4c5e8c284cf3))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.5 docker digest to 625c506 ([97364b8](https://git.ole-hartwig.eu/pinup/pinup/commit/97364b87c17f62c04421ca073df31a71686e728a))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.5 docker digest to c17489a ([a76e602](https://git.ole-hartwig.eu/pinup/pinup/commit/a76e602dc66e0f21bdea9270ef6163387727e61a))

## [0.74.4](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.74.2...v0.74.4) (2026-12-15)

### :bug: Fixes

* **runner:** co-resolve security refreshes that change nothing alone ([5a365ae](https://git.ole-hartwig.eu/pinup/pinup/commit/5a365ae4d0d15a7968033f03fa6c293012668809))

### :repeat: Continuous Integrations

* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.5 docker digest to 22adb7e ([8c353c8](https://git.ole-hartwig.eu/pinup/pinup/commit/8c353c820a885ad9548aab5d703a3478679df3fc))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.5 docker digest to 782fd4e ([d761be7](https://git.ole-hartwig.eu/pinup/pinup/commit/d761be70aefc07830ddad2317a1469df5f55f35e))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.5 docker digest to d7234c3 ([119eca6](https://git.ole-hartwig.eu/pinup/pinup/commit/119eca6b5d180d805f87d1dcf15c4c5e8c284cf3))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.5 docker digest to 625c506 ([97364b8](https://git.ole-hartwig.eu/pinup/pinup/commit/97364b87c17f62c04421ca073df31a71686e728a))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.5 docker digest to c17489a ([a76e602](https://git.ole-hartwig.eu/pinup/pinup/commit/a76e602dc66e0f21bdea9270ef6163387727e61a))

## [0.74.3](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.74.2...v0.74.3) (2026-12-15)

### :bug: Fixes

* **runner:** co-resolve security refreshes that change nothing alone ([5a365ae](https://git.ole-hartwig.eu/pinup/pinup/commit/5a365ae4d0d15a7968033f03fa6c293012668809))

### :repeat: Continuous Integrations

* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.5 docker digest to 782fd4e ([d761be7](https://git.ole-hartwig.eu/pinup/pinup/commit/d761be70aefc07830ddad2317a1469df5f55f35e))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.5 docker digest to d7234c3 ([119eca6](https://git.ole-hartwig.eu/pinup/pinup/commit/119eca6b5d180d805f87d1dcf15c4c5e8c284cf3))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.5 docker digest to 625c506 ([97364b8](https://git.ole-hartwig.eu/pinup/pinup/commit/97364b87c17f62c04421ca073df31a71686e728a))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.5 docker digest to c17489a ([a76e602](https://git.ole-hartwig.eu/pinup/pinup/commit/a76e602dc66e0f21bdea9270ef6163387727e61a))

## [0.74.2](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.74.1...v0.74.2) (2026-12-14)

### :repeat: Continuous Integrations

* run the task-sandbox jobs on the userns runner pool ([594f43f](https://git.ole-hartwig.eu/pinup/pinup/commit/594f43f1197002b3564c1c88802fcc6445a9e3bf))
* **deps:** update registry.ole-hartwig.eu/devops/images/pinup:0 docker digest to 081fac4 ([d48f80a](https://git.ole-hartwig.eu/pinup/pinup/commit/d48f80ae139710b53578005c92d56852c3afc004))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.5 docker digest to f4668ca ([90268b5](https://git.ole-hartwig.eu/pinup/pinup/commit/90268b52b5ca933f24823066d297dd6d150a6050))
* **deps:** update registry.ole-hartwig.eu/devops/images/pinup:0 docker digest to 6d78dce ([95e14c7](https://git.ole-hartwig.eu/pinup/pinup/commit/95e14c7b2626f731c9ee5fe6168e6d048ab06a3d))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.5 docker digest to 80f23b6 ([1f80f29](https://git.ole-hartwig.eu/pinup/pinup/commit/1f80f29fa1e002dd5eefc033cfcf20bfd176142b))

### :repeat: Chores

* **deps:** update dependency registry.ole-hartwig.eu/devops/images/franken-php/ci to v3.4.77-8.5 ([3cb1014](https://git.ole-hartwig.eu/pinup/pinup/commit/3cb101432b6271a08fb8571bcfc62cd7d0d4e349))

## [0.74.1](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.74.0...v0.74.1) (2026-12-11)

### :bug: Fixes

* **deps:** update module go.etcd.io/bbolt to v1.5.1 ([578ee62](https://git.ole-hartwig.eu/pinup/pinup/commit/578ee62e55f34814cc7f023bc87a257bceafe645))

### :repeat: Continuous Integrations

* **deps:** update registry.ole-hartwig.eu/devops/images/pinup:0 docker digest to 5211317 ([8700c14](https://git.ole-hartwig.eu/pinup/pinup/commit/8700c1485c0d68580e4c7259dc70fc272cbc06d7))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.5 docker digest to d2f9719 ([f586d3f](https://git.ole-hartwig.eu/pinup/pinup/commit/f586d3f25bff38851b3c424581114f203cc7916e))

## [0.74.0](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.73.0...v0.74.0) (2026-12-10)

### :sparkles: Features

* **security:** read a Helm chart vendor's GitHub repository advisories ([3db831e](https://git.ole-hartwig.eu/pinup/pinup/commit/3db831e4369f1bf9e3732c571eb6d4dae6eb5b5a))

### :repeat: Continuous Integrations

* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.5 docker digest to b96457b ([2c4f135](https://git.ole-hartwig.eu/pinup/pinup/commit/2c4f135897d48befbdbc362d8c0214970c733644))

## [0.73.0](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.72.5...v0.73.0) (2026-12-10)

### :sparkles: Features

* **security:** vulnerabilityAlerts.automergeMajor lets a major security fix automerge ([37cf0ef](https://git.ole-hartwig.eu/pinup/pinup/commit/37cf0efab814b53607951daf282006e7463a393d))

### :bug: Fixes

* **release:** sign-artifact@4, the major that can sign with P-384 ([8b2dc97](https://git.ole-hartwig.eu/pinup/pinup/commit/8b2dc97b616823e881bcd538082487befc412882))
* **release:** cosign.pub is the P-384 signing key ([9bbea62](https://git.ole-hartwig.eu/pinup/pinup/commit/9bbea6257938dd91c2bb8c0aaacf47a530d6c1de))
* **deps:** update dependency registry.ole-hartwig.eu/devops/images/golang to v1.27.5 ([b6a762f](https://git.ole-hartwig.eu/pinup/pinup/commit/b6a762fc3a7cdffbd7df6d8f8bd221eabb378c58))

### :repeat: Continuous Integrations

* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.5 docker digest to 12c1f64 ([c913e0f](https://git.ole-hartwig.eu/pinup/pinup/commit/c913e0fdcf3188a9622f6e059b071f64f450c566))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.5 docker digest to 871a40f ([5b57f35](https://git.ole-hartwig.eu/pinup/pinup/commit/5b57f353341560225678f52c28099e58a6d3c010))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.5 docker digest to 5fc6a39 ([32f905d](https://git.ole-hartwig.eu/pinup/pinup/commit/32f905deafb933dbaeb368f34a66adf47f1171c9))
* **deps:** update registry.ole-hartwig.eu/devops/images/pinup:0 docker digest to b96ca44 ([f2527c0](https://git.ole-hartwig.eu/pinup/pinup/commit/f2527c0d5b2e07faa55664d816cc6b319417aff1))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to fd32afe ([0ba269f](https://git.ole-hartwig.eu/pinup/pinup/commit/0ba269fabd095d8e4c288b4afc7b2b5d4adc5976))

## [0.72.5](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.72.3...v0.72.5) (2026-12-05)

### :bug: Fixes

* **dockerds:** verify withdrawn-list signatures with the curve's digest and accept a next key ([96e58ed](https://git.ole-hartwig.eu/pinup/pinup/commit/96e58ed68adec095162b33afa838acd4764af38a))

### :repeat: Continuous Integrations

* **deps:** update registry.ole-hartwig.eu/devops/images/pinup:0 docker digest to 2b71347 ([2add4a8](https://git.ole-hartwig.eu/pinup/pinup/commit/2add4a80d2542bb703e7a2fcc8d99c94a743d960))
* **deps:** update registry.ole-hartwig.eu/devops/images/pinup:0 docker digest to 073bc18 ([e623eef](https://git.ole-hartwig.eu/pinup/pinup/commit/e623eef5944a71b47c6a51c8aacdcba8332955e1))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to 7106d22 ([f2e12d9](https://git.ole-hartwig.eu/pinup/pinup/commit/f2e12d99fb0a00167b20b9c67a5e0b4890637b45))
* **deps:** update registry.ole-hartwig.eu/devops/images/pinup:0 docker digest to d94165e ([50225b0](https://git.ole-hartwig.eu/pinup/pinup/commit/50225b096ce9afd404b8b40b31dec7611dea7ca4))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to bcc2667 ([908dae4](https://git.ole-hartwig.eu/pinup/pinup/commit/908dae4326265897dac3ba40ab235daa23f7067b))

## [0.72.4](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.72.3...v0.72.4) (2026-12-04)

### :bug: Fixes

* **dockerds:** verify withdrawn-list signatures with the curve's digest and accept a next key ([96e58ed](https://git.ole-hartwig.eu/pinup/pinup/commit/96e58ed68adec095162b33afa838acd4764af38a))

### :repeat: Continuous Integrations

* **deps:** update registry.ole-hartwig.eu/devops/images/pinup:0 docker digest to 073bc18 ([e623eef](https://git.ole-hartwig.eu/pinup/pinup/commit/e623eef5944a71b47c6a51c8aacdcba8332955e1))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to 7106d22 ([f2e12d9](https://git.ole-hartwig.eu/pinup/pinup/commit/f2e12d99fb0a00167b20b9c67a5e0b4890637b45))
* **deps:** update registry.ole-hartwig.eu/devops/images/pinup:0 docker digest to d94165e ([50225b0](https://git.ole-hartwig.eu/pinup/pinup/commit/50225b096ce9afd404b8b40b31dec7611dea7ca4))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to bcc2667 ([908dae4](https://git.ole-hartwig.eu/pinup/pinup/commit/908dae4326265897dac3ba40ab235daa23f7067b))

## [0.72.3](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.72.1...v0.72.3) (2026-12-02)

### :bug: Fixes

* **ci:** rewrite customer names in commit messages for the mirror ([846410b](https://git.ole-hartwig.eu/pinup/pinup/commit/846410b379a8ac85bcec9fa8b420ee5398999afa))
* **run:** look up widened group members past the cache ([ddebf1f](https://git.ole-hartwig.eu/pinup/pinup/commit/ddebf1f33c4fba30b25fc56f937442f3b45cf142))

### :repeat: Continuous Integrations

* **deps:** update registry.ole-hartwig.eu/devops/images/pinup:0 docker digest to 38d9cc6 ([922464d](https://git.ole-hartwig.eu/pinup/pinup/commit/922464d2dc5eb9e3273eb06d6dfec26d5d478875))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to b619a9c ([0edba85](https://git.ole-hartwig.eu/pinup/pinup/commit/0edba853589d60c7fbde2579d3d06980fb79eb53))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to f90e76b ([11fe344](https://git.ole-hartwig.eu/pinup/pinup/commit/11fe344b6d5d282aa9ac2fa0fbb935e8ccf8243f))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to 2e2604a ([dbf29ca](https://git.ole-hartwig.eu/pinup/pinup/commit/dbf29ca2c0c56231b30e9e5d7273791aec83c9d7))
* **deps:** update registry.ole-hartwig.eu/devops/images/pinup:0 docker digest to 9dbf474 ([a7c2145](https://git.ole-hartwig.eu/pinup/pinup/commit/a7c2145ed395f0fb9e34dfc5ef77f164802d235e))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to 4e1ccbd ([7d3b58d](https://git.ole-hartwig.eu/pinup/pinup/commit/7d3b58d43817564a4501035e67dcf072327699e1))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to 2541a53 ([98a4aa2](https://git.ole-hartwig.eu/pinup/pinup/commit/98a4aa2920189ffb17014344ddac4c4cd363c1ca))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to 642f6ec ([bcba3b7](https://git.ole-hartwig.eu/pinup/pinup/commit/bcba3b7b48d7878298acf34852d480891e15b399))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to 151168c ([84c175e](https://git.ole-hartwig.eu/pinup/pinup/commit/84c175e46b81cc1c9c2af13c6e3bfd3d1489573d))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to 53ef52b ([a6c0815](https://git.ole-hartwig.eu/pinup/pinup/commit/a6c0815cdcb2458d7e05a3b9999361aaa55b0198))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to 9cb1a53 ([8179349](https://git.ole-hartwig.eu/pinup/pinup/commit/817934986b1a37402e2ff18365f09fb6001a8428))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to e415330 ([8e051d0](https://git.ole-hartwig.eu/pinup/pinup/commit/8e051d08d7504db58750b8ad3e54d4c40969c1fc))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to 7f352d6 ([2780e73](https://git.ole-hartwig.eu/pinup/pinup/commit/2780e738a7cb4199f98246c0f92076c55382faf1))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to bed2cae ([7518fdc](https://git.ole-hartwig.eu/pinup/pinup/commit/7518fdc1c2853e6b36bd4a994d2b4ecb078b204e))
* **deps:** update registry.ole-hartwig.eu/devops/images/pinup:0 docker digest to 75fa657 ([68f5719](https://git.ole-hartwig.eu/pinup/pinup/commit/68f5719dd68b977bf6c34ecfffc9c9a32b13afc1))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to d366290 ([e7da6b0](https://git.ole-hartwig.eu/pinup/pinup/commit/e7da6b022fedb4fbebec188b7c8360cc532eab19))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to 806e15a ([c034272](https://git.ole-hartwig.eu/pinup/pinup/commit/c03427214956457009ff8bbfd41076c9f1c87e11))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to f0779f8 ([1f78a7f](https://git.ole-hartwig.eu/pinup/pinup/commit/1f78a7f45050a51b7c75df985845527544ed2aed))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to 496df79 ([65aaf2b](https://git.ole-hartwig.eu/pinup/pinup/commit/65aaf2b6ee00e37b3ba9ba83ea25bb28e54cd57d))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to 87bb581 ([b1f2102](https://git.ole-hartwig.eu/pinup/pinup/commit/b1f21028464f01fe680f3bd73a660081f6d57e31))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to a9e633c ([b4f19de](https://git.ole-hartwig.eu/pinup/pinup/commit/b4f19deabd9fd91b9fb7ae6ea3bdd6fd14b98230))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to b0b7e35 ([f45b2d0](https://git.ole-hartwig.eu/pinup/pinup/commit/f45b2d03f54427e0db602e2700d1443c37929d41))
* **deps:** update registry.ole-hartwig.eu/devops/images/pinup:0 docker digest to 732f3f8 ([7013d24](https://git.ole-hartwig.eu/pinup/pinup/commit/7013d24c980008a037ee830f0c1033b89950670b))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to cd3d8d0 ([5c670ca](https://git.ole-hartwig.eu/pinup/pinup/commit/5c670cad29141365a15cfcc6824fc6db6d485d99))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to 54e3497 ([3724867](https://git.ole-hartwig.eu/pinup/pinup/commit/37248674d3d7d5c06a5de4926b3004575f329cf5))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to b88ea3a ([60220ae](https://git.ole-hartwig.eu/pinup/pinup/commit/60220ae3aeb62f6f8e08fa2be45514ebeb0b43c5))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to bf37043 ([1cd6559](https://git.ole-hartwig.eu/pinup/pinup/commit/1cd6559537f92bd4522a22a3797b349b229b7e44))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to eab1359 ([459ce82](https://git.ole-hartwig.eu/pinup/pinup/commit/459ce8253fe89b719e4cc91e8c113dd27fc788f3))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to 62b759b ([e8ff354](https://git.ole-hartwig.eu/pinup/pinup/commit/e8ff354bd1161b13c0765a1bc8c08c31e4ff62a3))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to f3b71f4 ([2f89f3c](https://git.ole-hartwig.eu/pinup/pinup/commit/2f89f3c0501f402a4844c9c49a0987833c06b752))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to aeeaee7 ([9666038](https://git.ole-hartwig.eu/pinup/pinup/commit/96660381117c7b413fd9723313ba1944331a88ef))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to 55d2e25 ([71dbd82](https://git.ole-hartwig.eu/pinup/pinup/commit/71dbd8272e7593aad59f0d0f8081779299a492dc))
* **deps:** update registry.ole-hartwig.eu/devops/images/pinup:0 docker digest to 64015e4 ([c31bc73](https://git.ole-hartwig.eu/pinup/pinup/commit/c31bc7399daeafb61a2940b7577d04714042bf3e))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to b0c11dc ([30c34c0](https://git.ole-hartwig.eu/pinup/pinup/commit/30c34c045833c9c0cffcc7a27b6c3bf858f76e94))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to 52cf8ae ([d323188](https://git.ole-hartwig.eu/pinup/pinup/commit/d32318844e22342301931cc091510b4b508d55cf))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to b190824 ([eb05703](https://git.ole-hartwig.eu/pinup/pinup/commit/eb057038fa8edaa2ffd3ab5d8e10ecb1ede12b43))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to bc74f88 ([9fc3e98](https://git.ole-hartwig.eu/pinup/pinup/commit/9fc3e98ff86f98fc1cb6ed449c0e871aabcc317a))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to 7235466 ([e4cbb18](https://git.ole-hartwig.eu/pinup/pinup/commit/e4cbb183ad29814361fac33ef77d49bb6e201790))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to a706398 ([f96159b](https://git.ole-hartwig.eu/pinup/pinup/commit/f96159b140558d31ed212e46799d109a3da69ab1))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to eec2df6 ([00e5b8f](https://git.ole-hartwig.eu/pinup/pinup/commit/00e5b8f6a067146f71a24113ccb7e533a5f3661d))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to f08a22a ([78e34ed](https://git.ole-hartwig.eu/pinup/pinup/commit/78e34ed47c86edd8ed5d552acb3ff3ca3a0dd8bf))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to da705f9 ([19137ea](https://git.ole-hartwig.eu/pinup/pinup/commit/19137ea9b4fef8baef07fd71e9f0775d1f09a43c))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to b374f6f ([350a683](https://git.ole-hartwig.eu/pinup/pinup/commit/350a6839107e59b730046f86cc2e5273c13c85f7))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to 1c67f6b ([b1f4184](https://git.ole-hartwig.eu/pinup/pinup/commit/b1f4184235fef1fd872de4abf77e8864c0fc3ee3))
* **deps:** update registry.ole-hartwig.eu/devops/images/pinup:0 docker digest to a35fc32 ([2b189cc](https://git.ole-hartwig.eu/pinup/pinup/commit/2b189cc7f8ede2091a1086748090e3542797fd2e))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to 7d1f85a ([993262b](https://git.ole-hartwig.eu/pinup/pinup/commit/993262b9eae481f553ae7163d297228229d3dcb0))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to 0750f49 ([8340968](https://git.ole-hartwig.eu/pinup/pinup/commit/8340968fce7436a3a76d2688f790025204893deb))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to 552c9a2 ([bfd98fa](https://git.ole-hartwig.eu/pinup/pinup/commit/bfd98faa985b2320364b8b44fb0bb1ef6f417d5f))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to 379b88f ([37e5109](https://git.ole-hartwig.eu/pinup/pinup/commit/37e5109f3a5d2a174ae7bfe0d5189aa9c12a3258))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to 8c69c1d ([da1cfbd](https://git.ole-hartwig.eu/pinup/pinup/commit/da1cfbda06475a1aea7cd6c38481a90576080079))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to d4b7c36 ([e810db1](https://git.ole-hartwig.eu/pinup/pinup/commit/e810db1e67ab607cef7696ced5b322e9f9ad760e))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to a44c045 ([a5b9219](https://git.ole-hartwig.eu/pinup/pinup/commit/a5b92198258769e6a5ef12016434da172e0f3baa))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to c3c1330 ([32b6e3e](https://git.ole-hartwig.eu/pinup/pinup/commit/32b6e3e52f1e32dd82dbaac77c67838bbd4a1d11))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to 996a938 ([dd50123](https://git.ole-hartwig.eu/pinup/pinup/commit/dd50123d9750514b18e1c669f70586922ccd0253))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to 47168e5 ([174007e](https://git.ole-hartwig.eu/pinup/pinup/commit/174007e54317f6ac140662d55721617e4cc39895))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to 3d5f09b ([80b0d14](https://git.ole-hartwig.eu/pinup/pinup/commit/80b0d14269c2579b129381752fd42f69aa5e5cb2))
* **deps:** update registry.ole-hartwig.eu/devops/images/pinup:0 docker digest to 0a2a46b ([b59cdd4](https://git.ole-hartwig.eu/pinup/pinup/commit/b59cdd411a5350b8f72e9cdb0af140e7ae1c6965))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to 0e8afd7 ([bf05cf3](https://git.ole-hartwig.eu/pinup/pinup/commit/bf05cf3e2a867e44ac3ac17a8ee53b107139304e))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to c5f4ef8 ([c5eb5b2](https://git.ole-hartwig.eu/pinup/pinup/commit/c5eb5b27e21636d8452fbb98e76b958dcf76f502))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to 1b517e9 ([3b0f6d9](https://git.ole-hartwig.eu/pinup/pinup/commit/3b0f6d90fd9fee2594927be7ae6d83eba962f3d6))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to d7aefb4 ([e0ee232](https://git.ole-hartwig.eu/pinup/pinup/commit/e0ee2328365d180d4d6db89f1b610acb67565454))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to f437b09 ([dd2f86f](https://git.ole-hartwig.eu/pinup/pinup/commit/dd2f86f1e681a8533b2eda253dd8d43e6fd301ce))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to bc7769e ([da18a1f](https://git.ole-hartwig.eu/pinup/pinup/commit/da18a1f4a7a7fcd52e861a2dc1440bac88bde4d3))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to d4187e9 ([edc7d57](https://git.ole-hartwig.eu/pinup/pinup/commit/edc7d57c94b43a814d598fc1febadd828000a31f))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to cf0f73b ([936528a](https://git.ole-hartwig.eu/pinup/pinup/commit/936528a7579e22185d30add85981cd2f18abcc97))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to ecb26a5 ([d7c3f04](https://git.ole-hartwig.eu/pinup/pinup/commit/d7c3f04a63e487823b06ef30f4056e3ee2ef00ae))
* **deps:** update registry.ole-hartwig.eu/devops/images/pinup:0 docker digest to 3c3deda ([d5e1ffd](https://git.ole-hartwig.eu/pinup/pinup/commit/d5e1ffd24c58296985e5917e175c742cd8f41cbf))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to 94c9dd5 ([a440539](https://git.ole-hartwig.eu/pinup/pinup/commit/a440539e4b24947bbcfec11f410a638dc00add30))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to 042a2fc ([f217d10](https://git.ole-hartwig.eu/pinup/pinup/commit/f217d1098c31c20d3e095e3bb9b5bdaac2643ba3))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to ad500eb ([d28c8a3](https://git.ole-hartwig.eu/pinup/pinup/commit/d28c8a3919b4b38775f39c00ab8e70e4ce84c5a2))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to d848e46 ([7186595](https://git.ole-hartwig.eu/pinup/pinup/commit/7186595e57db24e4c6d3fbdfa86ea322b8759550))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to e466a2f ([2dcbcbc](https://git.ole-hartwig.eu/pinup/pinup/commit/2dcbcbc022f0f3587b6052036167c91100222601))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to 977b26e ([a751525](https://git.ole-hartwig.eu/pinup/pinup/commit/a751525666a00d836d92da136a65628cd3149c6f))
* **deps:** update registry.ole-hartwig.eu/devops/images/pinup:0 docker digest to 1275a4d ([11bddfa](https://git.ole-hartwig.eu/pinup/pinup/commit/11bddfad9a4976afab139d48ebb56a33349e0203))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to 8b4b8a5 ([18e4a8e](https://git.ole-hartwig.eu/pinup/pinup/commit/18e4a8ec362cd95970a53f7b55aead1af60d3dae))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to 4fb5fc3 ([e3c64d6](https://git.ole-hartwig.eu/pinup/pinup/commit/e3c64d632a9176bf9d7c77aaa796f4b82e220ac7))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to c117a02 ([ae154d0](https://git.ole-hartwig.eu/pinup/pinup/commit/ae154d028b9b183741a83cb11c7daa6d1ff282d0))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to 23dc882 ([adf101b](https://git.ole-hartwig.eu/pinup/pinup/commit/adf101b36a41ff3705ac7d28521d96f5b528043e))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to f065666 ([d90df76](https://git.ole-hartwig.eu/pinup/pinup/commit/d90df76e51be7b481cb0bf68102a4e02a8bc8daf))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to ae04a57 ([6341270](https://git.ole-hartwig.eu/pinup/pinup/commit/634127055833064162637e05d3fdffe14e4a736d))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to 4068392 ([43ea669](https://git.ole-hartwig.eu/pinup/pinup/commit/43ea669803292fbfafa7f364c53920a6ca5707ff))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to f869ebd ([5378776](https://git.ole-hartwig.eu/pinup/pinup/commit/5378776434cc4a5a79707a9eda21aa75ab0fe548))
* **deps:** update registry.ole-hartwig.eu/devops/images/pinup:0 docker digest to 633b917 ([eb73705](https://git.ole-hartwig.eu/pinup/pinup/commit/eb737057c163ad0e96fd66df190e47e186300541))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to db61652 ([a4532ad](https://git.ole-hartwig.eu/pinup/pinup/commit/a4532ad359cf0c40a486f7d6ae62b5c309aff8f1))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to bd97b45 ([1ac6129](https://git.ole-hartwig.eu/pinup/pinup/commit/1ac612937ac350f3579fcd3c07936dab0b902156))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to 4a44add ([aa3c2ba](https://git.ole-hartwig.eu/pinup/pinup/commit/aa3c2ba039fc1bd452f464eb3fc79b879e4cdc09))

## [0.72.2](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.72.1...v0.72.2) (2026-12-02)

### :bug: Fixes

* **run:** look up widened group members past the cache ([ddebf1f](https://git.ole-hartwig.eu/pinup/pinup/commit/ddebf1f33c4fba30b25fc56f937442f3b45cf142))

### :repeat: Continuous Integrations

* **deps:** update registry.ole-hartwig.eu/devops/images/pinup:0 docker digest to 38d9cc6 ([922464d](https://git.ole-hartwig.eu/pinup/pinup/commit/922464d2dc5eb9e3273eb06d6dfec26d5d478875))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to b619a9c ([0edba85](https://git.ole-hartwig.eu/pinup/pinup/commit/0edba853589d60c7fbde2579d3d06980fb79eb53))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to f90e76b ([11fe344](https://git.ole-hartwig.eu/pinup/pinup/commit/11fe344b6d5d282aa9ac2fa0fbb935e8ccf8243f))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to 2e2604a ([dbf29ca](https://git.ole-hartwig.eu/pinup/pinup/commit/dbf29ca2c0c56231b30e9e5d7273791aec83c9d7))
* **deps:** update registry.ole-hartwig.eu/devops/images/pinup:0 docker digest to 9dbf474 ([a7c2145](https://git.ole-hartwig.eu/pinup/pinup/commit/a7c2145ed395f0fb9e34dfc5ef77f164802d235e))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to 4e1ccbd ([7d3b58d](https://git.ole-hartwig.eu/pinup/pinup/commit/7d3b58d43817564a4501035e67dcf072327699e1))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to 2541a53 ([98a4aa2](https://git.ole-hartwig.eu/pinup/pinup/commit/98a4aa2920189ffb17014344ddac4c4cd363c1ca))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to 642f6ec ([bcba3b7](https://git.ole-hartwig.eu/pinup/pinup/commit/bcba3b7b48d7878298acf34852d480891e15b399))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to 151168c ([84c175e](https://git.ole-hartwig.eu/pinup/pinup/commit/84c175e46b81cc1c9c2af13c6e3bfd3d1489573d))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to 53ef52b ([a6c0815](https://git.ole-hartwig.eu/pinup/pinup/commit/a6c0815cdcb2458d7e05a3b9999361aaa55b0198))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to 9cb1a53 ([8179349](https://git.ole-hartwig.eu/pinup/pinup/commit/817934986b1a37402e2ff18365f09fb6001a8428))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to e415330 ([8e051d0](https://git.ole-hartwig.eu/pinup/pinup/commit/8e051d08d7504db58750b8ad3e54d4c40969c1fc))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to 7f352d6 ([2780e73](https://git.ole-hartwig.eu/pinup/pinup/commit/2780e738a7cb4199f98246c0f92076c55382faf1))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to bed2cae ([7518fdc](https://git.ole-hartwig.eu/pinup/pinup/commit/7518fdc1c2853e6b36bd4a994d2b4ecb078b204e))
* **deps:** update registry.ole-hartwig.eu/devops/images/pinup:0 docker digest to 75fa657 ([68f5719](https://git.ole-hartwig.eu/pinup/pinup/commit/68f5719dd68b977bf6c34ecfffc9c9a32b13afc1))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to d366290 ([e7da6b0](https://git.ole-hartwig.eu/pinup/pinup/commit/e7da6b022fedb4fbebec188b7c8360cc532eab19))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to 806e15a ([c034272](https://git.ole-hartwig.eu/pinup/pinup/commit/c03427214956457009ff8bbfd41076c9f1c87e11))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to f0779f8 ([1f78a7f](https://git.ole-hartwig.eu/pinup/pinup/commit/1f78a7f45050a51b7c75df985845527544ed2aed))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to 496df79 ([65aaf2b](https://git.ole-hartwig.eu/pinup/pinup/commit/65aaf2b6ee00e37b3ba9ba83ea25bb28e54cd57d))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to 87bb581 ([b1f2102](https://git.ole-hartwig.eu/pinup/pinup/commit/b1f21028464f01fe680f3bd73a660081f6d57e31))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to a9e633c ([b4f19de](https://git.ole-hartwig.eu/pinup/pinup/commit/b4f19deabd9fd91b9fb7ae6ea3bdd6fd14b98230))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to b0b7e35 ([f45b2d0](https://git.ole-hartwig.eu/pinup/pinup/commit/f45b2d03f54427e0db602e2700d1443c37929d41))
* **deps:** update registry.ole-hartwig.eu/devops/images/pinup:0 docker digest to 732f3f8 ([7013d24](https://git.ole-hartwig.eu/pinup/pinup/commit/7013d24c980008a037ee830f0c1033b89950670b))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to cd3d8d0 ([5c670ca](https://git.ole-hartwig.eu/pinup/pinup/commit/5c670cad29141365a15cfcc6824fc6db6d485d99))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to 54e3497 ([3724867](https://git.ole-hartwig.eu/pinup/pinup/commit/37248674d3d7d5c06a5de4926b3004575f329cf5))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to b88ea3a ([60220ae](https://git.ole-hartwig.eu/pinup/pinup/commit/60220ae3aeb62f6f8e08fa2be45514ebeb0b43c5))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to bf37043 ([1cd6559](https://git.ole-hartwig.eu/pinup/pinup/commit/1cd6559537f92bd4522a22a3797b349b229b7e44))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to eab1359 ([459ce82](https://git.ole-hartwig.eu/pinup/pinup/commit/459ce8253fe89b719e4cc91e8c113dd27fc788f3))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to 62b759b ([e8ff354](https://git.ole-hartwig.eu/pinup/pinup/commit/e8ff354bd1161b13c0765a1bc8c08c31e4ff62a3))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to f3b71f4 ([2f89f3c](https://git.ole-hartwig.eu/pinup/pinup/commit/2f89f3c0501f402a4844c9c49a0987833c06b752))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to aeeaee7 ([9666038](https://git.ole-hartwig.eu/pinup/pinup/commit/96660381117c7b413fd9723313ba1944331a88ef))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to 55d2e25 ([71dbd82](https://git.ole-hartwig.eu/pinup/pinup/commit/71dbd8272e7593aad59f0d0f8081779299a492dc))
* **deps:** update registry.ole-hartwig.eu/devops/images/pinup:0 docker digest to 64015e4 ([c31bc73](https://git.ole-hartwig.eu/pinup/pinup/commit/c31bc7399daeafb61a2940b7577d04714042bf3e))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to b0c11dc ([30c34c0](https://git.ole-hartwig.eu/pinup/pinup/commit/30c34c045833c9c0cffcc7a27b6c3bf858f76e94))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to 52cf8ae ([d323188](https://git.ole-hartwig.eu/pinup/pinup/commit/d32318844e22342301931cc091510b4b508d55cf))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to b190824 ([eb05703](https://git.ole-hartwig.eu/pinup/pinup/commit/eb057038fa8edaa2ffd3ab5d8e10ecb1ede12b43))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to bc74f88 ([9fc3e98](https://git.ole-hartwig.eu/pinup/pinup/commit/9fc3e98ff86f98fc1cb6ed449c0e871aabcc317a))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to 7235466 ([e4cbb18](https://git.ole-hartwig.eu/pinup/pinup/commit/e4cbb183ad29814361fac33ef77d49bb6e201790))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to a706398 ([f96159b](https://git.ole-hartwig.eu/pinup/pinup/commit/f96159b140558d31ed212e46799d109a3da69ab1))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to eec2df6 ([00e5b8f](https://git.ole-hartwig.eu/pinup/pinup/commit/00e5b8f6a067146f71a24113ccb7e533a5f3661d))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to f08a22a ([78e34ed](https://git.ole-hartwig.eu/pinup/pinup/commit/78e34ed47c86edd8ed5d552acb3ff3ca3a0dd8bf))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to da705f9 ([19137ea](https://git.ole-hartwig.eu/pinup/pinup/commit/19137ea9b4fef8baef07fd71e9f0775d1f09a43c))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to b374f6f ([350a683](https://git.ole-hartwig.eu/pinup/pinup/commit/350a6839107e59b730046f86cc2e5273c13c85f7))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to 1c67f6b ([b1f4184](https://git.ole-hartwig.eu/pinup/pinup/commit/b1f4184235fef1fd872de4abf77e8864c0fc3ee3))
* **deps:** update registry.ole-hartwig.eu/devops/images/pinup:0 docker digest to a35fc32 ([2b189cc](https://git.ole-hartwig.eu/pinup/pinup/commit/2b189cc7f8ede2091a1086748090e3542797fd2e))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to 7d1f85a ([993262b](https://git.ole-hartwig.eu/pinup/pinup/commit/993262b9eae481f553ae7163d297228229d3dcb0))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to 0750f49 ([8340968](https://git.ole-hartwig.eu/pinup/pinup/commit/8340968fce7436a3a76d2688f790025204893deb))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to 552c9a2 ([bfd98fa](https://git.ole-hartwig.eu/pinup/pinup/commit/bfd98faa985b2320364b8b44fb0bb1ef6f417d5f))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to 379b88f ([37e5109](https://git.ole-hartwig.eu/pinup/pinup/commit/37e5109f3a5d2a174ae7bfe0d5189aa9c12a3258))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to 8c69c1d ([da1cfbd](https://git.ole-hartwig.eu/pinup/pinup/commit/da1cfbda06475a1aea7cd6c38481a90576080079))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to d4b7c36 ([e810db1](https://git.ole-hartwig.eu/pinup/pinup/commit/e810db1e67ab607cef7696ced5b322e9f9ad760e))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to a44c045 ([a5b9219](https://git.ole-hartwig.eu/pinup/pinup/commit/a5b92198258769e6a5ef12016434da172e0f3baa))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to c3c1330 ([32b6e3e](https://git.ole-hartwig.eu/pinup/pinup/commit/32b6e3e52f1e32dd82dbaac77c67838bbd4a1d11))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to 996a938 ([dd50123](https://git.ole-hartwig.eu/pinup/pinup/commit/dd50123d9750514b18e1c669f70586922ccd0253))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to 47168e5 ([174007e](https://git.ole-hartwig.eu/pinup/pinup/commit/174007e54317f6ac140662d55721617e4cc39895))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to 3d5f09b ([80b0d14](https://git.ole-hartwig.eu/pinup/pinup/commit/80b0d14269c2579b129381752fd42f69aa5e5cb2))
* **deps:** update registry.ole-hartwig.eu/devops/images/pinup:0 docker digest to 0a2a46b ([b59cdd4](https://git.ole-hartwig.eu/pinup/pinup/commit/b59cdd411a5350b8f72e9cdb0af140e7ae1c6965))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to 0e8afd7 ([bf05cf3](https://git.ole-hartwig.eu/pinup/pinup/commit/bf05cf3e2a867e44ac3ac17a8ee53b107139304e))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to c5f4ef8 ([c5eb5b2](https://git.ole-hartwig.eu/pinup/pinup/commit/c5eb5b27e21636d8452fbb98e76b958dcf76f502))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to 1b517e9 ([3b0f6d9](https://git.ole-hartwig.eu/pinup/pinup/commit/3b0f6d90fd9fee2594927be7ae6d83eba962f3d6))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to d7aefb4 ([e0ee232](https://git.ole-hartwig.eu/pinup/pinup/commit/e0ee2328365d180d4d6db89f1b610acb67565454))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to f437b09 ([dd2f86f](https://git.ole-hartwig.eu/pinup/pinup/commit/dd2f86f1e681a8533b2eda253dd8d43e6fd301ce))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to bc7769e ([da18a1f](https://git.ole-hartwig.eu/pinup/pinup/commit/da18a1f4a7a7fcd52e861a2dc1440bac88bde4d3))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to d4187e9 ([edc7d57](https://git.ole-hartwig.eu/pinup/pinup/commit/edc7d57c94b43a814d598fc1febadd828000a31f))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to cf0f73b ([936528a](https://git.ole-hartwig.eu/pinup/pinup/commit/936528a7579e22185d30add85981cd2f18abcc97))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to ecb26a5 ([d7c3f04](https://git.ole-hartwig.eu/pinup/pinup/commit/d7c3f04a63e487823b06ef30f4056e3ee2ef00ae))
* **deps:** update registry.ole-hartwig.eu/devops/images/pinup:0 docker digest to 3c3deda ([d5e1ffd](https://git.ole-hartwig.eu/pinup/pinup/commit/d5e1ffd24c58296985e5917e175c742cd8f41cbf))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to 94c9dd5 ([a440539](https://git.ole-hartwig.eu/pinup/pinup/commit/a440539e4b24947bbcfec11f410a638dc00add30))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to 042a2fc ([f217d10](https://git.ole-hartwig.eu/pinup/pinup/commit/f217d1098c31c20d3e095e3bb9b5bdaac2643ba3))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to ad500eb ([d28c8a3](https://git.ole-hartwig.eu/pinup/pinup/commit/d28c8a3919b4b38775f39c00ab8e70e4ce84c5a2))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to d848e46 ([7186595](https://git.ole-hartwig.eu/pinup/pinup/commit/7186595e57db24e4c6d3fbdfa86ea322b8759550))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to e466a2f ([2dcbcbc](https://git.ole-hartwig.eu/pinup/pinup/commit/2dcbcbc022f0f3587b6052036167c91100222601))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to 977b26e ([a751525](https://git.ole-hartwig.eu/pinup/pinup/commit/a751525666a00d836d92da136a65628cd3149c6f))
* **deps:** update registry.ole-hartwig.eu/devops/images/pinup:0 docker digest to 1275a4d ([11bddfa](https://git.ole-hartwig.eu/pinup/pinup/commit/11bddfad9a4976afab139d48ebb56a33349e0203))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to 8b4b8a5 ([18e4a8e](https://git.ole-hartwig.eu/pinup/pinup/commit/18e4a8ec362cd95970a53f7b55aead1af60d3dae))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to 4fb5fc3 ([e3c64d6](https://git.ole-hartwig.eu/pinup/pinup/commit/e3c64d632a9176bf9d7c77aaa796f4b82e220ac7))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to c117a02 ([ae154d0](https://git.ole-hartwig.eu/pinup/pinup/commit/ae154d028b9b183741a83cb11c7daa6d1ff282d0))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to 23dc882 ([adf101b](https://git.ole-hartwig.eu/pinup/pinup/commit/adf101b36a41ff3705ac7d28521d96f5b528043e))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to f065666 ([d90df76](https://git.ole-hartwig.eu/pinup/pinup/commit/d90df76e51be7b481cb0bf68102a4e02a8bc8daf))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to ae04a57 ([6341270](https://git.ole-hartwig.eu/pinup/pinup/commit/634127055833064162637e05d3fdffe14e4a736d))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to 4068392 ([43ea669](https://git.ole-hartwig.eu/pinup/pinup/commit/43ea669803292fbfafa7f364c53920a6ca5707ff))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to f869ebd ([5378776](https://git.ole-hartwig.eu/pinup/pinup/commit/5378776434cc4a5a79707a9eda21aa75ab0fe548))
* **deps:** update registry.ole-hartwig.eu/devops/images/pinup:0 docker digest to 633b917 ([eb73705](https://git.ole-hartwig.eu/pinup/pinup/commit/eb737057c163ad0e96fd66df190e47e186300541))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to db61652 ([a4532ad](https://git.ole-hartwig.eu/pinup/pinup/commit/a4532ad359cf0c40a486f7d6ae62b5c309aff8f1))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to bd97b45 ([1ac6129](https://git.ole-hartwig.eu/pinup/pinup/commit/1ac612937ac350f3579fcd3c07936dab0b902156))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to 4a44add ([aa3c2ba](https://git.ole-hartwig.eu/pinup/pinup/commit/aa3c2ba039fc1bd452f464eb3fc79b879e4cdc09))

## [0.72.1](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.72.0...v0.72.1) (2026-11-22)

### :repeat: Continuous Integrations

* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to 1e52c90 ([083c289](https://git.ole-hartwig.eu/pinup/pinup/commit/083c2891d40caac14ae8fb266e0f704aa01c397e))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to 52d9457 ([47cc967](https://git.ole-hartwig.eu/pinup/pinup/commit/47cc967c179a7f86c9b7b3f7c9b26537babcd224))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to 6acd821 ([6af01c2](https://git.ole-hartwig.eu/pinup/pinup/commit/6af01c25c99f8e64c8878408b49aa538eddacb03))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to e830bb1 ([78c141f](https://git.ole-hartwig.eu/pinup/pinup/commit/78c141f7234b5b4b21ac0ea7bfafca460fbfad86))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to 04aafc5 ([a87fbbc](https://git.ole-hartwig.eu/pinup/pinup/commit/a87fbbc200bdb190adfb0adc3a6b70a65423dc40))
* **deps:** update registry.ole-hartwig.eu/devops/images/pinup:0 docker digest to b980b13 ([197c667](https://git.ole-hartwig.eu/pinup/pinup/commit/197c667d761925c24a6edcc186a459807368c9ca))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to f67220c ([5baa967](https://git.ole-hartwig.eu/pinup/pinup/commit/5baa967608a66ee1af977843e092c312a3befe03))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to e966b74 ([9999ee1](https://git.ole-hartwig.eu/pinup/pinup/commit/9999ee1a68d69471530e5f77854cf8eac38f8bed))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to 2a9f571 ([220ff58](https://git.ole-hartwig.eu/pinup/pinup/commit/220ff580312ffd7f8b1ccded585cbe4f9d7308ce))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to d4a01aa ([f9bf494](https://git.ole-hartwig.eu/pinup/pinup/commit/f9bf49481e196036fae9e738e627150429d2f5c7))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to a7cd664 ([7484fb3](https://git.ole-hartwig.eu/pinup/pinup/commit/7484fb3b4f83e7b906de1153750d7f60d07e6f1d))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to 53022b8 ([ac6fe3d](https://git.ole-hartwig.eu/pinup/pinup/commit/ac6fe3d8b28959d74622f17cd996a1ab7852ef5d))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to 07ccf8f ([a0224b7](https://git.ole-hartwig.eu/pinup/pinup/commit/a0224b7b593dca1b3e8689c1cd377240832534d2))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to 3333817 ([12cfd87](https://git.ole-hartwig.eu/pinup/pinup/commit/12cfd87d703ccbbb061265cb540f65c2bc375159))
* **deps:** update registry.ole-hartwig.eu/devops/images/pinup:0 docker digest to d8aa4ad ([fd33380](https://git.ole-hartwig.eu/pinup/pinup/commit/fd3338021197b793a9977826ba47dcb0756dc561))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to 0263540 ([bafce1d](https://git.ole-hartwig.eu/pinup/pinup/commit/bafce1d701d50566d52921eb2f0ca73e91d0f945))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to 26d1fb6 ([bf55596](https://git.ole-hartwig.eu/pinup/pinup/commit/bf55596a42aea187ca6b94ab7375f1a678a1b922))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to e53ae01 ([f06cbfd](https://git.ole-hartwig.eu/pinup/pinup/commit/f06cbfddf0cb28aa8ed160ff4a47d34b29765653))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to 3c9c6d1 ([d7717de](https://git.ole-hartwig.eu/pinup/pinup/commit/d7717de2a0546bd67f2e2dfe6901c405b9379659))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to 47c7350 ([6007304](https://git.ole-hartwig.eu/pinup/pinup/commit/6007304f7308dccdfbf7b251d25a458cb4cbc9d3))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to 1c38433 ([ebd3ec0](https://git.ole-hartwig.eu/pinup/pinup/commit/ebd3ec0210a2ba2860008f9aaf0fbf3e9281ddc4))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to ecedeba ([afa847d](https://git.ole-hartwig.eu/pinup/pinup/commit/afa847d482bf291c281f15f60333e67763e4cd92))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to cf01a44 ([78d3ae9](https://git.ole-hartwig.eu/pinup/pinup/commit/78d3ae9468753a6af514b51d35119fb22c7f64dc))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to 494e6dd ([4393101](https://git.ole-hartwig.eu/pinup/pinup/commit/4393101a3dc3eef6b791bc22af70a03ef9594777))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to 21275c2 ([43d0502](https://git.ole-hartwig.eu/pinup/pinup/commit/43d050289ee788238f0f535f3bf920557467b60c))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to 4fe4139 ([ab59fed](https://git.ole-hartwig.eu/pinup/pinup/commit/ab59feda9907c7eebd923341673a9d1c9502306d))
* **deps:** update registry.ole-hartwig.eu/devops/images/pinup:0 docker digest to 2052638 ([618136e](https://git.ole-hartwig.eu/pinup/pinup/commit/618136e0dd2f626ed88b4321b4e509e52fb9bd54))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to f6d07c8 ([323f92f](https://git.ole-hartwig.eu/pinup/pinup/commit/323f92fcbfb3c1cd5ea3b15b73b014b2d8016a1b))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to 4aa2b85 ([9221857](https://git.ole-hartwig.eu/pinup/pinup/commit/92218572313f2ce8e9c5fdafcd6ac5d9860be453))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to f8f8e52 ([82646d6](https://git.ole-hartwig.eu/pinup/pinup/commit/82646d644bfdcd7708599ad10c0efddbb50edc9c))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to 38d1bee ([8134805](https://git.ole-hartwig.eu/pinup/pinup/commit/8134805c1209c19271727028d04656a3bb8cbc94))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to 2063b52 ([f6ca2a5](https://git.ole-hartwig.eu/pinup/pinup/commit/f6ca2a5ece827aefafb468bb57f6df9b06224c09))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to 16e5018 ([b965f0b](https://git.ole-hartwig.eu/pinup/pinup/commit/b965f0b482303f7bef4072b16c483f0b12859523))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to 7ac6b3a ([4ed44fe](https://git.ole-hartwig.eu/pinup/pinup/commit/4ed44fe04f2b030853d3dab8cb2963abf79543ec))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to 7a82e02 ([76a3ff0](https://git.ole-hartwig.eu/pinup/pinup/commit/76a3ff08dfbe5d8b75295e78e0b6b2eb7dd55ac5))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to eeaadc6 ([00a7479](https://git.ole-hartwig.eu/pinup/pinup/commit/00a7479664cc32cc03ff0c9855be40721e16a81e))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to cee8ae4 ([2d6a993](https://git.ole-hartwig.eu/pinup/pinup/commit/2d6a993efb7099d1074d360c5eb263411e7155c4))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to 74ae4f2 ([0e26c40](https://git.ole-hartwig.eu/pinup/pinup/commit/0e26c403162bd8830f1f9084cebd67d1d50c09bb))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to b1dad18 ([1a4b70c](https://git.ole-hartwig.eu/pinup/pinup/commit/1a4b70cdcf06b41fecb7e3702ed59a9f603043a0))
* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to 0c3bf67 ([27de677](https://git.ole-hartwig.eu/pinup/pinup/commit/27de6771a1d1fbd1746ff7eec02bfdc813057a20))

### :repeat: Chores

* **deps:** update dependency registry.ole-hartwig.eu/devops/images/franken-php/ci to v3.2.364-8.5 ([f8d75a1](https://git.ole-hartwig.eu/pinup/pinup/commit/f8d75a1cac76e1a0883fcdd77d7b697065656e23))

## [0.72.0](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.71.5...v0.72.0) (2026-11-19)

### :sparkles: Features

* **security:** treat an upstream tag's CVE fix as a security update ([7bc38d3](https://git.ole-hartwig.eu/pinup/pinup/commit/7bc38d39967f9c9cad5bd4302df856446af4ff0d))

### :bug: Fixes

* **security:** a release-note CVE must be younger than the release citing it ([25e4a5e](https://git.ole-hartwig.eu/pinup/pinup/commit/25e4a5e3692388923c09ab2818314a3a2e47ad62))

### :memo: Documentation

* the images are built on Tumbleweed; record what of spec §14 runs ([ce3c2be](https://git.ole-hartwig.eu/pinup/pinup/commit/ce3c2be94b3778897d30d87e373695a45b44d1aa))

### :repeat: Continuous Integrations

* **deps:** update registry.ole-hartwig.eu/devops/images/golang:1.27.4 docker digest to ef26c94 ([354fe48](https://git.ole-hartwig.eu/pinup/pinup/commit/354fe483182a9e4035cfa70ab82819436f467691))
* pin the Go image by tag and digest ([c9656f8](https://git.ole-hartwig.eu/pinup/pinup/commit/c9656f805aabb495a8562213e6798924b9077050))
* **deps:** update registry.ole-hartwig.eu/devops/images/pinup:0 docker digest to 8d8d606 ([0995feb](https://git.ole-hartwig.eu/pinup/pinup/commit/0995feb8ca52d35496ae5718c1f35e577d844e75))
* run govulncheck as a blocking job ([2dcaa26](https://git.ole-hartwig.eu/pinup/pinup/commit/2dcaa2632f556eb33302b9e46fb7320e106638c4))
* **deps:** update registry.ole-hartwig.eu/devops/images/pinup:0 docker digest to 9df7908 ([f1ab146](https://git.ole-hartwig.eu/pinup/pinup/commit/f1ab14681230c8cb27899d4a8ac226a704d946d5))
* **deps:** update registry.ole-hartwig.eu/devops/images/pinup:0 docker digest to 2010664 ([2dfae48](https://git.ole-hartwig.eu/pinup/pinup/commit/2dfae4897ab91a51fe90e7b11c5f28da1832183c))

## [0.71.5](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.71.4...v0.71.5) (2026-11-17)

### :repeat: Chores

* **deps:** update lefthook hook images ([c7e14b0](https://git.ole-hartwig.eu/pinup/pinup/commit/c7e14b08a87ef6b6b955116f552baa8ae328537c))

## [0.71.4](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.71.3...v0.71.4) (2026-11-16)

### :bug: Fixes

* **runner:** wait for the pushed branch before opening its request ([1f74e6a](https://git.ole-hartwig.eu/pinup/pinup/commit/1f74e6afa5695ffa3638f4c03572fa447fea18e1))

## [0.71.3](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.71.2...v0.71.3) (2026-11-16)

### :repeat: Continuous Integrations

* **deps:** update registry.ole-hartwig.eu/devops/images/pinup:0 docker digest to f42058c ([7fbe4fa](https://git.ole-hartwig.eu/pinup/pinup/commit/7fbe4faebb4ed052e01317892596f7dd10d88352))

### :repeat: Chores

* **repo-templates:** sync ([6254188](https://git.ole-hartwig.eu/pinup/pinup/commit/625418810c9f5a614bbf2a9d5d5c7586728358c8))

## [0.71.2](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.71.1...v0.71.2) (2026-11-13)

### :bug: Fixes

* **planner:** give a security fix of a digest-pinned reference its digest ([a29b33f](https://git.ole-hartwig.eu/pinup/pinup/commit/a29b33f44e7652211b24ab5b7bcace1b0a214562))

### :repeat: Continuous Integrations

* **deps:** update registry.ole-hartwig.eu/devops/images/pinup:0 docker digest to a690225 ([5406df8](https://git.ole-hartwig.eu/pinup/pinup/commit/5406df82667752a6f4dfad30d4934fb2b261f92a))
* publish the dogfood run's consumer index for the runner's fast lane ([cb1c330](https://git.ole-hartwig.eu/pinup/pinup/commit/cb1c33011fe83c477351d124d7dc9af9d82c07c3))

## [0.71.1](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.71.0...v0.71.1) (2026-11-13)

### :bug: Fixes

* **deps:** update dependency registry.ole-hartwig.eu/devops/images/golang to v1.27.4 ([393b21c](https://git.ole-hartwig.eu/pinup/pinup/commit/393b21cc2daf1c913a1830aa8c6134192191b454))

## [0.71.0](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.70.0...v0.71.0) (2026-11-13)

### :sparkles: Features

* **report:** mark an armed request as merging automatically on the dashboard ([474848a](https://git.ole-hartwig.eu/pinup/pinup/commit/474848ab732aedcb6fd9c06fab5b5ddb9701f57a))

### :bug: Fixes

* **runner:** keep a withheld automerge withheld, and never withhold a lock refresh ([210151d](https://git.ole-hartwig.eu/pinup/pinup/commit/210151dc2b1a194c61d4273754bb168f26e7ec4d))

### :white_check_mark: Tests

* **mutate:** break the lock fingerprint, the persisting withhold and the armed mark ([76ffa8c](https://git.ole-hartwig.eu/pinup/pinup/commit/76ffa8c914ee47361da2887840f3eac0be83f304))

## [0.70.0](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.69.9...v0.70.0) (2026-11-12)

### :sparkles: Features

* **planner:** treat a bump that moves an advised transitive package as a security fix ([ec237d5](https://git.ole-hartwig.eu/pinup/pinup/commit/ec237d585f1fa85cfb2835648ce118440bf7a31e))

## [0.69.9](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.69.8...v0.69.9) (2026-11-12)

### :bug: Fixes

* **config:** merge mergeable options across presets as Renovate does ([0a7e914](https://git.ole-hartwig.eu/pinup/pinup/commit/0a7e9149bba4afbd3ec0865ec926db518ba93388))

## [0.69.8](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.69.7...v0.69.8) (2026-11-12)

### :bug: Fixes

* **planner:** open a branch with a security fix outside a sibling's window ([ea9c35f](https://git.ole-hartwig.eu/pinup/pinup/commit/ea9c35f0db58f89cfe21c08ca62e80c3cfaad42b))

## [0.69.7](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.69.6...v0.69.7) (2026-11-12)

### :bug: Fixes

* **config:** layer a repository file over the run's configuration ([e09a0a9](https://git.ole-hartwig.eu/pinup/pinup/commit/e09a0a9b749ea331f5ded4d4a52c64cc394402ba))

## [0.69.6](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.69.5...v0.69.6) (2026-11-12)

### :bug: Fixes

* **dashboard:** stay within the platform's issue size limit ([1c6872c](https://git.ole-hartwig.eu/pinup/pinup/commit/1c6872c6270d1ab118a63577756d4f60388703fd))

### :barber: Styles

* gofmt the fake platform's fields ([44dc300](https://git.ole-hartwig.eu/pinup/pinup/commit/44dc300db0bdfc190e39f33e69956c70a6cc270a))

## [0.69.5](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.69.4...v0.69.5) (2026-11-12)

### :bug: Fixes

* **npm:** prune bumped packages from the lock instead of naming them ([d76808f](https://git.ole-hartwig.eu/pinup/pinup/commit/d76808f9426ec0d4774817643a97b4db31d2f7e4))

## [0.69.4](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.69.3...v0.69.4) (2026-11-12)

### :bug: Fixes

* **automerge:** merge only inside the update's schedule window ([cba999a](https://git.ole-hartwig.eu/pinup/pinup/commit/cba999a2a4c999351ab52fb3e445dc7dcd916fcd))

### :memo: Documentation

* **automerge:** keep code spans on one line for markdownlint ([e03efe5](https://git.ole-hartwig.eu/pinup/pinup/commit/e03efe5a0638258f235447b004ff504993b4fcda))

### :repeat: Continuous Integrations

* **deps:** update registry.ole-hartwig.eu/devops/images/pinup:0 docker digest to 848e300 ([67a1f64](https://git.ole-hartwig.eu/pinup/pinup/commit/67a1f642e417bddf212019ff1b7deee63fbd7ea9))
* **deps:** update registry.ole-hartwig.eu/devops/images/pinup:0 docker digest to 3e30fdf ([8fcbd07](https://git.ole-hartwig.eu/pinup/pinup/commit/8fcbd07032adecb008be980d89ada392c3f2a66e))
* **deps:** update registry.ole-hartwig.eu/devops/images/pinup:0 docker digest to 72a8dcc ([2abcf83](https://git.ole-hartwig.eu/pinup/pinup/commit/2abcf83c5dce778cfb6f11d6a5dd0c12b1a9280b))

## [0.69.3](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.69.2...v0.69.3) (2026-11-09)

### :bug: Fixes

* **runner:** tell dependencies apart in the revert fingerprint ([49e85b2](https://git.ole-hartwig.eu/pinup/pinup/commit/49e85b24154250ac161aae8b226a2907e4506283))

### :repeat: Continuous Integrations

* **deps:** update registry.ole-hartwig.eu/devops/images/pinup:0 docker digest to 2d35ef4 ([0461630](https://git.ole-hartwig.eu/pinup/pinup/commit/04616301a2e27c194e49895b0aa21cab64bca89a))

## [0.69.2](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.69.1...v0.69.2) (2026-11-09)

### :repeat: Chores

* **repo-templates:** sync ([de53b22](https://git.ole-hartwig.eu/pinup/pinup/commit/de53b22667b08598ed6dc50b8e11f69643bbb707))

## [0.69.1](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.69.0...v0.69.1) (2026-11-09)

### :repeat: Chores

* **repo-templates:** sync ([9a4ba51](https://git.ole-hartwig.eu/pinup/pinup/commit/9a4ba51fcac12666e2b970e983558ce006e4595a))

## [0.69.0](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.68.9...v0.69.0) (2026-11-08)

### :sparkles: Features

* **runner:** postUpgradeTasks dropWhenUnchanged drops a bump its tasks left unchanged ([1d5d4bb](https://git.ole-hartwig.eu/pinup/pinup/commit/1d5d4bb49c204ef3933102ed54912f6423aa2840))

### :repeat: Continuous Integrations

* **deps:** update registry.ole-hartwig.eu/devops/images/pinup:0 docker digest to 370627a ([6b699a5](https://git.ole-hartwig.eu/pinup/pinup/commit/6b699a5e2c1b5f2c6038527d7ca01e9f43045813))

## [0.68.9](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.68.8...v0.68.9) (2026-11-07)

### :repeat: Chores

* **repo-templates:** sync ([23a148c](https://git.ole-hartwig.eu/pinup/pinup/commit/23a148c0e62634d4a13cd4adc66b19d764385ee0))

## [0.68.8](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.68.7...v0.68.8) (2026-11-07)

### :repeat: Continuous Integrations

* **deps:** update registry.ole-hartwig.eu/devops/images/pinup:0 docker digest to fa8ab84 ([05f624a](https://git.ole-hartwig.eu/pinup/pinup/commit/05f624a9fa7497de06845e9cb65f63bb06b0762e))

### :repeat: Chores

* **repo-templates:** sync ([901a1d9](https://git.ole-hartwig.eu/pinup/pinup/commit/901a1d9d8e2812860744e44510abbecda7117904))

## [0.68.7](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.68.6...v0.68.7) (2026-11-06)

### :bug: Fixes

* **lookup:** --own-hosts covers the URL a custom datasource builds ([c8a1fc0](https://git.ole-hartwig.eu/pinup/pinup/commit/c8a1fc04c6a6e61a385b2b5b611fb7702825045a))

### :repeat: Continuous Integrations

* **deps:** update registry.ole-hartwig.eu/devops/images/pinup:0 docker digest to 692bf13 ([7830f86](https://git.ole-hartwig.eu/pinup/pinup/commit/7830f86fb53f35442633443304cc9cbd6155a4b9))

## [0.68.6](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.68.5...v0.68.6) (2026-11-04)

### :repeat: Chores

* **repo-templates:** sync ([98c9c0d](https://git.ole-hartwig.eu/pinup/pinup/commit/98c9c0d269f57df47ccf7fbfcc852323850f168f))

## [0.68.5](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.68.4...v0.68.5) (2026-11-03)

### :bug: Fixes

* **artifacts:** ignoreDeps holds for the components of a build manifest ([697ea1f](https://git.ole-hartwig.eu/pinup/pinup/commit/697ea1f771e312d4f073ea852cad1b6f711c55b0))

### :repeat: Continuous Integrations

* **deps:** update registry.ole-hartwig.eu/devops/images/pinup:0 docker digest to a7a9410 ([e6f91ae](https://git.ole-hartwig.eu/pinup/pinup/commit/e6f91ae2b52d5bfec7a23d8beb1168a1a10d68d7))
* **deps:** update registry.ole-hartwig.eu/devops/images/pinup:0 docker digest to 5764a24 ([03ab76a](https://git.ole-hartwig.eu/pinup/pinup/commit/03ab76a0487612a131ea0e4ada767fe62c02afe8))
* **deps:** update registry.ole-hartwig.eu/devops/images/pinup:0 docker digest to b960750 ([12c7843](https://git.ole-hartwig.eu/pinup/pinup/commit/12c784376031a867c1d2af501c324ea8213a7f9c))
* **deps:** update registry.ole-hartwig.eu/devops/images/pinup:0 docker digest to aeb6af2 ([18606cf](https://git.ole-hartwig.eu/pinup/pinup/commit/18606cf51b56217474886b875c4d3809eaa9521c))

## [0.68.4](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.68.3...v0.68.4) (2026-10-31)

### :bug: Fixes

* **planner:** carry one update per dependency on a branch ([54cde23](https://git.ole-hartwig.eu/pinup/pinup/commit/54cde23c278885826d5afefec96a87a567bf7387))

### :repeat: Continuous Integrations

* **deps:** update registry.ole-hartwig.eu/devops/images/pinup:0 docker digest to 6b8a0e7 ([82ad72f](https://git.ole-hartwig.eu/pinup/pinup/commit/82ad72fdd63a4fbd58cc962c6987a33ae554361d))
* **deps:** update registry.ole-hartwig.eu/devops/images/pinup:0 docker digest to 6473bf8 ([159abc7](https://git.ole-hartwig.eu/pinup/pinup/commit/159abc7d47775c40189f59f76c038977f34aeec9))

## [0.68.3](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.68.2...v0.68.3) (2026-10-28)

### :bug: Fixes

* **plugin:** postUpgradeTasks run at the repository root ([14a7c63](https://git.ole-hartwig.eu/pinup/pinup/commit/14a7c63fa307d931b1ffa6556bf4aabbb8caf1b0))

### :repeat: Continuous Integrations

* **deps:** update registry.ole-hartwig.eu/devops/images/pinup:0 docker digest to a54fbac ([3f5d0b5](https://git.ole-hartwig.eu/pinup/pinup/commit/3f5d0b55000371183ff3ff3523329873c934ecd5))
* **deps:** update registry.ole-hartwig.eu/devops/images/pinup:0 docker digest to 5a6351b ([d7c85e4](https://git.ole-hartwig.eu/pinup/pinup/commit/d7c85e478aea97e55fa783011acc86bb7b555135))

## [0.68.2](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.68.1...v0.68.2) (2026-10-27)

### :bug: Fixes

* **gittagsds:** git ls-remote reaches remotes through the egress proxy ([e2cc45f](https://git.ole-hartwig.eu/pinup/pinup/commit/e2cc45fb4cfcb34eb938fb81eb501834672ddfe2))

## [0.68.1](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.68.0...v0.68.1) (2026-10-26)

### :bug: Fixes

* **run:** the fast lane skips consumers that are no longer live projects ([444d524](https://git.ole-hartwig.eu/pinup/pinup/commit/444d5248e5b8565fbf3c19437e092c82910c8829))

### :repeat: Continuous Integrations

* **deps:** update registry.ole-hartwig.eu/devops/images/pinup:0 docker digest to 18de914 ([29774de](https://git.ole-hartwig.eu/pinup/pinup/commit/29774dec454b5fb75b284b39080daca9a196673e))

## [0.68.0](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.67.1...v0.68.0) (2026-10-24)

### :sparkles: Features

* **images:** publish the golden images, verified with cosign.pub ([99fb049](https://git.ole-hartwig.eu/pinup/pinup/commit/99fb0492d983294a5e49a799db7356baccc399ee))

## [0.67.1](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.67.0...v0.67.1) (2026-10-24)

### :repeat: Continuous Integrations

* **deps:** update registry.ole-hartwig.eu/devops/images/pinup:0 docker digest to f3dce9f ([ae9df3f](https://git.ole-hartwig.eu/pinup/pinup/commit/ae9df3f0e4d8634775f251f5dfafe631e470dabe))

### :repeat: Chores

* **deps:** update cgr.dev/chainguard/wolfi-base:latest docker digest to 360896e ([6790591](https://git.ole-hartwig.eu/pinup/pinup/commit/6790591bb67620e22f0de4417e9dfcdd8e9ecbab))

## [0.67.0](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.66.3...v0.67.0) (2026-10-24)

### :sparkles: Features

* **security:** lift a direct CVE fix past the release age in pnpm locks too ([dcc469d](https://git.ole-hartwig.eu/pinup/pinup/commit/dcc469d70e272996c330ebf539754eb79b62a2e0))

## [0.66.3](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.66.2...v0.66.3) (2026-10-24)

### :bug: Fixes

* **security:** lift a CVE fix past the project's release age and check it landed ([29ca3b2](https://git.ole-hartwig.eu/pinup/pinup/commit/29ca3b220f294ac2df6fa12e9e59be3ebe24d65e))

### :repeat: Continuous Integrations

* **deps:** update registry.ole-hartwig.eu/devops/images/pinup:0 docker digest to dae618d ([fff7122](https://git.ole-hartwig.eu/pinup/pinup/commit/fff7122b5499d32de555db7d0b9f4d1902622726))

## [0.66.2](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.66.1...v0.66.2) (2026-10-23)

### :bug: Fixes

* **fast-lane:** leave routine lock maintenance to the scheduled run ([d291be6](https://git.ole-hartwig.eu/pinup/pinup/commit/d291be6a5df61ca6fd92aa2c2635d1cb9c19ae0b))
* **lookup:** look the released package up once per fast-lane run ([e703c79](https://git.ole-hartwig.eu/pinup/pinup/commit/e703c79337d6f3a9d2df6b18837881033a01ed0d))
* **fast-lane:** skip consumers that follow the release by a floating major ([9cdd325](https://git.ole-hartwig.eu/pinup/pinup/commit/9cdd325ef23106242b4160166396ac6aa1894812))

### :repeat: Continuous Integrations

* **deps:** update registry.ole-hartwig.eu/devops/images/pinup:0 docker digest to 8f87ad3 ([d11f17f](https://git.ole-hartwig.eu/pinup/pinup/commit/d11f17f566f6c6a7ba3b1ad3b684e1b55fb71b69))

### :repeat: Chores

* **deps:** update cgr.dev/chainguard/wolfi-base:latest docker digest to f15fea2 ([adec4d9](https://git.ole-hartwig.eu/pinup/pinup/commit/adec4d912c754976af7743e36766039723b9bb56))

## [0.66.1](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.66.0...v0.66.1) (2026-10-23)

### :bug: Fixes

* **ci:** run update:pinup on the IPv4 runner pool ([6c198c3](https://git.ole-hartwig.eu/pinup/pinup/commit/6c198c3cb72661f73ba311a1b656c61e2f0f11e9))

## [0.66.0](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.65.9...v0.66.0) (2026-10-22)

### :sparkles: Features

* **runner:** arm automerge once GitLab has the pipeline (arm-watch) ([91c24a5](https://git.ole-hartwig.eu/pinup/pinup/commit/91c24a5c3c57354aa385f0a3741599c0107a66e4))

### :white_check_mark: Tests

* **mutate:** two mutators for the arm watch ([204bc2d](https://git.ole-hartwig.eu/pinup/pinup/commit/204bc2d0b03682c0534f12ed45a642f8d6d214e8))

## [0.65.9](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.65.8...v0.65.9) (2026-10-22)

### :repeat: Chores

* **repo-templates:** sync ([2bbf24d](https://git.ole-hartwig.eu/pinup/pinup/commit/2bbf24d903ddb258898ceab7338496acd6a45236))

## [0.65.8](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.65.7...v0.65.8) (2026-10-22)

### :repeat: Continuous Integrations

* **deps:** update registry.ole-hartwig.eu/devops/images/pinup:0 docker digest to 1034473 ([2a23c17](https://git.ole-hartwig.eu/pinup/pinup/commit/2a23c17aba423b2a4a8fe0f70ab727440e462ab6))

### :repeat: Chores

* **deps:** update alpine + wolfi packages ([5d4072a](https://git.ole-hartwig.eu/pinup/pinup/commit/5d4072a93b5d4f4304ca17d813239de6ce1ea863))

## [0.65.7](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.65.6...v0.65.7) (2026-10-21)

### :repeat: Continuous Integrations

* **deps:** update registry.ole-hartwig.eu/devops/images/pinup:0 docker digest to 08e7288 ([f01c1b7](https://git.ole-hartwig.eu/pinup/pinup/commit/f01c1b7ec82780f30e1e84381c9b80f5f2b18d25))

### :repeat: Chores

* **deps:** update dependency php-8.5 to v8.5.11-r4 ([a35a668](https://git.ole-hartwig.eu/pinup/pinup/commit/a35a6685c96fcd32d0044e8d0834fc988b1efa38))

## [0.65.6](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.65.5...v0.65.6) (2026-10-20)

### :bug: Fixes

* **deps:** update dependency registry.ole-hartwig.eu/devops/images/golang to v1.27.3 ([1aff779](https://git.ole-hartwig.eu/pinup/pinup/commit/1aff779fe9bab2b9eb5018e566d7d41831aa0290))

### :repeat: Continuous Integrations

* **deps:** update registry.ole-hartwig.eu/devops/images/pinup:0 docker digest to 6c0c4e7 ([37418dc](https://git.ole-hartwig.eu/pinup/pinup/commit/37418dc3a4244fd57227afbe17a8d223d6340975))

### :repeat: Chores

* **deps:** update dependency go-1.27 to v1.27.3-r0 ([56500ad](https://git.ole-hartwig.eu/pinup/pinup/commit/56500ade6d56d8f37e828301ba60f74a7751ebe9))

## [0.65.5](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.65.4...v0.65.5) (2026-10-17)

### :bug: Fixes

* **ci:** read the signing key from PINUP_GPG_PRIVATE_KEY_B64 ([6613f0b](https://git.ole-hartwig.eu/pinup/pinup/commit/6613f0b11fbca02fb515c8917c13e9f2a9351b8a))

## [0.65.4](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.65.3...v0.65.4) (2026-10-16)

### :repeat: Chores

* **repo-templates:** sync ([9a30784](https://git.ole-hartwig.eu/pinup/pinup/commit/9a30784c80244d44b8dbdaeb01173b135493083d))

## [0.65.3](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.65.2...v0.65.3) (2026-10-16)

### :bug: Fixes

* **planner:** never move a dependency below the version in use, and verify the withdrawal list's signature ([6fc5fc9](https://git.ole-hartwig.eu/pinup/pinup/commit/6fc5fc98690cc3d1f9f35d6fad6aa6780c96d90a))

## [0.65.2](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.65.1...v0.65.2) (2026-10-16)

### :bug: Fixes

* **report:** keep a failed branch's message on its dashboard line ([f11015e](https://git.ole-hartwig.eu/pinup/pinup/commit/f11015e5884721f6a56eb399d5ef3bdce866cc0e))
* **httpx:** refuse dials to private and special addresses a configuration names ([271a6bb](https://git.ole-hartwig.eu/pinup/pinup/commit/271a6bbf84aaa4c7142abc83f49793cbb965955c))

## [0.65.1](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.65.0...v0.65.1) (2026-10-16)

### :bug: Fixes

* **report:** keep plan strings on one line and sanitise the plan diff ([e988d04](https://git.ole-hartwig.eu/pinup/pinup/commit/e988d04bb6430a8d7cf554bad13a73fcd53c62aa))

## [0.65.0](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.64.6...v0.65.0) (2026-10-16)

### :sparkles: Features

* **artifacts:** read what the build shipped and pin what an advisory names ([b4e1589](https://git.ole-hartwig.eu/pinup/pinup/commit/b4e15891c9ee4f03fcde21c04d65feefc4b122a1))

## [0.64.6](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.64.5...v0.64.6) (2026-10-16)

### :repeat: Continuous Integrations

* **deps:** update registry.ole-hartwig.eu/devops/images/pinup:0 docker digest to f8fae78 ([86326a6](https://git.ole-hartwig.eu/pinup/pinup/commit/86326a6c79c113a753998eb7b9a315e62e68d1b4))

### :repeat: Chores

* **deps:** update dependency npm-12 to v12.2.1-r0 ([719f0ff](https://git.ole-hartwig.eu/pinup/pinup/commit/719f0ff854945aad4fd1941ed410adc0f9dceb13))

## [0.64.5](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.64.4...v0.64.5) (2026-10-16)

### :bug: Fixes

* **gitlab:** cancel automerge via cancel_auto_merge, arm with auto_merge ([cce40a5](https://git.ole-hartwig.eu/pinup/pinup/commit/cce40a5f2b1160dab5235c91b637b9b7a246665e))
* **plugin:** let npm lock refreshes read bundled packages under allow-remote=root ([91d0643](https://git.ole-hartwig.eu/pinup/pinup/commit/91d06434c985498a9138f6fc9138048e0d913b16))

## [0.64.4](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.64.3...v0.64.4) (2026-10-15)

### :bug: Fixes

* **planner:** allowedVersions bounds a range's bump, not only the candidates ([5961b96](https://git.ole-hartwig.eu/pinup/pinup/commit/5961b96f729dc52fc16ebfa9cbf5a84c64d4568e))

## [0.64.3](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.64.2...v0.64.3) (2026-10-15)

### :bug: Fixes

* **extract:** move a tag and its commit written apart, and hold a branch whose edit was refused ([6d1696a](https://git.ole-hartwig.eu/pinup/pinup/commit/6d1696a4d4ccdb91dc6e096bc13c77a0672d2383))

## [0.64.2](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.64.1...v0.64.2) (2026-10-15)

### :repeat: Continuous Integrations

* **deps:** update registry.ole-hartwig.eu/devops/images/pinup:0 docker digest to 6e5ff8b ([3cf44d3](https://git.ole-hartwig.eu/pinup/pinup/commit/3cf44d30e45afae31986751ed1d29eb00b1c8c71))

### :repeat: Chores

* **deps:** update dependency nodejs-24 to v24.22.0-r0 ([fab9140](https://git.ole-hartwig.eu/pinup/pinup/commit/fab9140c0f6707a06fc0b1650597fc06b510f887))

## [0.64.1](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.64.0...v0.64.1) (2026-10-14)

### :memo: Documentation

* **readme:** state the measured hourly run, 40 vs 10.6 minutes ([be9940c](https://git.ole-hartwig.eu/pinup/pinup/commit/be9940c6d861c8312d44cacf5e9372d000aca411))

### :repeat: Continuous Integrations

* **deps:** update registry.ole-hartwig.eu/devops/images/pinup:0 docker digest to e13a2d8 ([4308a38](https://git.ole-hartwig.eu/pinup/pinup/commit/4308a3893fc3cc6274b98d269157879b4f421d4a))

### :repeat: Chores

* **deps:** update dependency php-8.5 to v8.5.11-r3 ([43d1296](https://git.ole-hartwig.eu/pinup/pinup/commit/43d12967e550bb29782fb84b5d8dd1e5f32138e6))

## [0.64.0](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.63.3...v0.64.0) (2026-10-13)

### :sparkles: Features

* **runner:** co-resolve composer branches that only resolve together ([e29b70b](https://git.ole-hartwig.eu/pinup/pinup/commit/e29b70bd3b603a350aa0159b96231720e246f5a5))

## [0.63.3](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.63.2...v0.63.3) (2026-10-13)

### :bug: Fixes

* **run:** a branch that fails to publish in a narrowed run fails the job ([14cc0f7](https://git.ole-hartwig.eu/pinup/pinup/commit/14cc0f7de6e568651b342eeebe60ac8f620542ae))

### :repeat: Continuous Integrations

* **deps:** update registry.ole-hartwig.eu/devops/images/pinup:0 docker digest to 98959c4 ([8783e8e](https://git.ole-hartwig.eu/pinup/pinup/commit/8783e8e886211e6d73491487b922ffd467be4958))

## [0.63.2](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.63.1...v0.63.2) (2026-10-12)

### :repeat: Continuous Integrations

* **deps:** update registry.ole-hartwig.eu/devops/images/pinup:0 docker digest to 44ac9c0 ([a7d13de](https://git.ole-hartwig.eu/pinup/pinup/commit/a7d13de8eb084dd267faead748c8f60667137782))
* **deps:** pin the exact Go version of the golden image ([8f19db6](https://git.ole-hartwig.eu/pinup/pinup/commit/8f19db69086c17e4b0c1f51803f428fd73b4a3cb))

### :repeat: Chores

* **deps:** update alpine + wolfi packages ([ab58cca](https://git.ole-hartwig.eu/pinup/pinup/commit/ab58cca04b867946bc30cbeb5b13bb873c6b597b))

## [0.63.1](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.63.0...v0.63.1) (2026-10-11)

### :bug: Fixes

* **planner:** reach a prerelease replacement and honour ignoreUnstable ([52a1ab8](https://git.ole-hartwig.eu/pinup/pinup/commit/52a1ab8ad48b4f4a78a75a88b6e16ebb7f1335ae))

### :repeat: Continuous Integrations

* **lint:** build staticcheck against x/tools v0.52.0 for go1.27.2 ([51a607e](https://git.ole-hartwig.eu/pinup/pinup/commit/51a607e099450e59ed8da1efaa1419559544f026))
* **deps:** update registry.ole-hartwig.eu/devops/images/pinup:0 docker digest to e1086c2 ([9921ac4](https://git.ole-hartwig.eu/pinup/pinup/commit/9921ac42e7f9d17ae200d7393e00cd782e6fa676))

## [0.63.0](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.62.2...v0.63.0) (2026-10-07)

### :sparkles: Features

* **advisories:** lock-only packages reach the watch, and their security refresh opens now ([76265db](https://git.ole-hartwig.eu/pinup/pinup/commit/76265db4db89e175b487776329abc234bff8bd8e))

## [0.62.2](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.62.1...v0.62.2) (2026-10-07)

### :repeat: Continuous Integrations

* **deps:** update registry.ole-hartwig.eu/devops/images/pinup:0 docker digest to 2353314 ([26d52b1](https://git.ole-hartwig.eu/pinup/pinup/commit/26d52b1ea8c3e78ad4413ad1e57e74dd3d114d3b))

### :repeat: Chores

* **deps:** update dependency npm-12 to v12.2.0-r2 [security] ([a7a069c](https://git.ole-hartwig.eu/pinup/pinup/commit/a7a069c1b5bb1d4b5603b985f7a9f07bf6284fb2))

## [0.62.1](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.62.0...v0.62.1) (2026-10-06)

### :bug: Fixes

* **planner:** a package rule wins over the update type's own object ([a8fd942](https://git.ole-hartwig.eu/pinup/pinup/commit/a8fd94201e34a668fc611b55b4f57ae66cb1e935))

### :memo: Documentation

* **advisories:** name the releases that shipped the explicit mapping and the private feed ([4f9733b](https://git.ole-hartwig.eu/pinup/pinup/commit/4f9733b9b89f462f690f89ab3ee4dd03ac14380e))

## [0.62.0](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.61.0...v0.62.0) (2026-10-06)

### :sparkles: Features

* **docker:** an image withdrawal list speaks for its declared scope ([afdc34f](https://git.ole-hartwig.eu/pinup/pinup/commit/afdc34f3cb8473946d050d7f2236ab32f159e787))

### :repeat: Continuous Integrations

* **deps:** update registry.ole-hartwig.eu/devops/images/pinup:0 docker digest to 83bd953 ([4f71e3f](https://git.ole-hartwig.eu/pinup/pinup/commit/4f71e3fc4484459984fdd7b57c15ab3193b58cf7))

## [0.61.0](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.60.0...v0.61.0) (2026-10-06)

### :sparkles: Features

* **advisories:** the Go toolchain is asked as OSV's stdlib ([ee8a386](https://git.ole-hartwig.eu/pinup/pinup/commit/ee8a386804ede6a55a46b81ec780f0bdd877174f))

## [0.60.0](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.59.0...v0.60.0) (2026-10-06)

### :sparkles: Features

* **advisories:** a rule maps a pin to an OSV package ([ae0017e](https://git.ole-hartwig.eu/pinup/pinup/commit/ae0017e590cf09e04c617aa6175121340ab9edf8))

## [0.59.0](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.58.0...v0.59.0) (2026-10-06)

### :sparkles: Features

* **advisories:** the installation's own advisory feed in the OSV schema ([4aa01f8](https://git.ole-hartwig.eu/pinup/pinup/commit/4aa01f84a9e80123af3225fd8078f34bd61e5c51))

### :memo: Documentation

* advisory sources as one concept, with the TYPO3 lag behind it ([1ff919f](https://git.ole-hartwig.eu/pinup/pinup/commit/1ff919f82dd3340ba5a0a7a005d3571505da800f))

## [0.58.0](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.57.0...v0.58.0) (2026-10-06)

### :sparkles: Features

* **advisories:** three coverage states per dependency ([089afaf](https://git.ole-hartwig.eu/pinup/pinup/commit/089afafdd102fc7a11466e4741e3ba7372b2052e))

## [0.57.0](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.56.0...v0.57.0) (2026-10-06)

### :sparkles: Features

* **advise:** name pinup-only keys in a file Renovate reads ([ab9f10d](https://git.ole-hartwig.eu/pinup/pinup/commit/ab9f10d0257c696e3862710478f7d61962d633ce))

## [0.56.0](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.55.0...v0.56.0) (2026-10-05)

### :sparkles: Features

* **advisories:** ask OSV about custom datasources that name an ecosystem, and state what is never asked ([2e0a580](https://git.ole-hartwig.eu/pinup/pinup/commit/2e0a580c4120185e5a146c34ccf9da62cf7b7d57)) ([!102](https://git.ole-hartwig.eu/pinup/pinup/merge_requests/102))

## [0.55.0](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.54.2...v0.55.0) (2026-10-05)

### :sparkles: Features

* **advisories:** read Packagist's security advisories beside OSV ([8491970](https://git.ole-hartwig.eu/pinup/pinup/commit/8491970fa00df9acd2d17433659228d36406a2c8))

### :repeat: Continuous Integrations

* **deps:** update registry.ole-hartwig.eu/devops/images/pinup:0 docker digest to 777b331 ([96454bc](https://git.ole-hartwig.eu/pinup/pinup/commit/96454bc4162adfd1537b5421a3ce3cbfd9ba6f48))

## [0.54.2](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.54.1...v0.54.2) (2026-10-04)

### :bug: Fixes

* **gitlab:** ask again when GitLab does not see a just-pushed branch yet ([c7e847e](https://git.ole-hartwig.eu/pinup/pinup/commit/c7e847e0647efc1e42a9bf178e43abee86a98843))

## [0.54.1](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.54.0...v0.54.1) (2026-10-04)

### :bug: Fixes

* **security:** a major security fix is never merged automatically ([449aa66](https://git.ole-hartwig.eu/pinup/pinup/commit/449aa664f96c7ac154bebf71d6773cfa57d5a552))

### :repeat: Chores

* **repo-templates:** sync ([b1d8054](https://git.ole-hartwig.eu/pinup/pinup/commit/b1d8054cf67bd4317b76726b8e388c24e7f41e7b))

## [0.54.0](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.53.2...v0.54.0) (2026-10-04)

### :sparkles: Features

* **security:** CISA KEV as a priority for security fixes ([fc77354](https://git.ole-hartwig.eu/pinup/pinup/commit/fc773546e284c06cc03efca4e460ba7883348e6e))

## [0.53.2](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.53.1...v0.53.2) (2026-10-04)

### :bug: Fixes

* **dashboard:** a ticked box also lifts the schedule hold behind it ([2a405d7](https://git.ole-hartwig.eu/pinup/pinup/commit/2a405d75d97d5d94dd76631244c3e8a63b968691))

### :repeat: Continuous Integrations

* **deps:** update registry.ole-hartwig.eu/devops/images/pinup:0 docker digest to cbdc27e ([2e61953](https://git.ole-hartwig.eu/pinup/pinup/commit/2e61953932cd06bd9b0b9e28093fa2a5207cc680))

## [0.53.1](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.53.0...v0.53.1) (2026-10-03)

### :bug: Fixes

* **run:** a narrowed run plans an open group branch whole ([6fa54f4](https://git.ole-hartwig.eu/pinup/pinup/commit/6fa54f4f07ccfa1385fcc9129ae835d42f059a2a))

## [0.52.4](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.52.3...v0.52.4) (2026-10-03)

### :bug: Fixes

* **plugin:** npm lock maintenance moves resolutions ([9953f90](https://git.ole-hartwig.eu/pinup/pinup/commit/9953f907ea19317d3304c343a47b95ab6ccb6e5c))

## [0.52.3](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.52.2...v0.52.3) (2026-10-03)

### :repeat: Continuous Integrations

* **deps:** update registry.ole-hartwig.eu/devops/images/pinup:0 docker digest to dc05b89 ([0acfbfa](https://git.ole-hartwig.eu/pinup/pinup/commit/0acfbfa4a9e27573ba14291ec951619db0eec2c7))

### :repeat: Chores

* **deps:** update alpine + wolfi packages ([56bfe29](https://git.ole-hartwig.eu/pinup/pinup/commit/56bfe2980ca2cef0080b61c68e9be9ee2a5ce37d))

## [0.52.2](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.52.1...v0.52.2) (2026-10-02)

### :bug: Fixes

* **publish:** a description the platform did not keep no longer holds the branch ([d879029](https://git.ole-hartwig.eu/pinup/pinup/commit/d879029d691c82fbf8d589597ad3814ebcad3eed))

## [0.52.1](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.52.0...v0.52.1) (2026-10-02)

### :repeat: Chores

* **deps:** update alpine + wolfi packages ([be22969](https://git.ole-hartwig.eu/pinup/pinup/commit/be229691374b94d49f826556b73220fb3d4cb1ad))

## [0.53.0](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.52.0...v0.53.0) (2026-10-01)

### :sparkles: Features

* **runner:** honour rebaseWhen conflicted ([0ccb248](https://git.ole-hartwig.eu/pinup/pinup/commit/0ccb2487dc418122b260569cdf327772ffe56dec))
* **run:** --cache-ttl-own for lookups at the estate's own registries ([b007d51](https://git.ole-hartwig.eu/pinup/pinup/commit/b007d5155375cbf99c1a38e137a3486ce89b97d0))

## [0.52.0](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.51.1...v0.52.0) (2026-09-30)

### :sparkles: Features

* **runner:** honour rebaseWhen conflicted ([0ccb248](https://git.ole-hartwig.eu/pinup/pinup/commit/0ccb2487dc418122b260569cdf327772ffe56dec))

## [0.51.1](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.51.0...v0.51.1) (2026-09-30)

### :bug: Fixes

* **runner:** keep automerge across a moved base ([b46205a](https://git.ole-hartwig.eu/pinup/pinup/commit/b46205a261996a0719cbba9d87c4af56df96beec))

### :memo: Documentation

* GitHub runs in production, not only against the fake ([19e6aef](https://git.ole-hartwig.eu/pinup/pinup/commit/19e6aef074facccc79796971095d3cd6dd7f46cc))
* narrowed runs, GitHub bot tokens and withdrawn versions as they now behave ([688b474](https://git.ole-hartwig.eu/pinup/pinup/commit/688b4744cae1f6f862882b950b948283770b4ff4)) ([!72](https://git.ole-hartwig.eu/pinup/pinup/merge_requests/72), [!71](https://git.ole-hartwig.eu/pinup/pinup/merge_requests/71), [!78](https://git.ole-hartwig.eu/pinup/pinup/merge_requests/78), [!80](https://git.ole-hartwig.eu/pinup/pinup/merge_requests/80))

## [0.51.0](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.50.0...v0.51.0) (2026-09-29)

### :sparkles: Features

* **dockerds:** withdrawn image versions leave the releases ([6697413](https://git.ole-hartwig.eu/pinup/pinup/commit/669741384a2f68a2e4fed2ba3e82fb398d4eb15f))

## [0.50.0](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.49.9...v0.50.0) (2026-09-28)

### :sparkles: Features

* **apk:** withdrawn versions leave the releases and are moved off like a security fix ([78461e2](https://git.ole-hartwig.eu/pinup/pinup/commit/78461e2931509af506a1addc49a9d1402eba4ced))

### :repeat: Chores

* **repo-templates:** sync ([c6206b6](https://git.ole-hartwig.eu/pinup/pinup/commit/c6206b67d5de4d4061646792973513cf5f56cf02))

## [0.49.9](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.49.8...v0.49.9) (2026-09-28)

### :repeat: Chores

* **repo-templates:** sync ([7d9dcdb](https://git.ole-hartwig.eu/pinup/pinup/commit/7d9dcdba2223288cc868d38bbb695b530b65c4a1))

## [0.49.8](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.49.7...v0.49.8) (2026-09-28)

### :repeat: Chores

* **repo-templates:** sync ([c82a4ef](https://git.ole-hartwig.eu/pinup/pinup/commit/c82a4ef13c47b3f73309636872648ca8091fcb9d))

## [0.49.7](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.49.6...v0.49.7) (2026-09-28)

### :memo: Documentation

* stricter-label exception as a §0 note, reflow paragraph ([0290ded](https://git.ole-hartwig.eu/pinup/pinup/commit/0290ded4781feb5df18b9033ef4a6dd6b7386e6c))
* stricter label wins unless a rule trusts the analyzer ([15f844b](https://git.ole-hartwig.eu/pinup/pinup/commit/15f844b4d7ae28bdf610bed51a330c91c19e35b8))

### :repeat: Continuous Integrations

* **deps:** update registry.ole-hartwig.eu/devops/images/pinup:0 docker digest to 3727417 ([1b084d5](https://git.ole-hartwig.eu/pinup/pinup/commit/1b084d50b457263fa6fb5de12e2db2a95834772b))

### :repeat: Chores

* **repo-templates:** sync ([ad55f76](https://git.ole-hartwig.eu/pinup/pinup/commit/ad55f76838e21f10e5a2dc8ff293e5f6a2d56ab6))

## [0.49.6](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.49.5...v0.49.6) (2026-09-27)

### :bug: Fixes

* **run:** the fast lane writes a group branch nothing is waiting on ([7552ee1](https://git.ole-hartwig.eu/pinup/pinup/commit/7552ee1e6c40e080c6e71e90b6797a75772dafcc))

## [0.49.5](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.49.4...v0.49.5) (2026-09-27)

### :bug: Fixes

* **platform/github:** the dashboard works with an installation token ([74dccf8](https://git.ole-hartwig.eu/pinup/pinup/commit/74dccf84870cffa79ad55b6b9bb192cd785f7778))

## [0.49.4](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.49.3...v0.49.4) (2026-09-27)

### :bug: Fixes

* **versioning/apk:** accept apk's letter and underscore suffixes ([2bc8a94](https://git.ole-hartwig.eu/pinup/pinup/commit/2bc8a9456183ba2f449cca8a7addd5676dc42e3f))

### :repeat: Continuous Integrations

* **deps:** update registry.ole-hartwig.eu/devops/images/pinup:0 docker digest to 3063af2 ([d60bc11](https://git.ole-hartwig.eu/pinup/pinup/commit/d60bc110645c44ce91415cc17955bf8e1d5879f2))

## [0.49.3](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.49.2...v0.49.3) (2026-09-27)

### :bug: Fixes

* **run:** a run narrowed to one package leaves group branches alone ([0354084](https://git.ole-hartwig.eu/pinup/pinup/commit/0354084545f42b6bd0af63dcf66cbb2706c709bc))

### :white_check_mark: Tests

* **git:** no background maintenance in the fixtures ([2645c34](https://git.ole-hartwig.eu/pinup/pinup/commit/2645c3415c7d99c8ba9cbd0facf4b5cf91c4a495))

## [0.49.2](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.49.1...v0.49.2) (2026-09-27)

### :repeat: Chores

* **repo-templates:** sync ([985212a](https://git.ole-hartwig.eu/pinup/pinup/commit/985212a9cc42ded55a3a7452ac938b65ac55fe4e))

## [0.49.1](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.49.0...v0.49.1) (2026-09-26)

### :bug: Fixes

* **run:** a run narrowed to one package leaves the dashboard alone ([d0184a8](https://git.ole-hartwig.eu/pinup/pinup/commit/d0184a849e128c10d9d601d58d53c9a84bb97ea6))

## [0.49.0](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.48.1...v0.49.0) (2026-09-26)

### :sparkles: Features

* **manager:** a github-actions manager, with SHA pins and their version comment ([cee4b74](https://git.ole-hartwig.eu/pinup/pinup/commit/cee4b74d62617a08fbcf905a2cf28c610f5cce64))
* **githubds:** the commit a tag points to, as the datasource's digest ([0156218](https://git.ole-hartwig.eu/pinup/pinup/commit/0156218353fc2aff6d60c4c65c6195bc6851309d))

### :memo: Documentation

* no wrapped line starts with a hash ([3dc02fc](https://git.ole-hartwig.eu/pinup/pinup/commit/3dc02fcd1859e974876868a1708bc90d688610a2))

### :white_check_mark: Tests

* the public fixtures name the github-actions coverage gap too ([bd86f22](https://git.ole-hartwig.eu/pinup/pinup/commit/bd86f2201aa431a3e295ba5b90e571f370fbd6d7))

### :repeat: Continuous Integrations

* **config:** pinup updates the actions of its own image workflow ([afef577](https://git.ole-hartwig.eu/pinup/pinup/commit/afef5779ac076f4cf2a26e5f476cf27227d51132))

## [0.48.1](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.48.0...v0.48.1) (2026-09-26)

### :bug: Fixes

* **config:** packageRules can move a lookup (overrideDatasource, overridePackageName, extractVersion) ([3316ca6](https://git.ole-hartwig.eu/pinup/pinup/commit/3316ca6cb4a975359b4377af390f42b590588736))

## [0.48.0](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.47.1...v0.48.0) (2026-09-26)

### :sparkles: Features

* **planner:** name what allowedVersions keeps out beside an update ([2d1ba58](https://git.ole-hartwig.eu/pinup/pinup/commit/2d1ba58cd49f874c3bedd321a327eb16733bfb95))

## [0.47.1](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.47.0...v0.47.1) (2026-09-26)

### :bug: Fixes

* **advise:** --init suggests image annotations with their versioning ([a297d00](https://git.ole-hartwig.eu/pinup/pinup/commit/a297d007a1d96cced34cfc959f1ad3fbe953d06b))

## [0.47.0](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.46.0...v0.47.0) (2026-09-26)

### :sparkles: Features

* **planner:** a dependency allowedVersions holds back says so ([7f1fba1](https://git.ole-hartwig.eu/pinup/pinup/commit/7f1fba1e218df15e98baa512e985030cae316d94))

### :repeat: Continuous Integrations

* **deps:** pin registry.ole-hartwig.eu/devops/images/pinup docker tag to 56290d5 ([1ce9625](https://git.ole-hartwig.eu/pinup/pinup/commit/1ce9625060edd330fdb4022f4236b874df29298b))
* the REUSE gate is on ([d17cca0](https://git.ole-hartwig.eu/pinup/pinup/commit/d17cca008b25a69efa6a544993630dc965be7181))

## [0.46.0](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.45.2...v0.46.0) (2026-09-25)

### :sparkles: Features

* **advise:** --init proposes a first configuration from the checkout ([c855ab8](https://git.ole-hartwig.eu/pinup/pinup/commit/c855ab81c93f0fd8f1826f1c992f17193436a91a))
* **run:** --coverage puts the pins nothing updates on the dashboard ([b8f5776](https://git.ole-hartwig.eu/pinup/pinup/commit/b8f5776d345ccfd09e7f6ba4ee3aa582a3d73681))

## [0.45.2](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.45.1...v0.45.2) (2026-09-25)

### :bug: Fixes

* **lint:** say truthfully that CI does not check licensing yet; fix the invalid SPDX literal ([721579a](https://git.ole-hartwig.eu/pinup/pinup/commit/721579a99351825e5fa2cc5cb509c957d5c2d20d))

## [0.45.1](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.45.0...v0.45.1) (2026-09-25)

### :bug: Fixes

* **advise:** a pin the plan found by name is held after it moved ([9bd535b](https://git.ole-hartwig.eu/pinup/pinup/commit/9bd535ba47a76bf06616f4c7bd404be61f4f3591))

## [0.45.0](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.44.1...v0.45.0) (2026-09-25)

### :sparkles: Features

* **advise:** a coverage category - what the repository pins that no run updates ([05cf9d9](https://git.ole-hartwig.eu/pinup/pinup/commit/05cf9d9944e22572eeac384ed31329ae67c49747))

### :bug: Fixes

* **advise:** an image on a two-part tag chooses a line, it does not pin ([fe6ccc9](https://git.ole-hartwig.eu/pinup/pinup/commit/fe6ccc9e9965ffbdefffd44694521f0ec62ebb99))

## [0.44.1](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.44.0...v0.44.1) (2026-09-25)

### :bug: Fixes

* **planner:** allowedVersions falls back to an npm range, as in Renovate ([fb3633b](https://git.ole-hartwig.eu/pinup/pinup/commit/fb3633b733fc9694a19fe44b14cdcd5b5df5f247))

## [0.44.0](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.43.1...v0.44.0) (2026-09-25)

### :sparkles: Features

* **plugin:** bound how many tasks run at once across a run ([deef5b3](https://git.ole-hartwig.eu/pinup/pinup/commit/deef5b38285a5e9948f0e394491127b31022a89e))

## [0.43.1](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.43.0...v0.43.1) (2026-09-25)

### :bug: Fixes

* **runner:** arm a new request once GitLab has a pipeline to wait for ([048a8be](https://git.ole-hartwig.eu/pinup/pinup/commit/048a8bea16963c044784fb38b742d1263ee91949))

## [0.43.0](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.42.0...v0.43.0) (2026-09-25)

### :sparkles: Features

* pinup plandiff says what a configuration change does ([0f0933c](https://git.ole-hartwig.eu/pinup/pinup/commit/0f0933c2cd1136b7ad5dbce1826af656ae4fc452))

### :bug: Fixes

* **platform:** report only what the platform shows afterwards ([af263fe](https://git.ole-hartwig.eu/pinup/pinup/commit/af263fe5b759911858c563f8159dd5d1c4710e73))

## [0.42.0](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.41.0...v0.42.0) (2026-09-25)

### :sparkles: Features

* **dashboard:** a held branch names the rule that holds it and when it lifts ([9ba97e7](https://git.ole-hartwig.eu/pinup/pinup/commit/9ba97e79b4afbaae5ef4b9fa844c2fdde2b9fc95))
* **runner:** security fixes skip the limits; labelled requests hold no slot ([b676244](https://git.ole-hartwig.eu/pinup/pinup/commit/b676244d9d6ee42d672552504a561629ba409883))

### :repeat: Continuous Integrations

* composed go@2 ([342c2bd](https://git.ole-hartwig.eu/pinup/pinup/commit/342c2bd912bafdc579f1cff2f35c21335683c38b))

## [0.41.0](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.40.2...v0.41.0) (2026-09-25)

### :sparkles: Features

* **npm:** pnpm's and yarn's release ages are a floor too ([26fafcc](https://git.ole-hartwig.eu/pinup/pinup/commit/26fafccbc19b8b73c2986e5d0f385dddfb804bc3))

### :memo: Documentation

* **tasks:** D.22.4 and D.22.5 - a run per push, the full scan every four hours ([990ad71](https://git.ole-hartwig.eu/pinup/pinup/commit/990ad71ea29c8536c94cc2200be24eb201726a4a))
* **npm:** npm loops only when a dependency peers on the pinned package ([b22c9a2](https://git.ole-hartwig.eu/pinup/pinup/commit/b22c9a2fb9f18cd2d85e4b4970677a23490186e4))
* pnpm's and yarn's release ages, what each tool does with a young pin ([98cd474](https://git.ole-hartwig.eu/pinup/pinup/commit/98cd474b9b8cd1e1c0fce6c4ceab41ed216c2195))

## [0.40.2](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.40.1...v0.40.2) (2026-09-24)

### :bug: Fixes

* **githubds:** keep what was read when GitHub caps a listing ([b236539](https://git.ole-hartwig.eu/pinup/pinup/commit/b2365397855a16ed033b549f02e39cd265cb508c))

## [0.40.1](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.40.0...v0.40.1) (2026-09-24)

### :bug: Fixes

* **publish:** arm automerge on the pushed head once the platform has seen it ([5b1086d](https://git.ole-hartwig.eu/pinup/pinup/commit/5b1086df0d8a428490db236749aa369eff24cf64))

## [0.40.0](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.39.0...v0.40.0) (2026-09-24)

### :sparkles: Features

* **npm:** a project's .npmrc release age is a floor under pinup's own ([ec50d16](https://git.ole-hartwig.eu/pinup/pinup/commit/ec50d16410e8722cc6f5dcab9eef49d2821c0764))

### :memo: Documentation

* pnpm, locks pinup cannot refresh, the allowlist's reach, autoclose, the .npmrc floor ([9565251](https://git.ole-hartwig.eu/pinup/pinup/commit/9565251afed33d8d1e7663fbb21b717132577beb))

## [0.39.0](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.38.0...v0.39.0) (2026-09-23)

### :sparkles: Features

* **npm:** read and refresh pnpm-lock.yaml ([71224bf](https://git.ole-hartwig.eu/pinup/pinup/commit/71224bf050ae1070f4202825a38b6b4bc38cd005))

### :bug: Fixes

* **planner,runner:** hold a bump its lock would fall behind, close what the config retired ([e4fa7fe](https://git.ole-hartwig.eu/pinup/pinup/commit/e4fa7fe6bf34addaaa25ca6ea2fbe8802dcf9965))

### :white_check_mark: Tests

* **whatif:** a test that plants its own tree does not need the ci-tools checkout ([1750a16](https://git.ole-hartwig.eu/pinup/pinup/commit/1750a16526d75d7d6051c918708f48b3a3ed53d6))

### :repeat: Continuous Integrations

* **images:** wait for the release's files, and move rolling tags only forward ([f4600ad](https://git.ole-hartwig.eu/pinup/pinup/commit/f4600adb546e0a4f5727c1d3b06c4fde01436180))

## [0.38.0](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.37.0...v0.38.0) (2026-09-23)

### :sparkles: Features

* **sandbox:** a package manager's cache belongs to one repository ([4db7c0f](https://git.ole-hartwig.eu/pinup/pinup/commit/4db7c0f2ae05c4d07b6975c825393c220595542f))

## [0.37.0](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.36.2...v0.37.0) (2026-09-23)

### :sparkles: Features

* **sandbox:** run every task where it cannot reach what the job holds ([20ad8bd](https://git.ole-hartwig.eu/pinup/pinup/commit/20ad8bd516ff50c0001c55b65bfb1f9ec3e6ce8b))

### :bug: Fixes

* **lint:** a package without a layer is outside the layering rule ([725890e](https://git.ole-hartwig.eu/pinup/pinup/commit/725890ed60a215a18b480b0c57e713dbb10b2ef6))

## [0.36.2](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.36.1...v0.36.2) (2026-09-23)

### :bug: Fixes

* **plugin:** keep platform credentials out of a task by value, not only by name ([e60b26e](https://git.ole-hartwig.eu/pinup/pinup/commit/e60b26e5438ed979a099073dfa6007099f1b3b76)) ([!10](https://git.ole-hartwig.eu/pinup/pinup/merge_requests/10))

## [0.36.1](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.36.0...v0.36.1) (2026-09-23)

### :bug: Fixes

* **gitlab:** stop believing a 2xx that armed nothing, and merge when green ([9a7518c](https://git.ole-hartwig.eu/pinup/pinup/commit/9a7518c34831bd264157f08e209ec591eb39c8d7))

### :memo: Documentation

* `.pinup.yaml` is the name the examples use, and the list is not a precedence ([d0830fa](https://git.ole-hartwig.eu/pinup/pinup/commit/d0830fa708cad1b0bdcd66968d2fe9976fc439e3))
* pinup's own configuration name in every example that is not about Renovate ([82a0002](https://git.ole-hartwig.eu/pinup/pinup/commit/82a0002dbe676a8d2d68784525877f629e92d9a1))
* the image example names pinup's own configuration file ([2aad16b](https://git.ole-hartwig.eu/pinup/pinup/commit/2aad16bac1c52122a9b63ccd87ef1ad826ebac3a))
* the image examples name a version that exists ([f48a2b9](https://git.ole-hartwig.eu/pinup/pinup/commit/f48a2b9078873aa4432b877d20b624bdeaeb8eb9))
* **readme:** the two new capabilities belong in the feature list ([84d816f](https://git.ole-hartwig.eu/pinup/pinup/commit/84d816f75c06f97125ebfbd4c3bdee57099ec0bb))
* the image has no entrypoint, so every example has to say `pinup` ([2a84177](https://git.ole-hartwig.eu/pinup/pinup/commit/2a84177a465b1dffce979061b49123d44aa57536))

## [0.36.0](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.35.0...v0.36.0) (2026-09-22)

### :sparkles: Features

* **dockerfile:** report a version pin that no datasource manages ([633749e](https://git.ole-hartwig.eu/pinup/pinup/commit/633749ee58629394db1afd7281df3e972dc1e548))
* **analyzer,planner:** name the images a chart places, and catch a re-pushed release ([c30f530](https://git.ole-hartwig.eu/pinup/pinup/commit/c30f53036978cb56965f395379d013a00a409719))

### :memo: Documentation

* a fence without a language, and a wrapped line that read as a list ([c58f0cc](https://git.ole-hartwig.eu/pinup/pinup/commit/c58f0cc121ad06e91db3fe9239fcb30f266624c7))

## [0.35.0](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.34.3...v0.35.0) (2026-09-22)

### :sparkles: Features

* **packaging:** pinup and pinup-toolchain as public container images ([b795dd1](https://git.ole-hartwig.eu/pinup/pinup/commit/b795dd1a7f8777dccac6f12cccdd4948c4ba4b0d))

### :bug: Fixes

* **datasource,httpx:** what a repository may contribute to a URL ([937cf29](https://git.ole-hartwig.eu/pinup/pinup/commit/937cf291d609d8c548f2054596f84a689ec875f9))

### :memo: Documentation

* a page for the container images, with the links and the reasons ([2424d08](https://git.ole-hartwig.eu/pinup/pinup/commit/2424d082596a7bb85aef6cd27224084cab02279a))

## [0.34.3](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.34.2...v0.34.3) (2026-09-22)

### :bug: Fixes

* **config,cmd:** allowedCommands is the runner's, never a repository's ([b51b2dc](https://git.ole-hartwig.eu/pinup/pinup/commit/b51b2dc9d11f81fb323844b2a82ebde3766e4051))

## [0.34.2](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.34.1...v0.34.2) (2026-09-22)

### :bug: Fixes

* **httpx:** bind the platform token to the path on the wire, per hop ([e280f76](https://git.ole-hartwig.eu/pinup/pinup/commit/e280f76c9886f4ce08bd6e6de0b31bfda660a9a0))

### :memo: Documentation

* **security:** say that the path binding is to the wire form, per hop ([2fd57f2](https://git.ole-hartwig.eu/pinup/pinup/commit/2fd57f2760064c171fe8333eba5fdd7b63b0bf26))

## [0.34.1](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.34.0...v0.34.1) (2026-09-22)

### :bug: Fixes

* **plugin,git:** a task cannot turn the checkout into an execution vector ([1f063cd](https://git.ole-hartwig.eu/pinup/pinup/commit/1f063cd1cc8817899abd650473125194323146a7))

## [0.34.0](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.33.1...v0.34.0) (2026-09-20)

### :sparkles: Features

* **advise:** plan/component-pinned-exact names includes pinned to a patch ([eaa6fc8](https://git.ole-hartwig.eu/pinup/pinup/commit/eaa6fc8d776f7bfb5b31fe14b3c322384dab7ec0))

### :repeat: Continuous Integrations

* components by rolling major, as every consumer should ([094f936](https://git.ole-hartwig.eu/pinup/pinup/commit/094f93608e5767b7c901c7db46300ebfd1bc5d29))

## [0.33.1](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.33.0...v0.33.1) (2026-09-18)

### :repeat: Chores

* **license:** relicense from MIT to Apache-2.0 ([70dd559](https://git.ole-hartwig.eu/pinup/pinup/commit/70dd5595723ac7c1d3cdf96932fc043a8078918b))

## [0.33.0](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.32.0...v0.33.0) (2026-09-18)

### :sparkles: Features

* **cli:** advise --skip leaves a check out of the report and the fixes ([dc8fbaa](https://git.ole-hartwig.eu/pinup/pinup/commit/dc8fbaa8e18ef6ae9322e22bb59405cfb816ec29))
* **cli:** pinup advise ([325bb45](https://git.ole-hartwig.eu/pinup/pinup/commit/325bb45c6292ec59a969e17f56a997e98451c873))
* **advise:** apply fixes byte for byte, behind a gate on the resolution ([20c5e5a](https://git.ole-hartwig.eu/pinup/pinup/commit/20c5e5a1036e90ab87ded4cc07496bd0c059fcd2))
* **advise:** a catalogue of findings over a resolved configuration ([5e1f938](https://git.ole-hartwig.eu/pinup/pinup/commit/5e1f9388499b554fa7254310a42de57c26450a2b))
* **jsonc:** byte-level set, remove and append by pointer ([e999dd8](https://git.ole-hartwig.eu/pinup/pinup/commit/e999dd8f12806167272373012f93e245ddbfe80b))

### :bug: Fixes

* **advise:** two findings the estate run showed to be noise ([5b5c740](https://git.ole-hartwig.eu/pinup/pinup/commit/5b5c7404848e6466e217399efcd2a2863263f8b3))

### :memo: Documentation

* **advise:** the command, its checks and task D.26 ([af0a0af](https://git.ole-hartwig.eu/pinup/pinup/commit/af0a0affdcf99f32e5dbee8709e9d9e22e051c61))

### :zap: Refactor

* **migrate:** the key support table moves to advise ([8d4c6e4](https://git.ole-hartwig.eu/pinup/pinup/commit/8d4c6e4f4cd7a618c6407504150efff34cfb6033))

### :repeat: Chores

* **advise:** drop an unused helper staticcheck named ([c2d5fd5](https://git.ole-hartwig.eu/pinup/pinup/commit/c2d5fd53940992004824aa5ec32a152d5d0212d9))
* **advise:** register the advise layer and export the helpers it needs ([ae824e1](https://git.ole-hartwig.eu/pinup/pinup/commit/ae824e18c9b9caf2751e61be7e85f0c7a172c3a6))

## [0.32.0](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.31.1...v0.32.0) (2026-09-18)

### :sparkles: Features

* **apk:** a series pin with a newer series in the index is reported ([c4fdd07](https://git.ole-hartwig.eu/pinup/pinup/commit/c4fdd075f77d439ed9b295489d22d82eced9d685))

### :bug: Fixes

* **planner:** a sibling series is reported only when it is newer ([6d1f9f4](https://git.ole-hartwig.eu/pinup/pinup/commit/6d1f9f46fb1572c98d8e4d8a31228c37e501d5b6))

## [0.31.1](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.31.0...v0.31.1) (2026-09-18)

### :bug: Fixes

* **preset:** an inert preset the library reaches itself does not warn ([23e1325](https://git.ole-hartwig.eu/pinup/pinup/commit/23e13259bb35d9f609c72d511704b14b1072090e))

### :repeat: Continuous Integrations

* the image tags on variables of their own, so the annotations name a dependency ([65f5bda](https://git.ole-hartwig.eu/pinup/pinup/commit/65f5bdafeda09b8093dc08730fca15f6b9bb744d))
* **deps:** update ci components ([15db6e1](https://git.ole-hartwig.eu/pinup/pinup/commit/15db6e15915eafa199a0f5bc06f0d33f55ba6676))

## [0.31.0](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.30.1...v0.31.0) (2026-09-18)

### :sparkles: Features

* **config:** the runner's file may be YAML ([4657ab9](https://git.ole-hartwig.eu/pinup/pinup/commit/4657ab9acb2f83c3f186750781c91cd227578386))
* **migrate:** resolve a file against the runner, rename its extends, drop the schema ([e4c5c5f](https://git.ole-hartwig.eu/pinup/pinup/commit/e4c5c5f6c8e589cb6abf96f8d5c5bb3a4c868701))
* **dashboard:** the issue's title comes from the configuration ([c6e2b93](https://git.ole-hartwig.eu/pinup/pinup/commit/c6e2b93769bce0458eeed81001bbb910dcd825b0))
* **publish:** the label and the commit body come from the configuration ([fb8ca3e](https://git.ole-hartwig.eu/pinup/pinup/commit/fb8ca3e5ac36e738c6f09e423bbd070eb257ac16))
* **publish:** the branch prefix comes from the configuration, with adoption across a rename ([efb16dd](https://git.ole-hartwig.eu/pinup/pinup/commit/efb16dd7f2c7515cb9dfcc427ae1eb72d0d66631))

## [0.30.1](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.30.0...v0.30.1) (2026-09-17)

### :fast_forward: Performance

* **publish:** read a branch's request history once ([9c8937e](https://git.ole-hartwig.eu/pinup/pinup/commit/9c8937e526d2a042e20102932c8f00fe14fdf314))

## [0.30.0](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.29.1...v0.30.0) (2026-09-17)

### :sparkles: Features

* **publish:** a request a person closed is not reopened ([f6d5c26](https://git.ole-hartwig.eu/pinup/pinup/commit/f6d5c266320c6ab578ae1bd3600e6ff905ad2d3d))

### :repeat: Continuous Integrations

* **deps:** update ci components ([9c655e1](https://git.ole-hartwig.eu/pinup/pinup/commit/9c655e1ff76d2a98b962bce6c6b0b8a8473f77fd))

## [0.29.1](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.29.0...v0.29.1) (2026-09-17)

### :repeat: Chores

* **repo-templates:** sync ([b313175](https://git.ole-hartwig.eu/pinup/pinup/commit/b313175345273467ce43286e29b462db4052d039))

## [0.29.0](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.28.0...v0.29.0) (2026-09-17)

### :sparkles: Features

* **plan:** a branch with an open request is kept current outside its schedule ([bf2d7dd](https://git.ole-hartwig.eu/pinup/pinup/commit/bf2d7ddcb4e6b834bc315de3270022a42be41986))

## [0.28.0](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.27.2...v0.28.0) (2026-09-17)

### :sparkles: Features

* **extract:** an annotation no dependency claims is a warning ([3ac7515](https://git.ole-hartwig.eu/pinup/pinup/commit/3ac7515e725de896abfa8c00afa4a2f5bf03ade4))

## [0.27.2](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.27.1...v0.27.2) (2026-09-16)

### :bug: Fixes

* **report:** the fast lane finds consumers of a project's nested registry repositories ([ac5fad2](https://git.ole-hartwig.eu/pinup/pinup/commit/ac5fad2f2869c3e1d1c1b09ffaff6278c44c9962))

### :repeat: Continuous Integrations

* the bot user is pinup-bot ([53f025a](https://git.ole-hartwig.eu/pinup/pinup/commit/53f025a80821733005356c876c1ad659bb172ac8))

## [0.27.1](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.27.0...v0.27.1) (2026-09-16)

### :memo: Documentation

* link the documentation pages on ole-hartwig.eu ([2317e21](https://git.ole-hartwig.eu/pinup/pinup/commit/2317e21f6a07aadaca23e5bdead2125e7d22dd13))

### :repeat: Chores

* **mirror:** the architecture notes and the specification stay with the development repository ([aafe7ae](https://git.ole-hartwig.eu/pinup/pinup/commit/aafe7aefdf923a201340960b567ad4e598043470))

## [0.27.0](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.26.0...v0.27.0) (2026-09-16)

### :sparkles: Features

* **runner:** a request whose update no longer exists is autoclosed ([7fd6231](https://git.ole-hartwig.eu/pinup/pinup/commit/7fd6231f28964b1246972074b499f1f215826c61))
* **classify:** the effective label - a helm-chart analyzer, matchEffective, trustEffective ([8e82e4a](https://git.ole-hartwig.eu/pinup/pinup/commit/8e82e4a1a47d3bff44d7547bbe07d460a78f7645))

### :bug: Fixes

* **analyzer:** lowercase the Chart.yaml parse error (staticcheck ST1005) ([708d9f8](https://git.ole-hartwig.eu/pinup/pinup/commit/708d9f89f64bb72f9ae2b587bd7b24d672bc6f61))

### :memo: Documentation

* **examples:** pin the actions to commits, give the chart rule its own release age ([a263343](https://git.ole-hartwig.eu/pinup/pinup/commit/a2633433f31fb5be849ad43be3d0db8f29108f01))
* **readme:** a quickstart, the road from Renovate, and example configurations ([31b9fda](https://git.ole-hartwig.eu/pinup/pinup/commit/31b9fdaa98dc3d025eb3a71ae2df175af42f0a0b))
* satisfy markdownlint (fence language, escaped pipe, list spacing) ([9e14585](https://git.ole-hartwig.eu/pinup/pinup/commit/9e14585552659c640da4cc2d76d65eac37b593da))
* a documentation set for people who run pinup ([c3e72ac](https://git.ole-hartwig.eu/pinup/pinup/commit/c3e72ac99dac71896935006add623a210f46671d))

### :barber: Styles

* gofmt ([74a5dbd](https://git.ole-hartwig.eu/pinup/pinup/commit/74a5dbd8127c6892e989e10f1f0b0adde9ac779d))

## [0.26.0](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.25.1...v0.26.0) (2026-09-16)

### :sparkles: Features

* **platform:** GitHub - pull requests, dashboard issue, auto-merge (D.24) ([0cf7a17](https://git.ole-hartwig.eu/pinup/pinup/commit/0cf7a17e75779f83333fc4715b5d14caacbb2650))

### :memo: Documentation

* the platform is an interface, GitLab is the proven implementation ([27986c0](https://git.ole-hartwig.eu/pinup/pinup/commit/27986c0bd7fc58893db75405d84529580711f43e))

## [0.25.1](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.25.0...v0.25.1) (2026-09-16)

### :bug: Fixes

* **dashboard:** a lock found current is not listed as held ([c4fc231](https://git.ole-hartwig.eu/pinup/pinup/commit/c4fc231f41305c594027933967b9fc192c8c71d5))

### :repeat: Continuous Integrations

* the public mirror rewrites the names that must not leave the instance ([185fb11](https://git.ole-hartwig.eu/pinup/pinup/commit/185fb119388dc3925b197ef43ececf298ae93097))
* the bot token starts the tag pipeline, so a failed one is taken back ([adb0acc](https://git.ole-hartwig.eu/pinup/pinup/commit/adb0acc64f8366ab1acad34320f519e88fc4622d))

## [0.25.0](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.24.3...v0.25.0) (2026-09-16)

### :sparkles: Features

* **config:** the runner's old project name stays an alias of its file ([1d91243](https://git.ole-hartwig.eu/pinup/pinup/commit/1d91243d767d4608c70cff2bcd4ee0388ab18f8e))

## [0.24.3](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.24.2...v0.24.3) (2026-09-16)

### :bug: Fixes

* **plan:** a maintenance branch without a refresh, and a failed publish, say so on the branch ([b6d8ee8](https://git.ole-hartwig.eu/pinup/pinup/commit/b6d8ee8c775a09585d1c3ff31f1042a31f3203eb))

## [0.24.2](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.24.1...v0.24.2) (2026-09-16)

### :bug: Fixes

* **plan:** a lock maintenance update asks no manager for an edit ([e88a75b](https://git.ole-hartwig.eu/pinup/pinup/commit/e88a75bffef91957b2608bee9f9709c257dbe201))
* **runner:** a lock refresh that changes nothing holds its branch with the reason ([7803456](https://git.ole-hartwig.eu/pinup/pinup/commit/7803456c0974bbe89e9171248dde7ff4db3f42dd))

## [0.24.1](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.24.0...v0.24.1) (2026-09-15)

### :bug: Fixes

* **packagist:** a metadata document in the provider format is read ([09ec106](https://git.ole-hartwig.eu/pinup/pinup/commit/09ec1061a450f6e59b85b18c28f30929abaccb46))

### :repeat: Continuous Integrations

* the fast lane starts after the binaries are uploaded ([da43818](https://git.ole-hartwig.eu/pinup/pinup/commit/da43818c11a5b7ab6daec20cb4919e9745e09ca3))

## [0.24.0](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.23.3...v0.24.0) (2026-09-15)

### :sparkles: Features

* **datasource:** node-version and pypi, with a pep440 versioning ([9451a8e](https://git.ole-hartwig.eu/pinup/pinup/commit/9451a8ee619b7b6bb052c7c46c6af6c8db8fc9a4))
* **terraform:** a provider bump moves .terraform.lock.hcl with it ([17acc1b](https://git.ole-hartwig.eu/pinup/pinup/commit/17acc1bf628451c6762386e34e21a5c263e71ad0))

### :bug: Fixes

* **terraform:** bound a provider zip entry by its header's size ([148b8ff](https://git.ole-hartwig.eu/pinup/pinup/commit/148b8ff10efdc66887414402937d4126fe20eaff))

### :white_check_mark: Tests

* **golden:** pyver on the public fixture root too ([344c4f3](https://git.ole-hartwig.eu/pinup/pinup/commit/344c4f3de394a3ab0821d5cfa5b237e11953c87f))

## [0.23.3](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.23.2...v0.23.3) (2026-09-15)

### :bug: Fixes

* **planner:** the digest of a newer tag is asked for as the file spells it ([cf5a249](https://git.ole-hartwig.eu/pinup/pinup/commit/cf5a249e4a740c0c8442dd819568f89f900a462a))

### :repeat: Continuous Integrations

* a release starts pinup/runner's fast lane ([fd6cec2](https://git.ole-hartwig.eu/pinup/pinup/commit/fd6cec246db3055a75673e56856eae6b87aafb9f))

## [0.23.2](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.23.1...v0.23.2) (2026-09-15)

### :bug: Fixes

* **runner:** a branch held by a limit says so on the branch, as the comparator reads it ([aff1c6b](https://git.ole-hartwig.eu/pinup/pinup/commit/aff1c6b97997bfa1931f0a964a751e30d8d18686))

### :white_check_mark: Tests

* a synthetic vendor in the manager-10 examples ([9bc6958](https://git.ole-hartwig.eu/pinup/pinup/commit/9bc69588f3b1186eb638f94dd8a6749370eb5c91))

## [0.23.1](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.23.0...v0.23.1) (2026-09-15)

### :bug: Fixes

* **net:** IPv6 first, a name on every request, and the composer metadata-url resolved as Composer does ([400ad9f](https://git.ole-hartwig.eu/pinup/pinup/commit/400ad9faf53f22218574ad169b9528d1ef4f7fc1))

## [0.23.0](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.22.0...v0.23.0) (2026-09-15)

### :sparkles: Features

* **release:** the assets on GitHub are the signed ones from here ([7325148](https://git.ole-hartwig.eu/pinup/pinup/commit/7325148d904e417faa5f9e3bd5ddc8338e3b2a6a))

## [0.22.0](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.21.1...v0.22.0) (2026-09-15)

### :sparkles: Features

* **npm:** a workspace member reads its versions off the root lock, and a bump refreshes that lock where it is ([8c29360](https://git.ole-hartwig.eu/pinup/pinup/commit/8c29360b5aa1b816eafe3c00485787d5099c0783))

### :bug: Fixes

* **npmds:** a version whose deprecation was revoked carries deprecated: false, and the packument still decodes ([2d927de](https://git.ole-hartwig.eu/pinup/pinup/commit/2d927de6bb41625b37350295aacebfaab7976d87))

### :white_check_mark: Tests

* **fixtures:** the estate configuration as of renovate-runner!341 ([3011570](https://git.ole-hartwig.eu/pinup/pinup/commit/3011570d7fac1a005df986042313b7e108331932))

### :repeat: Continuous Integrations

* **deps:** update ci components ([0280a12](https://git.ole-hartwig.eu/pinup/pinup/commit/0280a1208a734bb4e3b7719607d6d1b13c4926d2))
* extension-clean-export 1.4.1 - the mirror exports its token ([9e419f1](https://git.ole-hartwig.eu/pinup/pinup/commit/9e419f1b0abb43315a8dfd731283d8fcd00c8452))
* the mirror from extension-clean-export/github-mirror, not a copy of the job ([fb04057](https://git.ole-hartwig.eu/pinup/pinup/commit/fb0405798499f81cbaa933ce9ba665a089746fcb))

## [0.21.1](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.21.0...v0.21.1) (2026-09-14)

### :bug: Fixes

* **planner:** a pin the pipeline file carries for the product stays a chore, and releases ([ff0e9e7](https://git.ole-hartwig.eu/pinup/pinup/commit/ff0e9e7df31a402188462f077d5e307c1b01577a))

## [0.21.0](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.20.0...v0.21.0) (2026-09-14)

### :sparkles: Features

* **gods:** a module hosted on the platform's own instance is served from its project's tags ([b69d579](https://git.ole-hartwig.eu/pinup/pinup/commit/b69d579c268169a6403607f32c804439ac5ed7ed))

### :bug: Fixes

* **index:** the partitions' indexes are read merged, and a narrowed run records nothing ([a50317a](https://git.ole-hartwig.eu/pinup/pinup/commit/a50317aa01bcbdd97601dfe901d18a713eadc9b1))

## [0.20.0](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.19.0...v0.20.0) (2026-09-14)

### :sparkles: Features

* **plugin:** a task's toolchain may fetch first-party modules with a .netrc the runner composes ([1f19a36](https://git.ole-hartwig.eu/pinup/pinup/commit/1f19a3607b2a459bb4fe63b1eaddc16e62afd6d2))

## [0.19.0](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.18.0...v0.19.0) (2026-09-14)

### :sparkles: Features

* **planner:** the pipeline files of every platform count for the ci commit type ([0acaa60](https://git.ole-hartwig.eu/pinup/pinup/commit/0acaa6003dcb50ff0b7d317656b30fc6f7facbe9))

### :bug: Fixes

* **advisories:** a dependency without a versioning of its own is asked under its datasource's default ([9c0b795](https://git.ole-hartwig.eu/pinup/pinup/commit/9c0b795e4801e1b5a292c959950acdcad7586b25))
* **runner:** the commit type is decided again on what the branch actually commits ([2d309db](https://git.ole-hartwig.eu/pinup/pinup/commit/2d309dba3afd6a05ac1c4c5392796283a2f88f46))

### :barber: Styles

* **planner:** gofmt ([3ceee85](https://git.ole-hartwig.eu/pinup/pinup/commit/3ceee85011b54e6a79e4cf5f46ae47fe0e92b3b5))

## [0.18.0](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.17.0...v0.18.0) (2026-09-14)

### :sparkles: Features

* **planner:** a branch that touches pipeline files alone is a ci commit ([d9c45cb](https://git.ole-hartwig.eu/pinup/pinup/commit/d9c45cb4ae7cfcb6eccffa075f8288c715b75690))

## [0.17.0](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.16.2...v0.17.0) (2026-09-14)

### :sparkles: Features

* **run:** --package narrows a run to one external package with a fresh lookup ([1dc3c96](https://git.ole-hartwig.eu/pinup/pinup/commit/1dc3c965a854cd92c578297a32a77e19ba79e967))
* **cmd:** pinup advisories asks OSV about the index's dependencies, no clone ([f6a2adf](https://git.ole-hartwig.eu/pinup/pinup/commit/f6a2adf6034f62f44076954ccf34c71061ab9386))
* **report:** the consumer index carries each repository's dependency versions ([8f1fffb](https://git.ole-hartwig.eu/pinup/pinup/commit/8f1fffb0689b384e6103cae2a452f9f8424c3c5a))

### :bug: Fixes

* **extract:** a new tag that resolves to the pinned digest moves the tag alone ([d223b7b](https://git.ole-hartwig.eu/pinup/pinup/commit/d223b7b795db01aa8baf68e5959a2a3974fa8daf))
* **gitlab:** a merge the bot may not arm is reported on the request, not a failed create ([cbc85f2](https://git.ole-hartwig.eu/pinup/pinup/commit/cbc85f2696ce2fd82a936a4bab8a7815b2458c6e))

### :memo: Documentation

* **tasks:** blank lines under the D.22 headings ([c6e8cf4](https://git.ole-hartwig.eu/pinup/pinup/commit/c6e8cf4f47b932c7e6c0f99c57452fb4e08da91d))
* **plan:** event-driven runs - the advisory watch first, then the push trigger, then the cadence ([1e71480](https://git.ole-hartwig.eu/pinup/pinup/commit/1e714808719e826a4623f6c117fe610a737007ab))

### :white_check_mark: Tests

* **plugin:** the runner's allowlist admits wolfi-packages' tasks, as the cutover's joint test asks ([7a02369](https://git.ole-hartwig.eu/pinup/pinup/commit/7a02369438a5fe4afbffa4a85897d3e3613132d5))

## [0.16.2](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.16.1...v0.16.2) (2026-09-14)

### :bug: Fixes

* **dockerfile:** a digest-only image reference is a digest pin, not a skip ([10f0c87](https://git.ole-hartwig.eu/pinup/pinup/commit/10f0c87dbcab1a1cf0ca8ba366ed6b88e378777f))

## [0.16.1](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.16.0...v0.16.1) (2026-09-14)

### :bug: Fixes

* **preset:** the preset library is pinup's own, not Renovate's data ([2686869](https://git.ole-hartwig.eu/pinup/pinup/commit/2686869f92de93145335685b9e39b82f0657ab03))

### :repeat: Continuous Integrations

* the public mirror and the GitHub release assets, as yasrt does them ([bb9aa84](https://git.ole-hartwig.eu/pinup/pinup/commit/bb9aa847b5609ed1964f25d823ec5b66c6b9846a))
* release-tools/yasrt@2 ([7f5a3a7](https://git.ole-hartwig.eu/pinup/pinup/commit/7f5a3a7f43a4f41647cd75bac2df052ca19829b1))

### :repeat: Chores

* **lint:** drop the helpers the preset test rewrite left unused ([2175c76](https://git.ole-hartwig.eu/pinup/pinup/commit/2175c76a4adc4257356ac8f824267be1ed08bab1))

## [0.16.0](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.15.0...v0.16.0) (2026-09-14)

### :sparkles: Features

* **cmd:** the runner project and the apk views come from the environment ([456771f](https://git.ole-hartwig.eu/pinup/pinup/commit/456771faebb83ccfe009dc713a48ad632d207c80))

### :white_check_mark: Tests

* a public fixture root of the estate's shape, and what it found ([cdcb0a1](https://git.ole-hartwig.eu/pinup/pinup/commit/cdcb0a1e78c4d19d8eee9fbfde76f95cfd012019))
* fixtures split into the shared Renovate captures and the estate's own ([b0a954f](https://git.ole-hartwig.eu/pinup/pinup/commit/b0a954f1dfaa398b3a830b92892a7937126f02dc))

### :repeat: Chores

* **lint:** the fixture Deployment declares its security context ([90af4c5](https://git.ole-hartwig.eu/pinup/pinup/commit/90af4c55fa1acc77d62ceb0ece015e2df55af03a))
* **lint:** the fixture Containerfiles pass hadolint ([949cea9](https://git.ole-hartwig.eu/pinup/pinup/commit/949cea978ae1bf4c51ddb912b008957ecc7667cc))

## [0.15.0](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.14.4...v0.15.0) (2026-09-14)

### :sparkles: Features

* **runner:** automerge is withheld for a reverted change, not for a shared title ([5e32af4](https://git.ole-hartwig.eu/pinup/pinup/commit/5e32af4dd846a4cb6489a5026d2b2cae1a1469b3))

## [0.14.4](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.14.3...v0.14.4) (2026-09-14)

### :bug: Fixes

* **regexm:** a match that bound a digest moves it ([6fd1feb](https://git.ole-hartwig.eu/pinup/pinup/commit/6fd1febf0f4838941bf18a1b5a03758cbae42b97))
* **composer:** a tilde inside its major keeps the target's components ([e9851bc](https://git.ole-hartwig.eu/pinup/pinup/commit/e9851bca7116924e9b7a5a1490d6c5a22265e25b))

## [0.14.3](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.14.2...v0.14.3) (2026-09-13)

### :bug: Fixes

* **ci:** cilint says which kind of pipeline it checked ([d52c598](https://git.ole-hartwig.eu/pinup/pinup/commit/d52c598721307159b07c3f408b15a2cf2732daa4))

### :repeat: Continuous Integrations

* the expected jobs follow the yasrt release - release:links on the tag, version and release on main ([599b77d](https://git.ole-hartwig.eu/pinup/pinup/commit/599b77d090d3aeefe19ca26d11bc5d121103156a))

## [0.14.2](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.14.1...v0.14.2) (2026-09-13)

### :bug: Fixes

* **runner:** a merge request whose branch GitLab cannot see yet is retried for a minute ([36cf3b0](https://git.ole-hartwig.eu/pinup/pinup/commit/36cf3b03698fa60bbf49b583f18640659931070f))

### :memo: Documentation

* **tasks:** D.21 - which fixtures are Renovate's behaviour and which are the estate's ([116bde9](https://git.ole-hartwig.eu/pinup/pinup/commit/116bde934218715326914925b1964358b57d745d))

## [0.14.1](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.14.0...v0.14.1) (2026-09-13)

### :bug: Fixes

* **ci:** the orphaned release:semver override made the pipeline invalid ([73c231b](https://git.ole-hartwig.eu/pinup/pinup/commit/73c231b0e096f59bb763a3881df7b954d0ce4906))

### :repeat: Continuous Integrations

* release with yasrt, the tag pipeline kept ([a8c4ac4](https://git.ole-hartwig.eu/pinup/pinup/commit/a8c4ac4e4efd37312d54f79561db5f5b27b68a33))

## [0.14.0](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.13.0...v0.14.0) (2026-09-13)

### :sparkles: Features

* **run:** --released takes --autodiscover as a filter on its consumers ([61ce819](https://git.ole-hartwig.eu/pinup/pinup/commit/61ce81932d12e32c491d3f11dcce1b502b8ac9f6))

### :bug: Fixes

* **ci:** the release job reads its token from the project's variable ([bbbca9e](https://git.ole-hartwig.eu/pinup/pinup/commit/bbbca9e32da362aadb1c5cf46fe55f9882f9e0fb))

### :memo: Documentation

* **tasks:** D.21 - publication on GitHub, what is done and what remains ([1912fa7](https://git.ole-hartwig.eu/pinup/pinup/commit/1912fa7f68997941aea8dbd84d9eeba290dc1db3))
* what a public repository carries - README, CONTRIBUTING, SECURITY, code of conduct, REUSE, security.txt, templates ([d487a7c](https://git.ole-hartwig.eu/pinup/pinup/commit/d487a7c4e1133a936c8a0085b0c45d862ddb9d43))

### :zap: Refactor

* module path github.com/ohartwig/pinup ([36ad44a](https://git.ole-hartwig.eu/pinup/pinup/commit/36ad44a5cf9f88b3fc800fa5074d410c01f39f54))

## [0.13.0](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.12.6...v0.13.0) (2026-09-13)

### :sparkles: Features

* **token:** rotate into several scopes, and further tokens of the account alongside ([c6d3117](https://git.ole-hartwig.eu/pinup/pinup/commit/c6d311726ed1a5a138ad429a348f4c4abe78ad78))

## [0.12.6](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.12.5...v0.12.6) (2026-09-13)

### :bug: Fixes

* **runner:** an empty repository has nothing to return to ([842824b](https://git.ole-hartwig.eu/pinup/pinup/commit/842824b6b95c040d8d14fb418582b455874dc9bd))

## [0.12.5](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.12.4...v0.12.5) (2026-09-13)

### :repeat: Chores

* **deps:** update ci components ([0d94de3](https://git.ole-hartwig.eu/pinup/pinup/commit/0d94de38919dbbf87aff7cee868d5040cf123ed4))

## [0.12.4](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.12.3...v0.12.4) (2026-09-13)

### :bug: Fixes

* a task's output and git's stderr are bounded in memory ([e84a7a6](https://git.ole-hartwig.eu/pinup/pinup/commit/e84a7a67bf1831f83735eff54e50ad7d9b7b1391))
* **httpx:** a body limit and a per-attempt timeout ([9ea6ae6](https://git.ole-hartwig.eu/pinup/pinup/commit/9ea6ae6a319189651f55749c9224f6fe9da50313))
* **model:** a dependency key names the manager and the locus; a plan refuses duplicate updates ([09c6291](https://git.ole-hartwig.eu/pinup/pinup/commit/09c6291310576d9bf07c4ab2abb422e9e4449faa))
* **plugin:** allowedCommands patterns are anchored whatever their author wrote ([f19ec68](https://git.ole-hartwig.eu/pinup/pinup/commit/f19ec68ca7d7cbe5b4ee41222d9ccc8a4b300331))
* **security:** a credential header never follows a redirect off its host ([1fe9877](https://git.ole-hartwig.eu/pinup/pinup/commit/1fe9877d94fb12a0846a636b6e413d5d076689ad))
* **security:** askpass answers only a prompt for the instance ([872cd11](https://git.ole-hartwig.eu/pinup/pinup/commit/872cd11c19a774777cfee076b3debf59bec9b48a))
* **security:** git ls-remote takes an http(s) URL after --, in its own directory and environment ([7deb5c5](https://git.ole-hartwig.eu/pinup/pinup/commit/7deb5c5bce4c160dfd2ededb10c062a49f49951d))
* **security:** sanitise foreign text in descriptions; tasks get a scratch HOME ([f12b5dd](https://git.ole-hartwig.eu/pinup/pinup/commit/f12b5dd072b18945eb748767b069c79a59dcee2b)), closes [#123](https://git.ole-hartwig.eu/pinup/pinup/issues/123) [#47](https://git.ole-hartwig.eu/pinup/pinup/issues/47)
* **security:** the dashboard is the issue the bot itself wrote ([ef0c3e9](https://git.ole-hartwig.eu/pinup/pinup/commit/ef0c3e9259c6bb477bc833c9b352220546749556))
* **security:** the platform token reaches only pinup's own API paths; the registry exchange is bound to the estate's registry ([79c5b6a](https://git.ole-hartwig.eu/pinup/pinup/commit/79c5b6a18b52c2ad50c1c23b33d18af1de10e806))

### :memo: Documentation

* **reviews:** code review and security review at 62016fe ([1861aeb](https://git.ole-hartwig.eu/pinup/pinup/commit/1861aeb9ba038ebd00ec01c964a8a384b63323dd))
* **reviews:** status of every finding ([afe5c4b](https://git.ole-hartwig.eu/pinup/pinup/commit/afe5c4b1e7bb03e87ab048806975a9d935aef1df))
* **tasks:** D.4 delivered - the first live self-update and what it found ([62016fe](https://git.ole-hartwig.eu/pinup/pinup/commit/62016fe0e9d169f39b26b25093a270ffc6201206))
* the release chain and its three facts; D.4's token wording ([860ea0d](https://git.ole-hartwig.eu/pinup/pinup/commit/860ea0dc2206e463fe05a5385c82c7393747c5f0))

### :zap: Refactor

* **cmd:** one HTTP client per run, output per project, no swallowed cache errors ([5154ee8](https://git.ole-hartwig.eu/pinup/pinup/commit/5154ee8c09f9fa3441b2ca51d33346001fd540da))
* **cmd:** whatif is a run state with one method per stage ([ea335da](https://git.ole-hartwig.eu/pinup/pinup/commit/ea335da7cf873a2ef0bba313fd768f39c41f6307))
* **planner:** planOne becomes a planning state with one method per decision ([f7930bd](https://git.ole-hartwig.eu/pinup/pinup/commit/f7930bd8fe6534ba0a1c61b3d2d5fe0e66f8da92))
* the dashboard, the project run and the comparator in pieces ([5112361](https://git.ole-hartwig.eu/pinup/pinup/commit/51123617e54f9ab3c8d2f9c201f91fa38f41fd0c))

### :white_check_mark: Tests

* **cmd:** migrate's support table must know every key the code reads ([46331a2](https://git.ole-hartwig.eu/pinup/pinup/commit/46331a27cf804ed9ea50317c55d3fbd00762925c))
* **cmd:** the live path end to end without a network; the checkout returns to where it started ([e282a1d](https://git.ole-hartwig.eu/pinup/pinup/commit/e282a1d64dba9f14d1b58a555bc7ae9e0673e2ca))

### :repeat: Chores

* review items C4-C6, C9 - rune-safe truncation, getenv for the GitHub token, staticcheck clean and in CI ([47ebf7b](https://git.ole-hartwig.eu/pinup/pinup/commit/47ebf7bc1b67826231602a9a0836439c07551434))

## [0.12.3](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.12.2...v0.12.3) (2026-09-13)

### :bug: Fixes

* **gitlab:** a 409 on the merge call after a rebase push is "not yet" ([68fd081](https://git.ole-hartwig.eu/pinup/pinup/commit/68fd0817a7d1f48bdbdb45d03ca4270b808bc1a2))

## [0.12.2](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.12.1...v0.12.2) (2026-09-13)

### :bug: Fixes

* **changelog:** read pages until the span is covered; one row per dependency ([bf2aed3](https://git.ole-hartwig.eu/pinup/pinup/commit/bf2aed3f505e61aace0f7737a14b39d9b7780114))
* **report:** the dashboard lists each update value once per dependency ([43f8311](https://git.ole-hartwig.eu/pinup/pinup/commit/43f83110fd26bed91d7bca469ce6674c0484aa43)), closes [pinup/pinup#1](https://git.ole-hartwig.eu/pinup/pinup/issues/1)

### :repeat: Continuous Integrations

* allow the bot's GPG key for commit-signing verification ([3bb893b](https://git.ole-hartwig.eu/pinup/pinup/commit/3bb893b2de3277325a006c3be48c5904a424bd1f))

## [0.12.1](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.12.0...v0.12.1) (2026-09-13)

### :bug: Fixes

* **cache:** open makes the cache directory ([ac144f9](https://git.ole-hartwig.eu/pinup/pinup/commit/ac144f94c60385912f90288e84ddc9705eba111f))

## [0.12.0](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.11.0...v0.12.0) (2026-09-13)

### :sparkles: Features

* **runner:** release notes and prBodyNotes in the merge request description ([a6b0587](https://git.ole-hartwig.eu/pinup/pinup/commit/a6b05870fef8861f97bc38370f39c9198ad024df))

### :repeat: Continuous Integrations

* the scheduled self-update survives a push to main ([c0f5564](https://git.ole-hartwig.eu/pinup/pinup/commit/c0f55649ffc2e44bdbe2dc88c700f34d6624afc5))

## [0.11.0](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.10.0...v0.11.0) (2026-09-13)

### :sparkles: Features

* **planner:** internalChecksFilter - the newest release that is old enough ([67b51f5](https://git.ole-hartwig.eu/pinup/pinup/commit/67b51f599950b29976e4dcf672376826d3642feb))

## [0.10.0](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.9.0...v0.10.0) (2026-09-13)

### :sparkles: Features

* **notify:** the estate overview - every dependency, every version in use, where ([e4bfe66](https://git.ole-hartwig.eu/pinup/pinup/commit/e4bfe666a3c77b014557b424ea3b8fedeecd82d2))
* **npm:** yarn.lock is a lock too - read, refreshed, maintained ([32a1360](https://git.ole-hartwig.eu/pinup/pinup/commit/32a1360abc60fe85c7416c930cf263e6364d02b4))

## [0.9.0](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.8.1...v0.9.0) (2026-09-13)

### :sparkles: Features

* **dashboard:** one issue per repository with the boxes people know ([c5aaa93](https://git.ole-hartwig.eu/pinup/pinup/commit/c5aaa93b6b7ab329700c690f575bfeae5781da1c))

## [0.8.1](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.8.0...v0.8.1) (2026-09-13)

### :bug: Fixes

* **migrate:** the classification says what is built today ([08e7ca1](https://git.ole-hartwig.eu/pinup/pinup/commit/08e7ca1217b8c2ee8a3d29409bb9edaf06493c24))

## [0.8.0](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.7.2...v0.8.0) (2026-09-13)

### :sparkles: Features

* **cli:** --dir as an alias for --repo, the spelling yasrt uses ([4786cf2](https://git.ole-hartwig.eu/pinup/pinup/commit/4786cf244eddb11106866406915d1e1f6b58b70c))
* **migrate:** --to yaml rewrites a configuration with its descriptions as comments ([d4e15a5](https://git.ole-hartwig.eu/pinup/pinup/commit/d4e15a5d84342320b491550ffcd928ddb706fd2f))
* **shadow:** a branch Renovate had merged in the last day is a match ([0518df0](https://git.ole-hartwig.eu/pinup/pinup/commit/0518df09b1e7512ad901e54a0dc1832a7cc1b8a0))

### :memo: Documentation

* **tasks:** D.16 - the name in production, after cutover step 10 ([c1ce58a](https://git.ole-hartwig.eu/pinup/pinup/commit/c1ce58a564cb1ba32a9e4f6e6ac8b69004914f25))

## [0.7.2](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.7.1...v0.7.2) (2026-09-12)

### :bug: Fixes

* **planner:** a range no release satisfies is not pinned; the node versioning is ([8d30868](https://git.ole-hartwig.eu/pinup/pinup/commit/8d30868aee6f31c03231d17444b024a482a1a2b9))

## [0.7.1](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.7.0...v0.7.1) (2026-09-12)

### :bug: Fixes

* **planner:** no pins under the node versioning; a member's window holds its group ([2818412](https://git.ole-hartwig.eu/pinup/pinup/commit/281841221a7239ea745c27c05df301f7cc1e473b))

## [0.7.0](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.6.3...v0.7.0) (2026-09-12)

### :sparkles: Features

* **shadow:** a stale Renovate merge request can be triaged ([8724d24](https://git.ole-hartwig.eu/pinup/pinup/commit/8724d24ffec266daf14233ed0198cf77f73b33a9))

### :memo: Documentation

* **tasks:** D.13 rehearsed green, D.15 delivered ([bc0fb6e](https://git.ole-hartwig.eu/pinup/pinup/commit/bc0fb6e5ae3858c69491d92c66f6b3428ec92c34))
* **tasks:** raise-epoch was already allowed upstream ([02876f6](https://git.ole-hartwig.eu/pinup/pinup/commit/02876f61e9713bba631b955cd00b25b9e9ecd14b))
* **tasks:** the first green shadow verdict ([7f1e92f](https://git.ole-hartwig.eu/pinup/pinup/commit/7f1e92fa7517e40699e54a96173a69bc6db796b5))
* **tasks:** the golang image carries git; nothing skips in CI ([e483c2e](https://git.ole-hartwig.eu/pinup/pinup/commit/e483c2e8006ed7449b91c54e92573563978616c9))

### :repeat: Continuous Integrations

* update:pinup runs on the toolchain image with the built binary ([6548842](https://git.ole-hartwig.eu/pinup/pinup/commit/654884280e4f3eb89a8e5a779804299fd7b2c1fb))

## [0.6.3](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.6.2...v0.6.3) (2026-09-12)

### :bug: Fixes

* **planner:** update-lockfile without a lock moves nothing; config-less repositories ignore node_modules ([71825ba](https://git.ole-hartwig.eu/pinup/pinup/commit/71825ba5008586425fbd6f6e64b2dbebcdcfd169))

## [0.6.2](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.6.1...v0.6.2) (2026-09-12)

### :bug: Fixes

* **advisories:** an OR of ranges is not asked; composer grows one by a major line ([c345098](https://git.ole-hartwig.eu/pinup/pinup/commit/c3450989c37c986c6d1dc17fe049d4c21f1381c6))

### :memo: Documentation

* **tasks:** P1e.9 measurement and the prepared toolchain image ([aad16d7](https://git.ole-hartwig.eu/pinup/pinup/commit/aad16d7a10ca281d589d3ee0b930e2dd77a6bda2))
* **tasks:** the rotation rehearsal found the role gap ([00e30c5](https://git.ole-hartwig.eu/pinup/pinup/commit/00e30c55b77edb3c6b3e670cae72022a05645265))

## [0.6.1](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.6.0...v0.6.1) (2026-09-12)

### :fast_forward: Performance

* **run:** blobless clones and four repositories at a time ([b97fe97](https://git.ole-hartwig.eu/pinup/pinup/commit/b97fe9772462898f41c4571af1216fd2124bcd75))

## [0.6.0](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.5.0...v0.6.0) (2026-09-12)

### :sparkles: Features

* **planner:** regex matches stay unpinned, bump raises ranges, advisories for ranges, node versioning ([cf76ffc](https://git.ole-hartwig.eu/pinup/pinup/commit/cf76ffc2049156ebdb5b54b5750e1b7d9c751548))

## [0.5.0](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.4.0...v0.5.0) (2026-09-12)

### :sparkles: Features

* **token:** pinup token rotate renews the bot's token before it expires ([3ec45cf](https://git.ole-hartwig.eu/pinup/pinup/commit/3ec45cf8670c01cb0dbc86307c9a48dca23fd4c3))

## [0.4.0](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.3.0...v0.4.0) (2026-09-12)

### :sparkles: Features

* git-refs, Go pseudo-versions and go.sum, disabled dependencies the advisory check still sees ([f86d74a](https://git.ole-hartwig.eu/pinup/pinup/commit/f86d74a6631112788e623d7d30fa051cc50733ff))

### :repeat: Continuous Integrations

* keep trivy out of testdata ([8c49dcb](https://git.ole-hartwig.eu/pinup/pinup/commit/8c49dcb0b6862627bc4e920ed5c121baec401644))

## [0.3.0](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.2.0...v0.3.0) (2026-09-12)

### :sparkles: Features

* **planner:** range strategies, pinDigests, security fixes from the lock; the comparator learns time ([03a7197](https://git.ole-hartwig.eu/pinup/pinup/commit/03a71978484e8fc714c9df01c8f430667d4a7648))

### :white_check_mark: Tests

* **mutation:** re-anchor the unchanged-value mutator ([b5ecfe0](https://git.ole-hartwig.eu/pinup/pinup/commit/b5ecfe02a3c821675d573284532e22c6b50e4b33))

## [0.2.0](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.1.1...v0.2.0) (2026-09-12)

### :sparkles: Features

* **run:** phase timings on the summary line ([a165aae](https://git.ole-hartwig.eu/pinup/pinup/commit/a165aae7f9126ae5c807a11009fa676c41a02f34))

### :memo: Documentation

* **tasks:** delivery live - credentials, releases, image, schedules, first-run findings ([68d20b5](https://git.ole-hartwig.eu/pinup/pinup/commit/68d20b5233facc69758fb1a31ef25881b78d816e))

## [0.1.1](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.1.0...v0.1.1) (2026-09-12)

### :bug: Fixes

* **cli:** embed the zone database - a job image without tzdata broke every schedule ([514fbb1](https://git.ole-hartwig.eu/pinup/pinup/commit/514fbb1d8482b8cb985fd35e99b739e62fc30b6b))

### :memo: Documentation

* **tasks:** D.15 - the toolchain image for the composer/npm partitions ([f22ebcf](https://git.ole-hartwig.eu/pinup/pinup/commit/f22ebcf53561ee4d0bf388622fa65c5d9171bd9e))

## [0.1.0](https://git.ole-hartwig.eu/pinup/pinup/compare/v0.0.0...v0.1.0) (2026-09-12)

### :sparkles: Features

* **apkindex:** parse APKINDEX and answer what every architecture has ([a527ccf](https://git.ole-hartwig.eu/pinup/pinup/commit/a527ccfbb00ef3ca30bd519c3c2b8cf6b7df5b48))
* **apply:** byte-range applier, and branches carry their edits ([7bc5ec5](https://git.ole-hartwig.eu/pinup/pinup/commit/7bc5ec58de1302366ae762cbe487fef9d05101c8))
* **cache:** the bbolt store, with firstseen treated as correctness ([c075162](https://git.ole-hartwig.eu/pinup/pinup/commit/c0751625e054286603ab6b4f2b4cc25aeb94e38d))
* **capture:** build an extraction corpus from real repositories ([c8f247c](https://git.ole-hartwig.eu/pinup/pinup/commit/c8f247c6bbf0fd215eaacfd714faca42703d5e44)), closes [#10](https://git.ole-hartwig.eu/pinup/pinup/issues/10) [#10](https://git.ole-hartwig.eu/pinup/pinup/issues/10)
* **capture:** record packageRules resolution for 3150 dependency vectors ([fe22a69](https://git.ole-hartwig.eu/pinup/pinup/commit/fe22a693b5306975bd428df078e5fb76a5f80f8b))
* **capture:** record Renovate's resolved config by running it ([2d42ea4](https://git.ole-hartwig.eu/pinup/pinup/commit/2d42ea49d951c0daf6715a26d82be9ff8af9df98))
* **capture:** record versioning behaviour for ten schemes ([46d5727](https://git.ole-hartwig.eu/pinup/pinup/commit/46d5727a92fc6a833bf62202ac7c938d53e5f00b))
* **capture:** widen the corpus to 350 vectors and record the yasrt boundary ([a416ec9](https://git.ole-hartwig.eu/pinup/pinup/commit/a416ec9119d4c134c008dc4b5f89264f73779afb))
* **ci:** update:pinup - dogfooding from HEAD on a schedule ([048b0ce](https://git.ole-hartwig.eu/pinup/pinup/commit/048b0ce53a070b69a981265ab1d57a2cc84bd30b))
* **cli:** the plan's Markdown rendering beside every report ([5e16671](https://git.ole-hartwig.eu/pinup/pinup/commit/5e1667185474523b624be753f8a74c5f8552e524))
* **cmd:** whatif runs end to end against a real repository ([2c9ead3](https://git.ole-hartwig.eu/pinup/pinup/commit/2c9ead30717beba62a6ecaca028bdaf821875e84)), closes [custom.regex#13](https://git.ole-hartwig.eu/pinup/custom.regex/issues/13)
* **config:** add layer loading and the merge engine with provenance ([b105701](https://git.ole-hartwig.eu/pinup/pinup/commit/b1057017ec53767bc34f6539f8023bc6dd2ddf62))
* **config:** JSON5 configuration files; measured // preset paths; whatif reads local> presets ([cb817b6](https://git.ole-hartwig.eu/pinup/pinup/commit/cb817b60c0b75a1e72ab4548453bc73304e7aa3d))
* **config:** resolve a repository's own renovate.json through the runner alias ([dea93ed](https://git.ole-hartwig.eu/pinup/pinup/commit/dea93eda0d01b51efbaa94e3543289d87a73ed45)), closes [#ref](https://git.ole-hartwig.eu/pinup/pinup/issues/ref)
* **config:** resolve extends with provenance; dockerfile reports FROM only ([b7bd00c](https://git.ole-hartwig.eu/pinup/pinup/commit/b7bd00c5626e78661c41b789947ea11f0cf670cd))
* **datasource:** docker registry and github releases/tags datasources ([51e6296](https://git.ole-hartwig.eu/pinup/pinup/commit/51e6296eb37dd717cff2d0647ea9dac83389c4a9))
* **datasource:** go modules through a module proxy, golang-version from go.dev ([fedc58d](https://git.ole-hartwig.eu/pinup/pinup/commit/fedc58d7dd41bd2f20cd03443450f721246e0057))
* **datasource:** native apk datasource and generic custom datasources ([7c6b714](https://git.ole-hartwig.eu/pinup/pinup/commit/7c6b71487b9a182a9a6a775f11469f668e0cebef))
* **datasource:** terraform-provider and terraform-module ([b7ba7b6](https://git.ole-hartwig.eu/pinup/pinup/commit/b7ba7b6b2bdabcf3d084da17e32a5cf8030c10ce))
* **discover:** decide which files each manager sees ([152613f](https://git.ole-hartwig.eu/pinup/pinup/commit/152613fa6c225c450f41994745cd4d1eec1fa1a5))
* **extract:** declare the Manager interface and the extraction stage ([d496c89](https://git.ole-hartwig.eu/pinup/pinup/commit/d496c89e152bb08331f66c9059f53a36c7a4cca3))
* **git:** git wrapper with adopt, force-with-lease and the identity check ([749acfd](https://git.ole-hartwig.eu/pinup/pinup/commit/749acfd14087417b64d808462abdca95a262a36a))
* **glob:** add the minimatch subset the config actually uses ([46cd5b7](https://git.ole-hartwig.eu/pinup/pinup/commit/46cd5b733fbbf7ee2ffa9c0606014c275cae59a6))
* gomod manager, go-mod-directive versioning, helm and git-tags datasources ([b643068](https://git.ole-hartwig.eu/pinup/pinup/commit/b643068ec2a48c1dead342af5ab2b2b8abfe337c))
* **harness:** add the assertion interface and the refusing transport ([a96985d](https://git.ole-hartwig.eu/pinup/pinup/commit/a96985d4f4e6e84407081ac0f47e8f4d31e538de))
* **hbs:** add the handlebars subset with a tri-state environment ([1ad9e9c](https://git.ole-hartwig.eu/pinup/pinup/commit/1ad9e9c8897d69e5d1e4f99666abac16039c2f21)), closes [#if](https://git.ole-hartwig.eu/pinup/pinup/issues/if) [#if](https://git.ole-hartwig.eu/pinup/pinup/issues/if) [#10](https://git.ole-hartwig.eu/pinup/pinup/issues/10)
* **httpx:** the HTTP client every datasource goes through ([9041819](https://git.ole-hartwig.eu/pinup/pinup/commit/904181926c93526917db778191bacd92cc34f9e1))
* **jsonata:** evaluate the transform subset the config uses ([0a50f7b](https://git.ole-hartwig.eu/pinup/pinup/commit/0a50f7bbf9f3524c7731d7ef3f53f7f732bf8786))
* **jsonc:** strip comments without moving byte offsets ([2821556](https://git.ole-hartwig.eu/pinup/pinup/commit/28215567757721d5ee5e59d86608a051becbcb1a))
* **lookup:** cache releases with stale-while-revalidate and record first-seen ([e734b96](https://git.ole-hartwig.eu/pinup/pinup/commit/e734b96acb13ef5a5256ad4c97c5ed40aca2cb90))
* **lookup:** lookup stage and gitlab tags/releases/packages datasource ([1ab9295](https://git.ole-hartwig.eu/pinup/pinup/commit/1ab92956d375b03ee2e05c172732954e6140654d))
* **manager,datasource:** composer and npm, with their registries and locks ([7ed1a97](https://git.ole-hartwig.eu/pinup/pinup/commit/7ed1a9740a843e6a75cb67c63091aad2b2a7ea6d))
* **manager/dockerfile:** extract and rewrite image references ([021edcb](https://git.ole-hartwig.eu/pinup/pinup/commit/021edcb4741cb7ea94888a56bb570e02ac55853b))
* **manager/gitlabci:** image and component references from .gitlab-ci.yml ([3584b97](https://git.ole-hartwig.eu/pinup/pinup/commit/3584b978d92d76e56105122f8e1d6f55a4848b11))
* **manager/regexm:** the configured manager that carries most of the estate ([7ff7090](https://git.ole-hartwig.eu/pinup/pinup/commit/7ff7090427a618f0fac3f6d6b6820ba6cca3bd8b)), closes [14/#15](https://git.ole-hartwig.eu/14/pinup/issues/15) [16/#17](https://git.ole-hartwig.eu/16/pinup/issues/17) [21/#22](https://git.ole-hartwig.eu/21/pinup/issues/22)
* **manager:** terraform - providers, required_version, legacy providers, modules ([b389309](https://git.ole-hartwig.eu/pinup/pinup/commit/b389309727568348e795c87c47892521171280e6))
* **manager:** terraform-version ([0b1a991](https://git.ole-hartwig.eu/pinup/pinup/commit/0b1a991b388563aaec5d177157c3dd91afba75df))
* **migrate:** classify every configuration key; ignoreDeps, allowedVersions ([e4cfa3c](https://git.ole-hartwig.eu/pinup/pinup/commit/e4cfa3cd63440424b17ef930d983c4d1ec7b7d23))
* **model:** add the plan schema and its canonical serialisation ([4ea89c6](https://git.ole-hartwig.eu/pinup/pinup/commit/4ea89c6736b1386501b24bcb139a6827d7e90cd2))
* **notify:** the estate-wide rolling-major notice in one issue (D.12) ([dbf9003](https://git.ole-hartwig.eu/pinup/pinup/commit/dbf900339eb7e4af3f4f3819d47c4232eee197b2))
* **osv:** vulnerability alerts - advisories from OSV drive the fast path ([d8a785e](https://git.ole-hartwig.eu/pinup/pinup/commit/d8a785eb636e113805ef102dc19cd9d3cb620406))
* pinup's own configuration, gitlabci-include covered by gitlabci ([d075622](https://git.ole-hartwig.eu/pinup/pinup/commit/d0756220ca55ebc99ef7faf23e09551efa11ad7a))
* **planner:** a newer major on a bare-major pin is majorAvailable, held as rollingMajor ([7452033](https://git.ole-hartwig.eu/pinup/pinup/commit/7452033783c40217d6ac895d003044815a7ca0b6))
* **planner:** decide holds - minimumReleaseAge, schedule, approval, disabled ([02bfcd6](https://git.ole-hartwig.eu/pinup/pinup/commit/02bfcd622b5636bfd780a0540eebf07ac21140c2))
* **planner:** deprecated releases are not candidates (ignoreDeprecated default) ([5e2cfee](https://git.ole-hartwig.eu/pinup/pinup/commit/5e2cfeec7f8ff47c4021f20a55d53cb2df83cfc1))
* **planner:** name branches and title merge requests as Renovate does ([c669770](https://git.ole-hartwig.eu/pinup/pinup/commit/c669770041ca307f8582cd5ab75fb22dde751321))
* **planner:** plan lock-file maintenance, held until a plugin can do it ([e012ca1](https://git.ole-hartwig.eu/pinup/pinup/commit/e012ca1cb949140367f45a713204d4226495fac0))
* **planner:** turn releases into updates and wire lookup into whatif ([37fd7ec](https://git.ole-hartwig.eu/pinup/pinup/commit/37fd7ec3be63860ae4ddda7b5a3b6d9686ae0982))
* **planner:** vulnerability fast path - the lowest fix at or above the bound, under vulnerabilityAlerts ([75de45e](https://git.ole-hartwig.eu/pinup/pinup/commit/75de45e38afd125ef6432982a0ddaab220d9d0b2))
* **plugin:** tasks - lock refresh and postUpgradeTasks, compiled, allowlisted, scoped, run ([48f54df](https://git.ole-hartwig.eu/pinup/pinup/commit/48f54df1289b9fdf20c61bb35038a35a327a42dd))
* **preset:** keep inert presets for rule numbering, record provenance ([5be499f](https://git.ole-hartwig.eu/pinup/pinup/commit/5be499f1fb1d9d647411730b03473c1931200e84))
* **preset:** rebuild the preset library from captured behaviour and resolve extends ([768a0a5](https://git.ole-hartwig.eu/pinup/pinup/commit/768a0a5cc833652c311131a825edab532c4f356c))
* **print-config:** flattened paths, --explain, --diff, and the parity gate ([b8636f2](https://git.ole-hartwig.eu/pinup/pinup/commit/b8636f2ae32ee217b0341673b107edb075b15599))
* **re2x:** tell a group that matched empty from one that did not participate ([92e7de2](https://git.ole-hartwig.eu/pinup/pinup/commit/92e7de26c3240a48eb50d16e82010923dae09b01))
* **regexm:** read `# pinup:` as the same annotation marker as `# renovate:` ([15e6353](https://git.ole-hartwig.eu/pinup/pinup/commit/15e6353ee80567cf426f7f144faac4d93220e4dd))
* **rules:** matchSourceUrls fires on the URL the lookup reported ([3ff0e4f](https://git.ole-hartwig.eu/pinup/pinup/commit/3ff0e4f0e9fe1d8914af3921e408c6bb69ea5862))
* **rules:** packageRules engine, 3150 of 3150 vectors resolved as Renovate did ([047d5bd](https://git.ole-hartwig.eu/pinup/pinup/commit/047d5bd35bacc35d2b2902d33a9d83aec10c0538))
* **run:** --base, task-only branches, live lock refresh proven on the fixture ([a0efaec](https://git.ole-hartwig.eu/pinup/pinup/commit/a0efaec54b1284396cd4747c39963abe7fab9643))
* **run:** autodiscover projects by glob, one report per project ([a31e980](https://git.ole-hartwig.eu/pinup/pinup/commit/a31e9800f65aea01c853021d7047700cf1c623b9))
* **runner:** execute a plan - rebuild branch, commit, push, merge request ([75cece0](https://git.ole-hartwig.eu/pinup/pinup/commit/75cece00a30c209ec85948edd6f9de8aa6509004))
* **runner:** prConcurrentLimit, counted against what is already open ([80d594b](https://git.ole-hartwig.eu/pinup/pinup/commit/80d594b8f7ad846539eb69a36bed0ac4a786ae8f))
* **run:** plan, push, and open merge requests on GitLab ([d0a201a](https://git.ole-hartwig.eu/pinup/pinup/commit/d0a201aceb7bb8a1309818d1d1dc46c3f28342c1))
* **run:** the release fast lane - consumer index, --released, debounce ([e0c8834](https://git.ole-hartwig.eu/pinup/pinup/commit/e0c88341adad19c04cdd1c160767232c181a4697))
* **sched:** add both schedule grammars ([479d170](https://git.ole-hartwig.eu/pinup/pinup/commit/479d1705719b6ca44907f89b5cf6caa1423a668e))
* **shadow:** the comparator - plans against Renovate's open merge requests ([f348205](https://git.ole-hartwig.eu/pinup/pinup/commit/f348205c0aa4c4be63d078367b1b511e4eb61dfd))
* **versioning:** add the apk scheme, and record the agreed trigger contract ([078ac4b](https://git.ole-hartwig.eu/pinup/pinup/commit/078ac4bdf9393cc8b5f4920874b7ecf8e795a5b1))
* **versioning:** add the composer scheme ([3e0a162](https://git.ole-hartwig.eu/pinup/pinup/commit/3e0a1620eb0e142d95ebcbef133287a56bd666cb))
* **versioning:** add the interface, a conformance runner and the semver family ([2951ac0](https://git.ole-hartwig.eu/pinup/pinup/commit/2951ac02e296503ef56a4cdb63930721b39e5141))
* **versioning:** complete all eleven schemes ([589e141](https://git.ole-hartwig.eu/pinup/pinup/commit/589e14176a341874be062bef9a1f87c8390128ea))
* **versioning:** measure isCompatible and isVersion, add both to the interface ([a7a40b0](https://git.ole-hartwig.eu/pinup/pinup/commit/a7a40b03b8b5bcdbe296e0f7ed22296c58d10e57))
* **whatif:** apply packageRules before lookup and per update ([53e40fe](https://git.ole-hartwig.eu/pinup/pinup/commit/53e40fe8d8c4f037e64e0203fe80a39319dc9e1b))
* **yamlx:** confine yaml.v3 to a single package ([ec530d9](https://git.ole-hartwig.eu/pinup/pinup/commit/ec530d9588aa97030e738983beca4179dde95b1f))

### :bug: Fixes

* **extract:** dependencies that need github.com are looked up, as the runner does ([d7fe5ae](https://git.ole-hartwig.eu/pinup/pinup/commit/d7fe5aeee92ee25cc7aa7194e2a065332e655fbc))
* **lint:** wire sits below cmd rather than beside it ([093f3df](https://git.ole-hartwig.eu/pinup/pinup/commit/093f3df0dcce472187a39c5eee6adf749fe86819))
* **model:** a branch names its update, not its dependency; Markdown rendering of plans ([ddb76cd](https://git.ole-hartwig.eu/pinup/pinup/commit/ddb76cdd9395aacfa42bad1a29f73c38dc83047e))
* **planner:** a digest-pinned reference moves value and digest together, or not at all ([a1a263e](https://git.ole-hartwig.eu/pinup/pinup/commit/a1a263e9e725505b24336924cd14e5082dab266a))
* **report:** a block's note renders as code - a cron expression's asterisks are not emphasis ([dc58e62](https://git.ole-hartwig.eu/pinup/pinup/commit/dc58e62e057b4b06c53c5c1d678a464aca912399))
* **report:** table cells survive newlines and pipes; no inline HTML; one trailing newline ([e485eec](https://git.ole-hartwig.eu/pinup/pinup/commit/e485eecb59170e59f705c2f2575f76e3af1877aa))
* **spec:** the docker compatibility segment does order, in reverse ([22fb319](https://git.ole-hartwig.eu/pinup/pinup/commit/22fb3197e993327e6d6af7119a9f7d3723f3f28f))
* **testdata:** capture default.json from the authoritative clone ([cd14ec7](https://git.ole-hartwig.eu/pinup/pinup/commit/cd14ec7597c17af58fe07a03eaf26a05a018008e))

### :memo: Documentation

* close the Renovate licence question ([92c8981](https://git.ole-hartwig.eu/pinup/pinup/commit/92c8981ccd94f855d146343cbcebe537e9ab2528))
* escape a pipe in a table cell, add the synthetic corpus heading ([08ecb05](https://git.ole-hartwig.eu/pinup/pinup/commit/08ecb053b2a18049d90892f78ff239de2d83df33))
* record what building a golden image actually costs ([c58502d](https://git.ole-hartwig.eu/pinup/pinup/commit/c58502d61e2173b3a395d7e4c7a81117131e8526))
* satisfy lint:markdown ([f3f326b](https://git.ole-hartwig.eu/pinup/pinup/commit/f3f326bfe7c79b34124aa25b745433f74ca14ee1))
* **tasks:** close H.4, D.1, D.10; defer H.6 ([c4fa553](https://git.ole-hartwig.eu/pinup/pinup/commit/c4fa55385fa4d8201183a779271dea4ac31fba5e))
* **tasks:** D.12 complete ([777dff8](https://git.ole-hartwig.eu/pinup/pinup/commit/777dff8a4fd4e838660082fa881f377b04838f8d))
* **tasks:** fast path complete, own configuration ([e50fa20](https://git.ole-hartwig.eu/pinup/pinup/commit/e50fa200cd48ff64e13f57fc43b19b5791158e54))
* **tasks:** golden repositories ([d15969f](https://git.ole-hartwig.eu/pinup/pinup/commit/d15969fca8a8fc42438e745f1e82f4df86e28d1e))
* **tasks:** gomod, helm/git-tags, JSON5, fast-path planner ([9faa12d](https://git.ole-hartwig.eu/pinup/pinup/commit/9faa12dea9b9fef45e1b0553165b8ef4d4ef4305))
* **tasks:** lock refresh proven live ([64049b5](https://git.ole-hartwig.eu/pinup/pinup/commit/64049b537ba2e2877438f7b29a50c8120ce3d46f))
* **tasks:** mutation suite, renderer, key defect ([2186d8c](https://git.ole-hartwig.eu/pinup/pinup/commit/2186d8cc555877bf73955fa521c256ca9d4dae80))
* **tasks:** plugin system, live defects ([8412040](https://git.ole-hartwig.eu/pinup/pinup/commit/84120404ada3a5779883ed3207a662fdc4fe0bc2))
* **tasks:** record cache wiring and the hold policy ([eec06f9](https://git.ole-hartwig.eu/pinup/pinup/commit/eec06f9b8a05cc9dba11782be109328f8e6831a2))
* **tasks:** record composer/npm, throttling, migrate, the component ([431aaa5](https://git.ole-hartwig.eu/pinup/pinup/commit/431aaa5dfc92f3a6b9e1cb1b581bcec1949d9fa1))
* **tasks:** record defaults, migrations and branch naming ([ba1d593](https://git.ole-hartwig.eu/pinup/pinup/commit/ba1d593cdfc7da89c3dc635f8641dba65876dff1))
* **tasks:** record H.1, P0.13 and the rules wiring ([eb745b8](https://git.ole-hartwig.eu/pinup/pinup/commit/eb745b84323e4e1e45af4a9807cad3d6a5047622))
* **tasks:** record lookup, gitlabds, planner and the live ci-tools run ([17015b1](https://git.ole-hartwig.eu/pinup/pinup/commit/17015b1e9a83db493ba032f23dc3a06a4abcd26e))
* **tasks:** record print-config ([d080bd8](https://git.ole-hartwig.eu/pinup/pinup/commit/d080bd877cb45b4173ee26350568d866ee9bd59b))
* **tasks:** record repository configuration ([8ba4739](https://git.ole-hartwig.eu/pinup/pinup/commit/8ba47394a9006048945a24f9f4a43178c7d02814))
* **tasks:** record terraform manager, annotation prefix, matchSourceUrls ([63dbee2](https://git.ole-hartwig.eu/pinup/pinup/commit/63dbee2442db04e6a2ad6e33321a302aabb319cc))
* **tasks:** record the apk and custom datasources ([29592e7](https://git.ole-hartwig.eu/pinup/pinup/commit/29592e730557db644b6fb524108e1c7377166e20))
* **tasks:** record the applier ([c43e3d9](https://git.ole-hartwig.eu/pinup/pinup/commit/c43e3d9d45776d0c8fec9bb37b3288e857dafb90))
* **tasks:** record the delivery work and the credential gate ([c345025](https://git.ole-hartwig.eu/pinup/pinup/commit/c3450251b580c916c3f32ab35198d20970f11cfe))
* **tasks:** record the digest defect and its fix ([6f0c8f3](https://git.ole-hartwig.eu/pinup/pinup/commit/6f0c8f3a6e5cf38a00231d43b0df1df408d287e2))
* **tasks:** record the fast lane ([f6e79c1](https://git.ole-hartwig.eu/pinup/pinup/commit/f6e79c1e39ee3b34f8b5e2b0225ace13ce527ea1))
* **tasks:** record the platform layer and the first live run ([3082a3f](https://git.ole-hartwig.eu/pinup/pinup/commit/3082a3f4d561f98aa13e0e0b07eed08c3c5ab928))
* **tasks:** record the preset rebuild and the two datasources ([a95e012](https://git.ole-hartwig.eu/pinup/pinup/commit/a95e0122600c28207f597c859d5c622ce177ab6a))
* **tasks:** record the shadow comparator ([94cdf10](https://git.ole-hartwig.eu/pinup/pinup/commit/94cdf105dcf5c030c4e02016c928ded60334d8d0))
* **tasks:** terraform datasources, kustomize, rolling major, digest gap ([7b9a8b6](https://git.ole-hartwig.eu/pinup/pinup/commit/7b9a8b622bac20c3603590fcc6610fdb7c088f0c))

### :white_check_mark: Tests

* capture default.json as the acceptance surface ([be22f63](https://git.ole-hartwig.eu/pinup/pinup/commit/be22f63bac324c01e296673a097f9d071274493a))
* **cmd:** the askpass fallback test clears the group's GITLAB_TOKEN, present in every CI job now ([85962c8](https://git.ole-hartwig.eu/pinup/pinup/commit/85962c83bf15a2d17cdc119768f0a6a757bbaf4f))
* **corpus:** gomod vectors and the go-mod-directive versioning table ([6ef9af1](https://git.ole-hartwig.eu/pinup/pinup/commit/6ef9af12a7630772545a0c857a41aea059f262fb))
* **corpus:** synthetic tree for terraform-version and kustomize (14 vectors) ([f19c848](https://git.ole-hartwig.eu/pinup/pinup/commit/f19c848571c824c9bf0db0f5497e360a81c25f88))
* **golden:** five golden repositories, recorded live and replayed byte for byte (H.5) ([c78154c](https://git.ole-hartwig.eu/pinup/pinup/commit/c78154cb8708e40d9c5d8f89b64b9d886b602aff))
* **lint:** add the convention tests for rules no linter knows ([9cfd142](https://git.ole-hartwig.eu/pinup/pinup/commit/9cfd142c4f4f1c54428ea26527289f3be8c203f2))
* **mutation:** a target whose tests all skipped is an untested gate, not a passed one ([64e502c](https://git.ole-hartwig.eu/pinup/pinup/commit/64e502cf841609f1806181c7c9bcbb1a0ca38954))
* **mutation:** copy the tree without git; the CI image carries none ([bec1be9](https://git.ole-hartwig.eu/pinup/pinup/commit/bec1be955072de76e912f71bdcbac466e460d783))
* **mutation:** twenty-two named breakages, each seen red by its layer (H.7) ([1f95bc6](https://git.ole-hartwig.eu/pinup/pinup/commit/1f95bc62c9250ca1408b5143d52b688d8a110b19))
* **parity:** record the measured vulnerability-alert behaviour ([40dd0e3](https://git.ole-hartwig.eu/pinup/pinup/commit/40dd0e3a64f07023b6331862c7fd77bab8e5e2c4))
* **runner:** a lock lands with its edit or not at all; scope and toolchain refusals ([0c34b7e](https://git.ole-hartwig.eu/pinup/pinup/commit/0c34b7e48b4065b1f9148941128a319e3ccb8467))

### :repeat: Continuous Integrations

* check the resolved job list with a Go tool instead of curl and jq ([a4abc8f](https://git.ole-hartwig.eu/pinup/pinup/commit/a4abc8f31a12696116f0b6a9fa5a026a7869d000))
* drop the unused curl image variable ([091f0fa](https://git.ole-hartwig.eu/pinup/pinup/commit/091f0faf71babeb03191c994eb6720f61ce587f4))
* publish the bare binaries beside the zips, for the image ([ab9392d](https://git.ole-hartwig.eu/pinup/pinup/commit/ab9392dd76fc8c068526a050968e2c548b569acc))
* read the created job list from the running pipeline ([34cc228](https://git.ole-hartwig.eu/pinup/pinup/commit/34cc22846c54aafb6e17cf6e47c948e63fb0d6d5))
* release path - semantic-release, manifest, upload, links ([d6af438](https://git.ole-hartwig.eu/pinup/pinup/commit/d6af43821c439410c110e895c9c47c9a2a347473))

### :repeat: Chores

* scaffold the module, the CLI surface and the pipeline ([c8ab30d](https://git.ole-hartwig.eu/pinup/pinup/commit/c8ab30de9644f9f2e458fe339fc8e165a0d4b147))
