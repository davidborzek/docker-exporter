# Changelog

All notable changes to this project are documented here. The format is based on
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and the project
adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

From this release onward, entries are maintained automatically by
[release-please](https://github.com/googleapis/release-please) from the
Conventional Commit history.

## [0.8.1](https://github.com/davidborzek/docker-exporter/compare/v0.8.0...v0.8.1) (2026-12-30)


### Bug Fixes

* **collector:** keep container label names unique when the conflict suffix itself collides ([#219](https://github.com/davidborzek/docker-exporter/issues/219)) ([d94e27e](https://github.com/davidborzek/docker-exporter/commit/d94e27ebd02dcdb4a0b2e5f7ce8a4a5a04ee2ec0))
* **deps:** update module github.com/urfave/cli/v3 to v3.17.1 ([#217](https://github.com/davidborzek/docker-exporter/issues/217)) ([116664a](https://github.com/davidborzek/docker-exporter/commit/116664ab14badd1993432ec362cec1fc8429c8f0))

## [0.8.0](https://github.com/davidborzek/docker-exporter/compare/v0.7.0...v0.8.0) (2026-12-25)


### Features

* **dashboard:** add instance variable to split multiple exporters ([#205](https://github.com/davidborzek/docker-exporter/issues/205)) ([e7e2dba](https://github.com/davidborzek/docker-exporter/commit/e7e2dba5d650aabfd157c5e3903f7ce392a5a2de))


### Bug Fixes

* **deps:** update module github.com/prometheus/client_golang to v1.25.0 ([#201](https://github.com/davidborzek/docker-exporter/issues/201)) ([b1ae209](https://github.com/davidborzek/docker-exporter/commit/b1ae2092da7f4da4a5343ed737ccd86c258c31cb))
* **deps:** update module github.com/urfave/cli/v3 to v3.12.0 ([#196](https://github.com/davidborzek/docker-exporter/issues/196)) ([fe46e0a](https://github.com/davidborzek/docker-exporter/commit/fe46e0a89668a7a56cf2582de4f66fa6c7e1b2c2))
* **deps:** update module github.com/urfave/cli/v3 to v3.13.0 ([#198](https://github.com/davidborzek/docker-exporter/issues/198)) ([27fedf6](https://github.com/davidborzek/docker-exporter/commit/27fedf6b0174a891a6116dca608c6ecbeb59fdca))
* **deps:** update module github.com/urfave/cli/v3 to v3.14.0 ([#200](https://github.com/davidborzek/docker-exporter/issues/200)) ([1efd7ba](https://github.com/davidborzek/docker-exporter/commit/1efd7ba009fb087df27400969e2fa5ae17243ee2))
* **deps:** update module github.com/urfave/cli/v3 to v3.15.0 ([#209](https://github.com/davidborzek/docker-exporter/issues/209)) ([2577272](https://github.com/davidborzek/docker-exporter/commit/2577272fbb5cd376497f313f8cc8dcb639842f60))
* **deps:** update module github.com/urfave/cli/v3 to v3.15.2 ([#210](https://github.com/davidborzek/docker-exporter/issues/210)) ([ff53798](https://github.com/davidborzek/docker-exporter/commit/ff5379803b1d2e842eef6b6df1e994373f57d271))
* **deps:** update module github.com/urfave/cli/v3 to v3.16.0 ([#212](https://github.com/davidborzek/docker-exporter/issues/212)) ([cc7c5a2](https://github.com/davidborzek/docker-exporter/commit/cc7c5a23e1dda0ac425002b3ee0bae9384674957))
* **deps:** update module github.com/urfave/cli/v3 to v3.16.1 ([#214](https://github.com/davidborzek/docker-exporter/issues/214)) ([ca01b92](https://github.com/davidborzek/docker-exporter/commit/ca01b92451eb2e52f3c9061c41bb21bc498f5ae4))
* **deps:** update module github.com/urfave/cli/v3 to v3.16.2 ([#215](https://github.com/davidborzek/docker-exporter/issues/215)) ([4e38050](https://github.com/davidborzek/docker-exporter/commit/4e3805072721b836b3d4bf5ba743dbd3a18985a9))
* **deps:** update module github.com/urfave/cli/v3 to v3.16.3 ([#216](https://github.com/davidborzek/docker-exporter/issues/216)) ([a2af585](https://github.com/davidborzek/docker-exporter/commit/a2af585e829ee23a7f0a6318b79f231809d3b40b))
* migrate to moby/moby client, fix scrape error metric and harden HTTP server ([#211](https://github.com/davidborzek/docker-exporter/issues/211)) ([92349f8](https://github.com/davidborzek/docker-exporter/commit/92349f8e6f947b2fc614a5db801ae03a80c992a3))

## [0.7.0](https://github.com/davidborzek/docker-exporter/compare/v0.6.0...v0.7.0) (2026-08-28)


### Features

* add Grafana dashboard ([8d270d6](https://github.com/davidborzek/docker-exporter/commit/8d270d674a886e4c604ce279822a7a008d67225f))


### Bug Fixes

* **deps:** update module github.com/sirupsen/logrus to v1.10.0 ([#184](https://github.com/davidborzek/docker-exporter/issues/184)) ([18b669b](https://github.com/davidborzek/docker-exporter/commit/18b669b695b5d48bdb27438abffb1097902509f3))
* **deps:** update module github.com/sirupsen/logrus to v1.10.1 ([#188](https://github.com/davidborzek/docker-exporter/issues/188)) ([f6ce939](https://github.com/davidborzek/docker-exporter/commit/f6ce939cbc0459c86b51afd87b4948af0ea52cba))
* **deps:** update module github.com/sirupsen/logrus to v1.10.2 ([#194](https://github.com/davidborzek/docker-exporter/issues/194)) ([a674048](https://github.com/davidborzek/docker-exporter/commit/a674048d392ea1e054be5b37127948ec2efdf9ce))
* **deps:** update module github.com/stretchr/testify to v1.12.0 ([#187](https://github.com/davidborzek/docker-exporter/issues/187)) ([d9dfaa1](https://github.com/davidborzek/docker-exporter/commit/d9dfaa1e3f5e8d62401620ab5e57128332db41ee))
* **deps:** update module github.com/stretchr/testify to v1.12.1 ([#189](https://github.com/davidborzek/docker-exporter/issues/189)) ([bdd3bc4](https://github.com/davidborzek/docker-exporter/commit/bdd3bc442749988dff217959b22aa07aefbc51cb))
* **deps:** update module github.com/urfave/cli/v3 to v3.11.0 ([#186](https://github.com/davidborzek/docker-exporter/issues/186)) ([59b0ed3](https://github.com/davidborzek/docker-exporter/commit/59b0ed301eb1ac6604a2c0a9f7829a8c4db71374))

## [0.6.0](https://github.com/davidborzek/docker-exporter/compare/v0.5.0...v0.6.0) (2026-08-11)


### Features

* **metrics:** add container exit_code, restarts_total and health ([#183](https://github.com/davidborzek/docker-exporter/issues/183)) ([f011907](https://github.com/davidborzek/docker-exporter/commit/f0119070a28c2c2acd5c8cecf5c8beb345ee03c8))


### Bug Fixes

* **deps:** update module github.com/prometheus/client_golang to v1.24.1 ([#181](https://github.com/davidborzek/docker-exporter/issues/181)) ([bd93fc1](https://github.com/davidborzek/docker-exporter/commit/bd93fc1b5c5cd11f7e7758b817c485ef70a611a5))

## [0.5.0](https://github.com/davidborzek/docker-exporter/compare/v0.4.0...v0.5.0) (2026-07-22)


### Features

* add standards-compliant metrics, deprecate legacy names ([9f8c22b](https://github.com/davidborzek/docker-exporter/commit/9f8c22b8e2864d092f3079ea9de6d8c405953ecc))

## [0.4.0](https://github.com/davidborzek/docker-exporter/compare/v0.3.0...v0.4.0) (2026-07-22)


### Features

* expose configured container labels as a metric ([#173](https://github.com/davidborzek/docker-exporter/issues/173)) ([f65989a](https://github.com/davidborzek/docker-exporter/commit/f65989ab64a90c98b97c44c2b3b4b789c2e32ecc))


### Bug Fixes

* **deps:** update module github.com/docker/docker to v27.1.2+incompatible ([0ffc8c1](https://github.com/davidborzek/docker-exporter/commit/0ffc8c1b7abe7067d735674a89f806a63d882197))
* **deps:** update module github.com/docker/docker to v27.2.0+incompatible ([b441e5c](https://github.com/davidborzek/docker-exporter/commit/b441e5cd5d06d4e16bddaf7e9ab592f245572c1d))
* **deps:** update module github.com/docker/docker to v27.2.1+incompatible ([202fa62](https://github.com/davidborzek/docker-exporter/commit/202fa62f5c6d55448ef51a743bc60c9781c39db4))
* **deps:** update module github.com/docker/docker to v27.3.0+incompatible ([f42b5ce](https://github.com/davidborzek/docker-exporter/commit/f42b5ce1bc193748de31a8251bafe59888055f39))
* **deps:** update module github.com/docker/docker to v27.3.1+incompatible ([de1ce24](https://github.com/davidborzek/docker-exporter/commit/de1ce24b79b95186fe6315eb7025cfdbd438a58b))
* **deps:** update module github.com/docker/docker to v27.4.0+incompatible ([#68](https://github.com/davidborzek/docker-exporter/issues/68)) ([b663350](https://github.com/davidborzek/docker-exporter/commit/b663350b374880e0d85577ab6bdf3de78fdf57fb))
* **deps:** update module github.com/docker/docker to v27.4.1+incompatible ([#69](https://github.com/davidborzek/docker-exporter/issues/69)) ([50e7e51](https://github.com/davidborzek/docker-exporter/commit/50e7e5163a1632c58a97cd79ca3adceee8d2f9d5))
* **deps:** update module github.com/docker/docker to v27.5.0+incompatible ([#70](https://github.com/davidborzek/docker-exporter/issues/70)) ([0d87159](https://github.com/davidborzek/docker-exporter/commit/0d871591a5e7e51e49da0bcdb4e3a706d69bcd32))
* **deps:** update module github.com/docker/docker to v27.5.1+incompatible ([#72](https://github.com/davidborzek/docker-exporter/issues/72)) ([cdaed1a](https://github.com/davidborzek/docker-exporter/commit/cdaed1a2a0ed6a2933131e983bfc74ace6696249))
* **deps:** update module github.com/prometheus/client_golang to v1.20.0 ([4dc8bb7](https://github.com/davidborzek/docker-exporter/commit/4dc8bb718e06fd741a275aff4a3ff5d2d1538be0))
* **deps:** update module github.com/prometheus/client_golang to v1.20.1 ([cd57df0](https://github.com/davidborzek/docker-exporter/commit/cd57df0d87f44d3706f05218c80d23b1a2b5bd4e))
* **deps:** update module github.com/prometheus/client_golang to v1.20.2 ([8b6cdb9](https://github.com/davidborzek/docker-exporter/commit/8b6cdb9e1ff43a0108ca7af5ff35a36cf7051cae))
* **deps:** update module github.com/prometheus/client_golang to v1.20.3 ([d6c44e8](https://github.com/davidborzek/docker-exporter/commit/d6c44e8309a8e3d525841f2cfe6e1fd212b0a36b))
* **deps:** update module github.com/prometheus/client_golang to v1.20.4 ([8ec56e9](https://github.com/davidborzek/docker-exporter/commit/8ec56e9afd7880e2cf8a056a858551c320f0878a))
* **deps:** update module github.com/prometheus/client_golang to v1.20.5 ([81d1944](https://github.com/davidborzek/docker-exporter/commit/81d1944f6eefdb49c0df3fab8416874e639042b8))
* **deps:** update module github.com/prometheus/client_golang to v1.21.0 ([#75](https://github.com/davidborzek/docker-exporter/issues/75)) ([ff2fc6e](https://github.com/davidborzek/docker-exporter/commit/ff2fc6e3bb3f68afd42c7bd62fe5eca02bf6582a))
* **deps:** update module github.com/prometheus/client_golang to v1.21.1 ([#77](https://github.com/davidborzek/docker-exporter/issues/77)) ([6c4775b](https://github.com/davidborzek/docker-exporter/commit/6c4775b1e95518c60b018000e8a3bc0de27ac30f))
* **deps:** update module github.com/prometheus/client_golang to v1.22.0 ([#85](https://github.com/davidborzek/docker-exporter/issues/85)) ([8afc167](https://github.com/davidborzek/docker-exporter/commit/8afc1672044e4c5810dee83f76cdd287e7bd4f84))
* **deps:** update module github.com/prometheus/client_golang to v1.23.0 ([#103](https://github.com/davidborzek/docker-exporter/issues/103)) ([6dd1613](https://github.com/davidborzek/docker-exporter/commit/6dd161347e908374598ad0a2cef8d4fea78db7d6))
* **deps:** update module github.com/prometheus/client_golang to v1.23.2 ([#118](https://github.com/davidborzek/docker-exporter/issues/118)) ([b1dc38d](https://github.com/davidborzek/docker-exporter/commit/b1dc38d1cb66f9942c2abc981e3681214ce79317))
* **deps:** update module github.com/prometheus/client_golang to v1.24.0 ([#167](https://github.com/davidborzek/docker-exporter/issues/167)) ([b486636](https://github.com/davidborzek/docker-exporter/commit/b486636a3caee78de4b1a00d3e05befb6a0a4b06))
* **deps:** update module github.com/sirupsen/logrus to v1.9.4 ([#134](https://github.com/davidborzek/docker-exporter/issues/134)) ([c382a80](https://github.com/davidborzek/docker-exporter/commit/c382a80b7a912fbc64225067f17b76252b9444dd))
* **deps:** update module github.com/stretchr/testify to v1.10.0 ([#66](https://github.com/davidborzek/docker-exporter/issues/66)) ([8f26bf5](https://github.com/davidborzek/docker-exporter/commit/8f26bf5668806af63936a6fe6f100e5c27737abc))
* **deps:** update module github.com/stretchr/testify to v1.11.0 ([#114](https://github.com/davidborzek/docker-exporter/issues/114)) ([5d0ada2](https://github.com/davidborzek/docker-exporter/commit/5d0ada21adcd45d929ca7ce9be9538665f3023d5))
* **deps:** update module github.com/stretchr/testify to v1.11.1 ([#115](https://github.com/davidborzek/docker-exporter/issues/115)) ([c064150](https://github.com/davidborzek/docker-exporter/commit/c06415029fb57ffff5f53da5be9dd096830f8b4f))
* **deps:** update module github.com/urfave/cli to v3 ([#171](https://github.com/davidborzek/docker-exporter/issues/171)) ([716f3ec](https://github.com/davidborzek/docker-exporter/commit/716f3ecc1f3572f3cb5e1b8d89bf290b5a12e3f6))
* **deps:** update module github.com/urfave/cli/v2 to v2.27.4 ([cbb459e](https://github.com/davidborzek/docker-exporter/commit/cbb459e82f689090831d30713452fde4764d2695))
* **deps:** update module github.com/urfave/cli/v2 to v2.27.5 ([97e6562](https://github.com/davidborzek/docker-exporter/commit/97e656222ea20515be1e01154ba02d3860b5df7b))
* **deps:** update module github.com/urfave/cli/v2 to v2.27.6 ([#79](https://github.com/davidborzek/docker-exporter/issues/79)) ([65b4552](https://github.com/davidborzek/docker-exporter/commit/65b455209fe7c0288c5b9de228ecc542e9ae586b))
* **deps:** update module github.com/urfave/cli/v2 to v2.27.7 ([#98](https://github.com/davidborzek/docker-exporter/issues/98)) ([118f8e4](https://github.com/davidborzek/docker-exporter/commit/118f8e4b6470a547ca036cafaac1e061be6edcc2))
* **deps:** update module github.com/urfave/cli/v2 to v3 ([#80](https://github.com/davidborzek/docker-exporter/issues/80)) ([1c76c89](https://github.com/davidborzek/docker-exporter/commit/1c76c8979307912c1520cee3159efe0581dd5ba3))
* **deps:** update module github.com/urfave/cli/v3 to v3.1.1 ([#83](https://github.com/davidborzek/docker-exporter/issues/83)) ([31d5808](https://github.com/davidborzek/docker-exporter/commit/31d580858603474b2237f4eca2a29b9fe7b6be38))
* **deps:** update module github.com/urfave/cli/v3 to v3.10.0 ([#161](https://github.com/davidborzek/docker-exporter/issues/161)) ([c7c2e69](https://github.com/davidborzek/docker-exporter/commit/c7c2e691aec82f4200c88a48dcafbac4b36cabb6))
* **deps:** update module github.com/urfave/cli/v3 to v3.10.1 ([#163](https://github.com/davidborzek/docker-exporter/issues/163)) ([59887f5](https://github.com/davidborzek/docker-exporter/commit/59887f5060ae3b1cd78e81cdefc911210c46452e))
* **deps:** update module github.com/urfave/cli/v3 to v3.2.0 ([#86](https://github.com/davidborzek/docker-exporter/issues/86)) ([26b7c7c](https://github.com/davidborzek/docker-exporter/commit/26b7c7c107ff66b961f9044c6dac2e87db6fc2be))
* **deps:** update module github.com/urfave/cli/v3 to v3.3.1 ([#87](https://github.com/davidborzek/docker-exporter/issues/87)) ([df33693](https://github.com/davidborzek/docker-exporter/commit/df336931d99be72c4d74105ddbd57a6b221135a7))
* **deps:** update module github.com/urfave/cli/v3 to v3.3.2 ([#88](https://github.com/davidborzek/docker-exporter/issues/88)) ([b971248](https://github.com/davidborzek/docker-exporter/commit/b971248bb724778cd01a8bf582e5d3d3783e0913))
* **deps:** update module github.com/urfave/cli/v3 to v3.3.3 ([#91](https://github.com/davidborzek/docker-exporter/issues/91)) ([3a2ad94](https://github.com/davidborzek/docker-exporter/commit/3a2ad94f042289b0c1fecdf9458b252d84901c61))
* **deps:** update module github.com/urfave/cli/v3 to v3.3.8 ([#97](https://github.com/davidborzek/docker-exporter/issues/97)) ([75002f1](https://github.com/davidborzek/docker-exporter/commit/75002f1d085f8406e5a992c0328ad77299c8865f))
* **deps:** update module github.com/urfave/cli/v3 to v3.3.9 ([#107](https://github.com/davidborzek/docker-exporter/issues/107)) ([e1504d6](https://github.com/davidborzek/docker-exporter/commit/e1504d68a833c45da6a6b6ab082fd3cfb94a1c1e))
* **deps:** update module github.com/urfave/cli/v3 to v3.4.0 ([#108](https://github.com/davidborzek/docker-exporter/issues/108)) ([16f4754](https://github.com/davidborzek/docker-exporter/commit/16f4754e5eb6ecf41394df3029fb219c385f71b4))
* **deps:** update module github.com/urfave/cli/v3 to v3.4.1 ([#109](https://github.com/davidborzek/docker-exporter/issues/109)) ([433f6b3](https://github.com/davidborzek/docker-exporter/commit/433f6b3e458c23b04d10b1922d07e99573197015))
* **deps:** update module github.com/urfave/cli/v3 to v3.5.0 ([#124](https://github.com/davidborzek/docker-exporter/issues/124)) ([0000c94](https://github.com/davidborzek/docker-exporter/commit/0000c9458d5ea9b36e01014c6c95baa974025702))
* **deps:** update module github.com/urfave/cli/v3 to v3.6.0 ([#127](https://github.com/davidborzek/docker-exporter/issues/127)) ([6ff145a](https://github.com/davidborzek/docker-exporter/commit/6ff145a6ac5577cc4bacdbef71a22f296efc5f90))
* **deps:** update module github.com/urfave/cli/v3 to v3.6.1 ([#128](https://github.com/davidborzek/docker-exporter/issues/128)) ([f43355c](https://github.com/davidborzek/docker-exporter/commit/f43355cbbcb28d146918ee0002d6ee8e4dce71d6))
* **deps:** update module github.com/urfave/cli/v3 to v3.6.2 ([#137](https://github.com/davidborzek/docker-exporter/issues/137)) ([64782ba](https://github.com/davidborzek/docker-exporter/commit/64782bacd306e9ce6b29e8ea80bd044a258221c1))
* **deps:** update module github.com/urfave/cli/v3 to v3.7.0 ([#144](https://github.com/davidborzek/docker-exporter/issues/144)) ([1f8a55d](https://github.com/davidborzek/docker-exporter/commit/1f8a55d061ca63da6a86ab1c2a30b7ad75a9fc58))
* **deps:** update module github.com/urfave/cli/v3 to v3.8.0 ([#151](https://github.com/davidborzek/docker-exporter/issues/151)) ([64431b9](https://github.com/davidborzek/docker-exporter/commit/64431b9343ad6f2e4057ed62c831e2b280c2ed06))
* **deps:** update module github.com/urfave/cli/v3 to v3.9.0 ([#157](https://github.com/davidborzek/docker-exporter/issues/157)) ([81c5f31](https://github.com/davidborzek/docker-exporter/commit/81c5f31032865d01b2345d130f6f0215ee5f87e5))
* **deps:** update module github.com/urfave/cli/v3 to v3.9.1 ([#160](https://github.com/davidborzek/docker-exporter/issues/160)) ([3646ca1](https://github.com/davidborzek/docker-exporter/commit/3646ca19e7ff128563f06d65d127409614f858e1))
* **deps:** update module go.uber.org/mock to v0.5.0 ([496313f](https://github.com/davidborzek/docker-exporter/commit/496313fd71468070a666e7ca0c996090ba5449c7))
* **deps:** update module go.uber.org/mock to v0.5.1 ([#84](https://github.com/davidborzek/docker-exporter/issues/84)) ([8e1a4ae](https://github.com/davidborzek/docker-exporter/commit/8e1a4ae288012a9d4f68baedc5b02de7e874da0d))
* **deps:** update module go.uber.org/mock to v0.5.2 ([#89](https://github.com/davidborzek/docker-exporter/issues/89)) ([de356c2](https://github.com/davidborzek/docker-exporter/commit/de356c2479969159dcb0f9fa08fe6377cf44619b))
* **deps:** update module go.uber.org/mock to v0.6.0 ([#113](https://github.com/davidborzek/docker-exporter/issues/113)) ([90b50a2](https://github.com/davidborzek/docker-exporter/commit/90b50a21187d2cbdd247b96c840ade72d7c756e9))

## [0.3.0]

Baseline release documenting the current feature set:

- Prometheus exporter for Docker container metrics (CPU, memory, block I/O,
  network, pids, state, uptime, and container info).
- Optional bearer-token authentication for the metrics endpoint
  (`--auth-token`).
- Container exclusion via a configurable ignore label (`--ignore-label`,
  default `docker-exporter.ignore`).
- Configuration through flags and `DOCKER_EXPORTER_*` environment variables.
- Multi-arch container image (`linux/amd64`, `linux/arm64`).
