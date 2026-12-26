# Changelog

## [0.4.2](https://github.com/aws-contrib/aws-aurora/compare/v0.4.1...v0.4.2) (2026-12-26)


### Bug Fixes

* align CI/hygiene and resolve P0 bugs ([#219](https://github.com/aws-contrib/aws-aurora/issues/219)) ([7c5cb32](https://github.com/aws-contrib/aws-aurora/commit/7c5cb32c762fc08a6d3593ae58a647d6be2c2b30))
* **docker:** bump Dockerfile Go base image to golang:1.26 ([#221](https://github.com/aws-contrib/aws-aurora/issues/221)) ([19c8fb6](https://github.com/aws-contrib/aws-aurora/commit/19c8fb6b965472702a0480599a160bfba916ffa5))

## [0.4.1](https://github.com/aws-contrib/aws-aurora/compare/v0.4.0...v0.4.1) (2026-11-12)


### Bug Fixes

* **ci:** read APP_CLIENT_ID from vars ([94592cb](https://github.com/aws-contrib/aws-aurora/commit/94592cb87cd31ef5d96dd2fe6fece78a2df38873))

## [0.4.0](https://github.com/aws-contrib/aws-aurora/compare/v0.3.1...v0.4.0) (2026-11-07)


### Features

* **ci:** push the Nix build to Cachix, and merge with the App token ([#200](https://github.com/aws-contrib/aws-aurora/issues/200)) ([932b0da](https://github.com/aws-contrib/aws-aurora/commit/932b0da36ae8cca905e26277778a21939fc48aac))

## [0.3.1](https://github.com/aws-contrib/aws-aurora/compare/v0.3.0...v0.3.1) (2026-10-05)


### Bug Fixes

* **test:** implement pgx.Rows.TypeMap in the database fakes ([aef25b6](https://github.com/aws-contrib/aws-aurora/commit/aef25b6290ed352fc074adc32a989a1ad9f12d05))

## [0.3.0](https://github.com/aws-contrib/aws-aurora/compare/v0.2.2...v0.3.0) (2026-05-05)


### Features

* **cmd:** add wait functionality to migration status command ([c976480](https://github.com/aws-contrib/aws-aurora/commit/c9764804f17b3d367a0afd4bed64b6515327ce0a))
* **dev:** consolidate dependency management via nix ([4055c0d](https://github.com/aws-contrib/aws-aurora/commit/4055c0d5c860512edf7c6b1e5883178e249e7498))
* initial version of Aurora CLI ([a4aebc6](https://github.com/aws-contrib/aws-aurora/commit/a4aebc65f76f6479abddfd93c070b6329082909c))


### Bug Fixes

* add postCreateCommand to restore nix volume permissions ([f0571e3](https://github.com/aws-contrib/aws-aurora/commit/f0571e3b9a9392197f3718bea67a273083b7e720))
* **ci:** force-add coverage.svg which is listed in .gitignore ([d3bb718](https://github.com/aws-contrib/aws-aurora/commit/d3bb718b710fef7672ad22fdfb68d599abae15b6))
* **ci:** remove blank lines from ci.yml workflow ([1c20b8f](https://github.com/aws-contrib/aws-aurora/commit/1c20b8fa8bd9908b772d5ef932b63ae2d2e299fa))
* **ci:** remove redundant checkout that wiped coverage file before octocov ([36de923](https://github.com/aws-contrib/aws-aurora/commit/36de9238701dab67403bcbc0470d000165fc91d5))
* correct async index creation syntax in SQL migrations ([7e98d76](https://github.com/aws-contrib/aws-aurora/commit/7e98d761033c4894030c10548e98d4dc727bec19))
* **docker:** bump builder image to golang:1.25 to match go.mod requirement ([46cdff2](https://github.com/aws-contrib/aws-aurora/commit/46cdff26b30f666ec254f221b5a59111a0dd5109))
* **github:** correct action versions in update.yml ([e9d60c3](https://github.com/aws-contrib/aws-aurora/commit/e9d60c36d6a3bebc73eb4b4e6b69ec4466120b26))
* lower coverage threshold to 70% to match actual coverage ([3c6e186](https://github.com/aws-contrib/aws-aurora/commit/3c6e18629631a0268d49b8f8549a830a33def34d))
* use coverage.out consistent with octocov config ([e8943b6](https://github.com/aws-contrib/aws-aurora/commit/e8943b664e875a2504a6c6f7999d2458170fda8c))

## [0.2.2](https://github.com/aws-contrib/aws-aurora/compare/v0.2.1...v0.2.2) (2026-05-05)


### Bug Fixes

* **github:** correct action versions in update.yml ([e9d60c3](https://github.com/aws-contrib/aws-aurora/commit/e9d60c36d6a3bebc73eb4b4e6b69ec4466120b26))

## [0.2.1](https://github.com/aws-contrib/aws-aurora/compare/v0.2.0...v0.2.1) (2026-04-23)


### Bug Fixes

* add postCreateCommand to restore nix volume permissions ([f0571e3](https://github.com/aws-contrib/aws-aurora/commit/f0571e3b9a9392197f3718bea67a273083b7e720))
* lower coverage threshold to 70% to match actual coverage ([3c6e186](https://github.com/aws-contrib/aws-aurora/commit/3c6e18629631a0268d49b8f8549a830a33def34d))
* use coverage.out consistent with octocov config ([e8943b6](https://github.com/aws-contrib/aws-aurora/commit/e8943b664e875a2504a6c6f7999d2458170fda8c))

## [0.2.0](https://github.com/aws-contrib/aws-aurora/compare/v0.1.0...v0.2.0) (2026-03-11)


### Features

* **dev:** consolidate dependency management via nix ([4055c0d](https://github.com/aws-contrib/aws-aurora/commit/4055c0d5c860512edf7c6b1e5883178e249e7498))


### Bug Fixes

* **ci:** force-add coverage.svg which is listed in .gitignore ([d3bb718](https://github.com/aws-contrib/aws-aurora/commit/d3bb718b710fef7672ad22fdfb68d599abae15b6))
* **ci:** remove redundant checkout that wiped coverage file before octocov ([36de923](https://github.com/aws-contrib/aws-aurora/commit/36de9238701dab67403bcbc0470d000165fc91d5))
* **docker:** bump builder image to golang:1.25 to match go.mod requirement ([46cdff2](https://github.com/aws-contrib/aws-aurora/commit/46cdff26b30f666ec254f221b5a59111a0dd5109))

## [0.1.0](https://github.com/aws-contrib/aws-aurora/compare/v0.0.1...v0.1.0) (2026-03-07)


### Features

* **cmd:** add wait functionality to migration status command ([c976480](https://github.com/aws-contrib/aws-aurora/commit/c9764804f17b3d367a0afd4bed64b6515327ce0a))
* initial version of Aurora CLI ([a4aebc6](https://github.com/aws-contrib/aws-aurora/commit/a4aebc65f76f6479abddfd93c070b6329082909c))


### Bug Fixes

* correct async index creation syntax in SQL migrations ([7e98d76](https://github.com/aws-contrib/aws-aurora/commit/7e98d761033c4894030c10548e98d4dc727bec19))
