# Changelog

## [0.13.0](https://github.com/marcbran/jsonnet-plugin-kubernetes/compare/v0.12.0...v0.13.0) (2026-12-06)


### Features

* action groundwork ([#81](https://github.com/marcbran/jsonnet-plugin-kubernetes/issues/81)) ([0a9d704](https://github.com/marcbran/jsonnet-plugin-kubernetes/commit/0a9d704d9518da67a0e01f3d8c1198df3b0f5547))

## [0.12.0](https://github.com/marcbran/jsonnet-plugin-kubernetes/compare/v0.11.0...v0.12.0) (2026-11-19)


### Features

* add arcourse-kubernetes and arcourse-telemetry-kubernetes packages ([#76](https://github.com/marcbran/jsonnet-plugin-kubernetes/issues/76)) ([92dfb96](https://github.com/marcbran/jsonnet-plugin-kubernetes/commit/92dfb961a58392543e79c5bafe94bf67d6ff69ff))
* add label and field selector filters to list nodes ([#80](https://github.com/marcbran/jsonnet-plugin-kubernetes/issues/80)) ([6adbf9c](https://github.com/marcbran/jsonnet-plugin-kubernetes/commit/6adbf9c36f1518bb5077bc0079acc655a4140a5e))

## [0.11.0](https://github.com/marcbran/jsonnet-plugin-kubernetes/compare/v0.10.0...v0.11.0) (2026-11-07)


### Features

* pass the evaluation context to plugin calls ([#72](https://github.com/marcbran/jsonnet-plugin-kubernetes/issues/72)) ([283acd5](https://github.com/marcbran/jsonnet-plugin-kubernetes/commit/283acd5d0130423c8f594121ced4498cb76041f8))

## [0.10.0](https://github.com/marcbran/jsonnet-plugin-kubernetes/compare/v0.9.0...v0.10.0) (2026-11-05)


### Features

* action middleware ([#63](https://github.com/marcbran/jsonnet-plugin-kubernetes/issues/63)) ([53db326](https://github.com/marcbran/jsonnet-plugin-kubernetes/commit/53db3269182deb952a9509777ba3b3c063793f32))
* return call failures as jpoet failures and keep call results in response ([#71](https://github.com/marcbran/jsonnet-plugin-kubernetes/issues/71)) ([833b9b4](https://github.com/marcbran/jsonnet-plugin-kubernetes/commit/833b9b47164e846545411b02240382fac6fc4ef0))

## [0.9.0](https://github.com/marcbran/jsonnet-plugin-kubernetes/compare/v0.8.0...v0.9.0) (2026-10-20)


### Features

* exec and proxy ([#58](https://github.com/marcbran/jsonnet-plugin-kubernetes/issues/58)) ([4f0ebdf](https://github.com/marcbran/jsonnet-plugin-kubernetes/commit/4f0ebdf2057ed91e1e99fd9fcb6c0840f8742719))
* exec and proxy actions ([#61](https://github.com/marcbran/jsonnet-plugin-kubernetes/issues/61)) ([40f3e27](https://github.com/marcbran/jsonnet-plugin-kubernetes/commit/40f3e2702fe4924702caca106052f98245cb16ce))


### Bug Fixes

* forbidden watches ([#60](https://github.com/marcbran/jsonnet-plugin-kubernetes/issues/60)) ([bf0f20b](https://github.com/marcbran/jsonnet-plugin-kubernetes/commit/bf0f20b64caa9ea1354a1cf4356d765637e55643))
* remove bespoke restart action ([#62](https://github.com/marcbran/jsonnet-plugin-kubernetes/issues/62)) ([6256f57](https://github.com/marcbran/jsonnet-plugin-kubernetes/commit/6256f57cc5fe66cd7a4051feec55c86bbb671f6f))

## [0.8.0](https://github.com/marcbran/jsonnet-plugin-kubernetes/compare/v0.7.0...v0.8.0) (2026-10-11)


### Features

* add auth by context option ([#54](https://github.com/marcbran/jsonnet-plugin-kubernetes/issues/54)) ([cd7d5e9](https://github.com/marcbran/jsonnet-plugin-kubernetes/commit/cd7d5e9d97de906b5ad0439df596ad969600e5ef))

## [0.7.0](https://github.com/marcbran/jsonnet-plugin-kubernetes/compare/v0.6.0...v0.7.0) (2026-10-01)


### Features

* add actions ([#51](https://github.com/marcbran/jsonnet-plugin-kubernetes/issues/51)) ([30cf31c](https://github.com/marcbran/jsonnet-plugin-kubernetes/commit/30cf31c12416d93a24e20bf6576f55e4272b1cce))

## [0.6.0](https://github.com/marcbran/jsonnet-plugin-kubernetes/compare/v0.5.0...v0.6.0) (2026-09-09)


### Features

* plugin with options pattern ([#45](https://github.com/marcbran/jsonnet-plugin-kubernetes/issues/45)) ([243fc8f](https://github.com/marcbran/jsonnet-plugin-kubernetes/commit/243fc8ffd736dd93663bb1ed58732c64cfdade14))

## [0.5.0](https://github.com/marcbran/jsonnet-plugin-kubernetes/compare/v0.4.0...v0.5.0) (2026-09-05)


### Features

* watch support ([#43](https://github.com/marcbran/jsonnet-plugin-kubernetes/issues/43)) ([2b9ba7e](https://github.com/marcbran/jsonnet-plugin-kubernetes/commit/2b9ba7e1b5a2b50dbdf3894f8d0b2065598f16a7))

## [0.4.0](https://github.com/marcbran/jsonnet-plugin-kubernetes/compare/v0.3.0...v0.4.0) (2026-08-29)


### Features

* dynamic and typed clients ([#36](https://github.com/marcbran/jsonnet-plugin-kubernetes/issues/36)) ([0a652ad](https://github.com/marcbran/jsonnet-plugin-kubernetes/commit/0a652ad9b1bd95627fad298b9788a89c53842ebf))
* support field projections ([#38](https://github.com/marcbran/jsonnet-plugin-kubernetes/issues/38)) ([7a3eb21](https://github.com/marcbran/jsonnet-plugin-kubernetes/commit/7a3eb217090879bdc86f8555effaf9289139e331))

## [0.3.0](https://github.com/marcbran/jsonnet-plugin-kubernetes/compare/v0.2.0...v0.3.0) (2026-08-26)


### Features

* cmd to pull openapi specs ([#35](https://github.com/marcbran/jsonnet-plugin-kubernetes/issues/35)) ([057e151](https://github.com/marcbran/jsonnet-plugin-kubernetes/commit/057e151eb0dd8829b3fc04caa493b4c83af42c8e))
* work with http response envelope ([#33](https://github.com/marcbran/jsonnet-plugin-kubernetes/issues/33)) ([c7701f8](https://github.com/marcbran/jsonnet-plugin-kubernetes/commit/c7701f8aa642f72c48020f1ab210e9475785b7d2))

## [0.2.0](https://github.com/marcbran/jsonnet-plugin-kubernetes/compare/v0.1.0...v0.2.0) (2026-07-12)


### Features

* contexts list function ([#10](https://github.com/marcbran/jsonnet-plugin-kubernetes/issues/10)) ([8e951b2](https://github.com/marcbran/jsonnet-plugin-kubernetes/commit/8e951b26f255a13098cd9e7ba518d4f71d21b397))
* neat get ([#20](https://github.com/marcbran/jsonnet-plugin-kubernetes/issues/20)) ([5578323](https://github.com/marcbran/jsonnet-plugin-kubernetes/commit/55783235d5ea6e594d00a68536a7a2585c12ba3a))
* specific get instead of broad request ([#12](https://github.com/marcbran/jsonnet-plugin-kubernetes/issues/12)) ([f1e2e96](https://github.com/marcbran/jsonnet-plugin-kubernetes/commit/f1e2e96185e8b237f2cb6f1538cf8e9673315c9a))

## [0.1.0](https://github.com/marcbran/jsonnet-plugin-kubernetes/compare/v0.0.0...v0.1.0) (2026-06-17)


### Features

* use client-go rest client ([#8](https://github.com/marcbran/jsonnet-plugin-kubernetes/issues/8)) ([8354c01](https://github.com/marcbran/jsonnet-plugin-kubernetes/commit/8354c015e0f40c104c38c0a5bc26f1117443dec4))
