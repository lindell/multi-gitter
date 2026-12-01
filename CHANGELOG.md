# Changelog

## [0.65.0](https://github.com/lindell/multi-gitter/compare/v0.64.0...v0.65.0) (2026-12-01)


### Features

* support XDG Base Directory Specification for config location ([#633](https://github.com/lindell/multi-gitter/issues/633)) ([8705bbc](https://github.com/lindell/multi-gitter/commit/8705bbcea465d7e666ac626c5f58f1ce0b02f9cf))


### Bug Fixes

* replace deprecated Homebrew cask postflight with postflight_steps ([#648](https://github.com/lindell/multi-gitter/issues/648)) ([2204e16](https://github.com/lindell/multi-gitter/commit/2204e16193a76520c703668902be57dbae18fd69))


### Dependencies

* update go toolchain directive to v1.27.4 ([c2fe031](https://github.com/lindell/multi-gitter/commit/c2fe0319d699431c4ab5e1979a1032007b3f19cb))
* update module github.com/go-git/go-git/v5 to v5.19.3 ([b7b6acb](https://github.com/lindell/multi-gitter/commit/b7b6acb7b4e32a24dd3fe60c53c15ee1e452ddd7))
* update module golang.org/x/net to v0.62.0 ([510de88](https://github.com/lindell/multi-gitter/commit/510de88937b4c23990fb40aa2466a5faaa50b7d9))

## [0.64.0](https://github.com/lindell/multi-gitter/compare/v0.63.1...v0.64.0) (2026-10-22)


### Features

* map pull request labels to hashtags on the gerrit provider ([#631](https://github.com/lindell/multi-gitter/issues/631)) ([b57d63b](https://github.com/lindell/multi-gitter/commit/b57d63b3c513078f26dad5c1b341e9505e9cad23))


### Miscellaneous

* pin GoReleaser version to v2.18.0 ([#635](https://github.com/lindell/multi-gitter/issues/635)) ([a42f0e6](https://github.com/lindell/multi-gitter/commit/a42f0e69ef3d475d81b6172b25e1219e4824d909))
* remove deprecated cask url.verified param ([#636](https://github.com/lindell/multi-gitter/issues/636)) ([0b88f8f](https://github.com/lindell/multi-gitter/commit/0b88f8ffd2a295c84bf14b2e4a22befdc71afc5f))
* set toolchain to go1.27.3 ([#637](https://github.com/lindell/multi-gitter/issues/637)) ([51bdb3e](https://github.com/lindell/multi-gitter/commit/51bdb3e1b6ff73f91650f0858c907416598dda1e))


### Dependencies

* update module code.gitea.io/sdk/gitea to v0.25.1 ([8e46f55](https://github.com/lindell/multi-gitter/commit/8e46f556676cc03ce33982013c0696381513f8cb))
* update module github.com/andygrunwald/go-gerrit to v1.2.0 ([50731b8](https://github.com/lindell/multi-gitter/commit/50731b875fa7d31a45786d4447890f68894909b1))
* update module github.com/go-git/go-git/v5 to v5.19.0 [security] ([af9ea1a](https://github.com/lindell/multi-gitter/commit/af9ea1aa6c7e2eedf236c779e200222ccb980555))
* update module github.com/go-git/go-git/v5 to v5.19.1 [security] ([c9b4182](https://github.com/lindell/multi-gitter/commit/c9b41827a84f6c4c94e34f09853586114232ab35))
* update module github.com/go-git/go-git/v5 to v5.19.2 ([4a5cbb1](https://github.com/lindell/multi-gitter/commit/4a5cbb10f9aca5ffa52689a9fe8cf2ccf51af009))
* update module github.com/sirupsen/logrus to v1.10.2 ([857123f](https://github.com/lindell/multi-gitter/commit/857123f33d7a4053253a3e061d33cd9d1b6b67d4))
* update module gitlab.com/gitlab-org/api/client-go/v2 to v2.38.0 ([603173c](https://github.com/lindell/multi-gitter/commit/603173cf3907163e6f5c4633733e5b55a50ed917))
* update module gitlab.com/gitlab-org/api/client-go/v2 to v2.43.0 ([f9c9768](https://github.com/lindell/multi-gitter/commit/f9c9768162e0dd7f8aad371b4a9c825812f3d98d))
* update module gitlab.com/gitlab-org/api/client-go/v2 to v2.53.0 ([f0ff539](https://github.com/lindell/multi-gitter/commit/f0ff539465d8e7b7ef9007a72f9b833e2b7400c4))
* update module gitlab.com/gitlab-org/api/client-go/v2 to v2.60.0 ([b196909](https://github.com/lindell/multi-gitter/commit/b1969091a85c7d29bd193399871ccc1993e12267))
* update module gitlab.com/gitlab-org/api/client-go/v2 to v2.64.0 ([d41e3b6](https://github.com/lindell/multi-gitter/commit/d41e3b637da0d9acbd9d4964c871ad5e934bbaf2))
* update module golang.org/x/net to v0.56.0 ([55cdf48](https://github.com/lindell/multi-gitter/commit/55cdf48a8dde6af650f8f4ee975c9d812688a4b1))
* update module golang.org/x/net to v0.57.0 ([21c1227](https://github.com/lindell/multi-gitter/commit/21c1227dc5ad8a400ac955d8efafb1652bf7b8fd))
* update module golang.org/x/net to v0.58.0 ([18426c3](https://github.com/lindell/multi-gitter/commit/18426c31f737204998cc9d2ef446e948c68e1857))
* update module golang.org/x/net to v0.59.0 ([40bffd2](https://github.com/lindell/multi-gitter/commit/40bffd2deffe9d35470469385d4eef7f72d73ace))
* update module golang.org/x/oauth2 to v0.37.0 ([c0caf2e](https://github.com/lindell/multi-gitter/commit/c0caf2e099a95e0ca9cfe163afdb19307622d351))

## [0.63.1](https://github.com/lindell/multi-gitter/compare/v0.63.0...v0.63.1) (2026-05-10)


### Bug Fixes

* **gerrit:** use space instead of '+' as Gerrit query parameter separator ([#618](https://github.com/lindell/multi-gitter/issues/618)) ([8306bd6](https://github.com/lindell/multi-gitter/commit/8306bd628db2527fcad752534c4eb9b59ce5e67b))


### Dependencies

* update module code.gitea.io/sdk/gitea to v0.24.1 ([0d98069](https://github.com/lindell/multi-gitter/commit/0d98069b655e85d1e17a5af099a99bfe9e63093e))
* update module github.com/go-git/go-git/v5 to v5.17.1 [security] ([9e576d1](https://github.com/lindell/multi-gitter/commit/9e576d18f221c0a7a4f8595ac2b18eac47d1c179))
* update module github.com/go-git/go-git/v5 to v5.18.0 [security] ([20b9feb](https://github.com/lindell/multi-gitter/commit/20b9febab71eda362880663cad598b82b720a6bc))
* update module github.com/google/go-github/v70 to v85 ([#617](https://github.com/lindell/multi-gitter/issues/617)) ([dc9efcb](https://github.com/lindell/multi-gitter/commit/dc9efcb9bb03871693362ef2f52334b967589673))
* update module gitlab.com/gitlab-org/api/client-go to v1.46.0 ([e8fa53b](https://github.com/lindell/multi-gitter/commit/e8fa53beb5f63a061aee232cc86eef16bc398970))
* update module gitlab.com/gitlab-org/api/client-go to v2 ([#615](https://github.com/lindell/multi-gitter/issues/615)) ([ba939c6](https://github.com/lindell/multi-gitter/commit/ba939c6509220506050b9a3ae4760743402b28b1))
* update module golang.org/x/net to v0.52.0 ([8e8c178](https://github.com/lindell/multi-gitter/commit/8e8c17817f17f5cd2c8e98b45e38b2869dc3485c))
* update module golang.org/x/net to v0.53.0 ([063b47d](https://github.com/lindell/multi-gitter/commit/063b47db582ef8b35292f30314f442a5aa7c1cd5))
* update module golang.org/x/oauth2 to v0.36.0 ([5a3095f](https://github.com/lindell/multi-gitter/commit/5a3095fe3c7d7ba6a61fc7619c8e5983c1c8194e))

## [0.63.0](https://github.com/lindell/multi-gitter/compare/v0.62.0...v0.63.0) (2026-03-02)


### Features

* support push options ([#604](https://github.com/lindell/multi-gitter/issues/604)) ([85f6bc7](https://github.com/lindell/multi-gitter/commit/85f6bc71bd833d5f3f0028629bad563b1746ae16))


### Dependencies

* update module code.gitea.io/sdk/gitea to v0.23.2 ([cd6c048](https://github.com/lindell/multi-gitter/commit/cd6c048bb82eb6a1107d48590d9cd2b86ed891ef))
* update module github.com/go-git/go-git/v5 to v5.17.0 ([852782e](https://github.com/lindell/multi-gitter/commit/852782ecf9a07ecc52c377cfbcc2fe75f367525e))
* update module gitlab.com/gitlab-org/api/client-go to v1.44.0 ([2d48ac7](https://github.com/lindell/multi-gitter/commit/2d48ac76e739434ef92728b04c36ee3a7be6dc96))
* update module golang.org/x/net to v0.51.0 ([b75d44e](https://github.com/lindell/multi-gitter/commit/b75d44ee2e4c03e63d4066821d64bbdfb29b0959))
* update module golang.org/x/oauth2 to v0.35.0 ([33906a2](https://github.com/lindell/multi-gitter/commit/33906a2355f0c4a0112dc116f31556ff7865fe61))

## [0.62.0](https://github.com/lindell/multi-gitter/compare/v0.61.0...v0.62.0) (2026-02-25)


### Features

* **gerrit:** add support for specifying a list of repositories on the Gerrit platform ([#587](https://github.com/lindell/multi-gitter/issues/587)) ([7c8613c](https://github.com/lindell/multi-gitter/commit/7c8613c0122c14885ff59e6e1db46cd867956500))


### Bug Fixes

* update dependencies and improve script format error message ([#607](https://github.com/lindell/multi-gitter/issues/607)) ([ea64b67](https://github.com/lindell/multi-gitter/commit/ea64b67c5b8d2530ab5ee51a40be560c15856e09))


### Dependencies

* update module github.com/andygrunwald/go-gerrit to v1.1.1 ([b9161da](https://github.com/lindell/multi-gitter/commit/b9161da331a50f4924a1623c3cda9ad58f15c7e5))
* update module github.com/go-git/go-git/v5 to v5.16.4 ([dcb90c0](https://github.com/lindell/multi-gitter/commit/dcb90c0c547296875eb8b9f02a9caff8e10529a2))
* update module github.com/go-git/go-git/v5 to v5.16.5 [security] ([0a0b479](https://github.com/lindell/multi-gitter/commit/0a0b4790ed8904899a8d12ca99ea99b7e2f540bc))
* update module github.com/sirupsen/logrus to v1.9.4 ([a58ad1d](https://github.com/lindell/multi-gitter/commit/a58ad1dab42e765e1f0b8227dcd3804b4bb83b2e))
* update module github.com/spf13/cobra to v1.10.2 ([2967f1a](https://github.com/lindell/multi-gitter/commit/2967f1a9a0371af4ea6c86860b0ddd1214fe7eb2))
* update module golang.org/x/net to v0.47.0 ([89337a4](https://github.com/lindell/multi-gitter/commit/89337a441fd3b66455de078bfa3104516534e8f5))
* update module golang.org/x/net to v0.48.0 ([6701172](https://github.com/lindell/multi-gitter/commit/6701172aaff8823582c7e09db64decdb62d59a79))
* update module golang.org/x/net to v0.49.0 ([fb6bd69](https://github.com/lindell/multi-gitter/commit/fb6bd69089a66f3be8cc04257f9b01fed81c6e0d))
* update module golang.org/x/oauth2 to v0.33.0 ([c533b3b](https://github.com/lindell/multi-gitter/commit/c533b3bd8339ff328c9fdd7884e41666e13013aa))
* update module golang.org/x/oauth2 to v0.34.0 ([d73b452](https://github.com/lindell/multi-gitter/commit/d73b452901cddd7c287fe3c21a78fa3e215ef5d0))

## [0.61.0](https://github.com/lindell/multi-gitter/compare/v0.60.0...v0.61.0) (2025-11-27)


### Features

* add --manual-commit flag ([#552](https://github.com/lindell/multi-gitter/issues/552)) ([5ff3621](https://github.com/lindell/multi-gitter/commit/5ff3621112b4fef2d0a9a78ea95d57fd4ab77212))

## [0.60.0](https://github.com/lindell/multi-gitter/compare/v0.59.0...v0.60.0) (2025-11-16)


### Features

* add support for skip-repo, repo-include, repo-exclude to print command ([#589](https://github.com/lindell/multi-gitter/issues/589)) ([8e2c150](https://github.com/lindell/multi-gitter/commit/8e2c150e4a4023db018dcbe25ec1107c437398b9))
* **gerrit:** Replace hardcoded "master" with dynamic HEAD branch retrieval ([#586](https://github.com/lindell/multi-gitter/issues/586)) ([7e422c7](https://github.com/lindell/multi-gitter/commit/7e422c71ea16b4f699dbbcecf277062fbc8d3adf))


### Bug Fixes

* use double newline for separating commit title and body ([#591](https://github.com/lindell/multi-gitter/issues/591)) ([f6f3302](https://github.com/lindell/multi-gitter/commit/f6f33023db1be090978761aa9cc64b7ae671bba5))


### Dependencies

* update module code.gitea.io/sdk/gitea to v0.22.1 ([77a51e7](https://github.com/lindell/multi-gitter/commit/77a51e795be2ee94c6247505cd80c6af37ad56de))
* update module github.com/go-git/go-git/v5 to v5.16.3 ([beeb445](https://github.com/lindell/multi-gitter/commit/beeb445b5146b83bfa12c6b1606ca0a1fa603ca3))
* update module golang.org/x/net to v0.46.0 ([3468651](https://github.com/lindell/multi-gitter/commit/3468651447531a4b297cbc54f13b49c17b43a0c5))
* update module golang.org/x/oauth2 to v0.32.0 ([baff054](https://github.com/lindell/multi-gitter/commit/baff054454d335919bcd7130dc4d7ac60d5e1064))

## [0.59.0](https://github.com/lindell/multi-gitter/compare/v0.58.0...v0.59.0) (2025-10-06)


### Features

* support reading multiple configuration files ([#582](https://github.com/lindell/multi-gitter/issues/582)) ([9e25cec](https://github.com/lindell/multi-gitter/commit/9e25cec5f7f41daa44db8b140175d4fefd158b39))


### Miscellaneous

* add multi-gitter binary to gitignore ([ca8105f](https://github.com/lindell/multi-gitter/commit/ca8105f63d801eff826443ef581666054936daae))
* migrate to stable maps package ([#583](https://github.com/lindell/multi-gitter/issues/583)) ([8f47429](https://github.com/lindell/multi-gitter/commit/8f4742953400cd198c09337148cf46e5af3b84df))
* update go to 1.25.1 ([#581](https://github.com/lindell/multi-gitter/issues/581)) ([e17a460](https://github.com/lindell/multi-gitter/commit/e17a4608150713ac31dfc285871c4a28feb984af))


### Dependencies

* update module code.gitea.io/sdk/gitea to v0.22.0 ([#577](https://github.com/lindell/multi-gitter/issues/577)) ([a5db0c0](https://github.com/lindell/multi-gitter/commit/a5db0c04dc2bf7893f50ff6a2f6fc6ab0601ca39))
* update module github.com/ktrysmt/go-bitbucket to v0.9.87 ([4584835](https://github.com/lindell/multi-gitter/commit/45848351b06825440634c3c12c4615b237c456b7))
* update module github.com/spf13/cobra to v1.10.1 ([89b8ac9](https://github.com/lindell/multi-gitter/commit/89b8ac9a13add38a86f339a18cae40a6686b18a0))
* update module github.com/spf13/pflag to v1.0.10 ([5a124a8](https://github.com/lindell/multi-gitter/commit/5a124a8dc2b316c08b080a04c9dbb6d50444625f))
* update module github.com/spf13/viper to v1.21.0 ([94ea523](https://github.com/lindell/multi-gitter/commit/94ea523eb8bfe1b23c3043340f42d747a7373fa6))
* update module golang.org/x/net to v0.44.0 ([#578](https://github.com/lindell/multi-gitter/issues/578)) ([d26dde1](https://github.com/lindell/multi-gitter/commit/d26dde18adddd89ca1d5b3105ebf830308086668))
* update module golang.org/x/oauth2 to v0.31.0 ([#579](https://github.com/lindell/multi-gitter/issues/579)) ([433ffc9](https://github.com/lindell/multi-gitter/commit/433ffc9399a6f9df83f40289bb602482a5113815))

## [0.58.0](https://github.com/lindell/multi-gitter/compare/v0.57.1...v0.58.0) (2025-08-07)


### Features

* new SCM: gerrit ([#565](https://github.com/lindell/multi-gitter/issues/565)) ([90939a7](https://github.com/lindell/multi-gitter/commit/90939a71c798f51ffccffffe00304a059119eff4))


### Dependencies

* update golang.org/x/exp digest to 645b1fa ([b8cae5b](https://github.com/lindell/multi-gitter/commit/b8cae5b39fc08bf6fd2c5aed164061d72b0c214a))
* update golang.org/x/exp digest to 7e4ce0a ([22c7249](https://github.com/lindell/multi-gitter/commit/22c72494677bdb40917fcb72d9d433c84d295042))
* update golang.org/x/exp digest to b7579e2 ([f6d5351](https://github.com/lindell/multi-gitter/commit/f6d5351691ae1a3faa4de5d8b84b4b3a0b2d0e88))
* update module code.gitea.io/sdk/gitea to v0.21.0 ([3aedbec](https://github.com/lindell/multi-gitter/commit/3aedbeca95611058d9d3d87668703ef7514af6e1))
* update module github.com/go-git/go-git/v5 to v5.16.0 ([b38f4be](https://github.com/lindell/multi-gitter/commit/b38f4be11de057ca208326ea9e823aa3fb0bfaaa))
* update module github.com/go-git/go-git/v5 to v5.16.2 ([eae99e4](https://github.com/lindell/multi-gitter/commit/eae99e43eaedff79b59524b036f20114713f42cc))
* update module github.com/ktrysmt/go-bitbucket to v0.9.83 ([facc560](https://github.com/lindell/multi-gitter/commit/facc560bc4f16c149dc46ffabc52cbc18579fff2))
* update module github.com/ktrysmt/go-bitbucket to v0.9.85 ([d6feff2](https://github.com/lindell/multi-gitter/commit/d6feff20c009fd5b78cade9d6d44bc9e98934537))
* update module github.com/ktrysmt/go-bitbucket to v0.9.86 ([06d1583](https://github.com/lindell/multi-gitter/commit/06d158380d74700a8d08aba8636ff6d4ab87bcc5))
* update module github.com/spf13/pflag to v1.0.7 ([749a4e4](https://github.com/lindell/multi-gitter/commit/749a4e4fde294ff7b7fa2ea6be8913c1eea8b9f1))
* update module golang.org/x/oauth2 to v0.29.0 ([ced70f4](https://github.com/lindell/multi-gitter/commit/ced70f457a6a71f64f5eab4062d70070bcc0adaa))
* update module golang.org/x/oauth2 to v0.30.0 ([7e1084a](https://github.com/lindell/multi-gitter/commit/7e1084aab2cc0035103f008b9ffb123b5b1ffdca))

## [0.57.1](https://github.com/lindell/multi-gitter/compare/v0.57.0...v0.57.1) (2025-04-23)


### Bug Fixes

* api-push now includes path for additions ([#557](https://github.com/lindell/multi-gitter/issues/557)) ([6911474](https://github.com/lindell/multi-gitter/commit/6911474ba3f5be266b6d754926e46aa17b09e97c))
* fixed problem when both additions and deletions were present with --api-push ([#558](https://github.com/lindell/multi-gitter/issues/558)) ([94902f0](https://github.com/lindell/multi-gitter/commit/94902f0f356e67ffc859d8b9b3a3e9d6d5539a33))

## [0.57.0](https://github.com/lindell/multi-gitter/compare/v0.56.0...v0.57.0) (2025-04-02)


### Features

* add api-push ([#548](https://github.com/lindell/multi-gitter/issues/548)) ([70d7bc7](https://github.com/lindell/multi-gitter/commit/70d7bc7a4adec04b51cb741d1206867b33941d4a))


### Dependencies

* update golang.org/x/exp digest to 054e65f ([e32debc](https://github.com/lindell/multi-gitter/commit/e32debc490491073ba53e4917ad235d8ac6a9ce0))
* update module github.com/go-git/go-git/v5 to v5.14.0 ([dc9a8a4](https://github.com/lindell/multi-gitter/commit/dc9a8a41751b2b8490854d2999249c5304c3d94f))
* update module github.com/google/go-github/v68 to v69 ([#539](https://github.com/lindell/multi-gitter/issues/539)) ([51c6779](https://github.com/lindell/multi-gitter/commit/51c6779ac89d9d35a6d69bf149fc1a3c8191df5e))
* update module github.com/google/go-github/v69 to v70 ([#546](https://github.com/lindell/multi-gitter/issues/546)) ([9f672f9](https://github.com/lindell/multi-gitter/commit/9f672f9f9960c3b1ac6101ae19b49d213d0d8a19))
* update module github.com/spf13/cobra to v1.9.1 ([37bd4cb](https://github.com/lindell/multi-gitter/commit/37bd4cba4274176c00757d58e8439a963d5426c7))
* update module github.com/spf13/viper to v1.20.1 ([74b8ce8](https://github.com/lindell/multi-gitter/commit/74b8ce80e08d0a1c9943208ee52d5661256f18e2))
* update module golang.org/x/oauth2 to v0.27.0 ([b829f13](https://github.com/lindell/multi-gitter/commit/b829f13cfd7b394c1863beda20f30297cb7a677e))
* update module golang.org/x/oauth2 to v0.28.0 ([0e96e75](https://github.com/lindell/multi-gitter/commit/0e96e755a8c3d00a77565a88fc2989fa5a06c54f))

## [0.56.0](https://github.com/lindell/multi-gitter/compare/v0.55.1...v0.56.0) (2025-02-28)


### Features

* log stdout/err of cmdgit executions as Trace level ([#538](https://github.com/lindell/multi-gitter/issues/538)) ([771c8fd](https://github.com/lindell/multi-gitter/commit/771c8fd4bbe10bb0f4d3c2398fd45c2b45783aad))


### Dependencies

* update golang.org/x/exp digest to e0ece0d ([ac8651a](https://github.com/lindell/multi-gitter/commit/ac8651accd4acc961835aaa327418dd23e4300ae))
* update module code.gitea.io/sdk/gitea to v0.20.0 ([10a147d](https://github.com/lindell/multi-gitter/commit/10a147dbe64174899d03979422a43cb03800ce39))
* update module github.com/go-git/go-git/v5 to v5.13.2 ([9deab1b](https://github.com/lindell/multi-gitter/commit/9deab1b0d97986dae295c7ef88b65d405d034c8c))
* update module github.com/spf13/pflag to v1.0.6 ([383b00f](https://github.com/lindell/multi-gitter/commit/383b00fe837a8bbde7ac29ea904a07416a3350ce))
* update module golang.org/x/oauth2 to v0.25.0 ([cc52888](https://github.com/lindell/multi-gitter/commit/cc52888f758ba97a3de2f578a45a27b603d6d0fa))

## [0.55.1](https://github.com/lindell/multi-gitter/compare/v0.55.0...v0.55.1) (2025-01-23)


### Bug Fixes

* retry GraphQL calls the same way for v3 API calls ([#524](https://github.com/lindell/multi-gitter/issues/524)) ([6a31f13](https://github.com/lindell/multi-gitter/commit/6a31f13e015d1f560b90c5e50cfc936a69f9f8df))
* use http logger for BitBucket cloud ([#528](https://github.com/lindell/multi-gitter/issues/528)) ([4fb9e1e](https://github.com/lindell/multi-gitter/commit/4fb9e1e0cd396920ef05099aaeea6327f4df3bfe))

## [0.55.0](https://github.com/lindell/multi-gitter/compare/v0.54.1...v0.55.0) (2025-01-01)


### Features

* update to Go 1.23 ([#519](https://github.com/lindell/multi-gitter/issues/519)) ([f3eda84](https://github.com/lindell/multi-gitter/commit/f3eda84dc9168c3190e37b3f3ddd2f1099127095))


### Bug Fixes

* print most things to stderr instead of stdout ([#515](https://github.com/lindell/multi-gitter/issues/515)) ([445a6a6](https://github.com/lindell/multi-gitter/commit/445a6a647fb1538c4ed062420d3c15ea03452952))
* sort errors before printing them ([#520](https://github.com/lindell/multi-gitter/issues/520)) ([cacc03b](https://github.com/lindell/multi-gitter/commit/cacc03bc29ce9a7c9c25d39bc5a0d0247c42784f))
* warn users of overlapping repositories with orgs/users/etc. ([#511](https://github.com/lindell/multi-gitter/issues/511)) ([7498be2](https://github.com/lindell/multi-gitter/commit/7498be27cfa320447fbcc2df88dfbe0d446ceecc))


### Dependencies

* update dependency go to v1.23.3 ([1bf47f0](https://github.com/lindell/multi-gitter/commit/1bf47f084731ab25c28632222f0ffb022491290e))
* update golang.org/x/exp digest to 2d47ceb ([2e18e85](https://github.com/lindell/multi-gitter/commit/2e18e852d5afccfe0877f69e1d072d8b556321d0))
* update golang.org/x/exp digest to b2144cd ([1cf207d](https://github.com/lindell/multi-gitter/commit/1cf207d82d87a2bcc912248ccf5cfeb1d14fe9d5))
* update module github.com/go-git/go-git/v5 to v5.13.0 ([d90c167](https://github.com/lindell/multi-gitter/commit/d90c16708e933d4f7ca78042bc600c62cbedcde5))
* update module github.com/google/go-github/v66 to v67 ([#513](https://github.com/lindell/multi-gitter/issues/513)) ([39e5f9f](https://github.com/lindell/multi-gitter/commit/39e5f9ff12ac5549b6bf5cb38175171a87a272f7))
* update module github.com/google/go-github/v67 to v68 ([#521](https://github.com/lindell/multi-gitter/issues/521)) ([caa95ce](https://github.com/lindell/multi-gitter/commit/caa95ceeacafb8356dd861db7b201b7e3340d543))
* update module github.com/stretchr/testify to v1.10.0 ([0614f40](https://github.com/lindell/multi-gitter/commit/0614f40a1b8a7b46efb83c7f0554cf7059b50eef))
* update module github.com/xanzy/go-gitlab to v0.114.0 ([ddde5f1](https://github.com/lindell/multi-gitter/commit/ddde5f149cc8a262670e14382c8179b22473d86e))
* update module github.com/xanzy/go-gitlab to v0.115.0 ([cfef7a2](https://github.com/lindell/multi-gitter/commit/cfef7a26f672f1c1acc5170184aeb76bab9a7f8f))
* update module golang.org/x/oauth2 to v0.24.0 ([b5d20dc](https://github.com/lindell/multi-gitter/commit/b5d20dcd9393236388e21ef5bd89e06d070f1ef9))

## [0.54.1](https://github.com/lindell/multi-gitter/compare/v0.54.0...v0.54.1) (2024-11-21)


### Bug Fixes

* make sure go-releaser uses right version ([28b7391](https://github.com/lindell/multi-gitter/commit/28b73911659aa56f11016d1dcceea9dfb020c1eb))

## [0.54.0](https://github.com/lindell/multi-gitter/compare/v0.53.1...v0.54.0) (2024-11-20)


### Features

* support for bitbucket workspace token authentication ([#508](https://github.com/lindell/multi-gitter/issues/508)) ([b9ddafa](https://github.com/lindell/multi-gitter/commit/b9ddafa4dd523a0f8e1e9cc894079f35013c14be))


### Bug Fixes

* minor improvements to documentation ([#502](https://github.com/lindell/multi-gitter/issues/502)) ([bef1ca5](https://github.com/lindell/multi-gitter/commit/bef1ca5df01c3822925720587fd6a6b887814259))


### Dependencies

* update dependency go to v1.23.2 ([30f33e3](https://github.com/lindell/multi-gitter/commit/30f33e334a29a2489b823faee2686517efb4474c))
* update github.com/gfleury/go-bitbucket-v1 digest to df385ef ([fb4f99a](https://github.com/lindell/multi-gitter/commit/fb4f99aab75850b0c3f6c1a39d55db63bfba495c))
* update golang.org/x/exp digest to 701f63a ([a423f69](https://github.com/lindell/multi-gitter/commit/a423f6958f966e7f3c723ee2ed804c312ca93bb9))
* update golang.org/x/exp digest to f66d83c ([b08d71a](https://github.com/lindell/multi-gitter/commit/b08d71a0057ef8258099479886a6cbaa16de57e6))
* update module github.com/google/go-github/v64 to v66 ([#507](https://github.com/lindell/multi-gitter/issues/507)) ([76feb96](https://github.com/lindell/multi-gitter/commit/76feb96bcaf19e15a8f210d907f68c55562cc77a))
* update module github.com/ktrysmt/go-bitbucket to v0.9.81 ([784f2b8](https://github.com/lindell/multi-gitter/commit/784f2b8e5ec22c98b7b2419f68ec92c183d70c88))
* update module github.com/xanzy/go-gitlab to v0.109.0 ([9784cf9](https://github.com/lindell/multi-gitter/commit/9784cf918f454e10773548103111bbc15a5a57f2))
* update module github.com/xanzy/go-gitlab to v0.112.0 ([37b2583](https://github.com/lindell/multi-gitter/commit/37b2583171d5d865fcbf5eeb52e9dfc29cf48666))
* update module golang.org/x/oauth2 to v0.23.0 ([7f88742](https://github.com/lindell/multi-gitter/commit/7f887425b44c6bda355db2f627c64ad930f91d2e))

## [0.53.1](https://github.com/lindell/multi-gitter/compare/v0.53.0...v0.53.1) (2024-09-09)


### Dependencies

* update github.com/gfleury/go-bitbucket-v1 digest to a3031aa ([e97338c](https://github.com/lindell/multi-gitter/commit/e97338c5f90d1587e6a22dcd4e2944554b9bb092))
* update golang.org/x/exp digest to 9b4947d ([e2c0dd8](https://github.com/lindell/multi-gitter/commit/e2c0dd8cf856c9eb2396c58d83bac7775441d091))
* update module github.com/google/go-github/v63 to v64 ([#501](https://github.com/lindell/multi-gitter/issues/501)) ([051d4bf](https://github.com/lindell/multi-gitter/commit/051d4bf1381bad758f4b319d067692f4c2dfbcaf))
* update module github.com/xanzy/go-gitlab to v0.108.0 ([a48a749](https://github.com/lindell/multi-gitter/commit/a48a74913b7981c734c0819e5f9b6c8328827b4d))
* update module golang.org/x/oauth2 to v0.22.0 ([5f11b7c](https://github.com/lindell/multi-gitter/commit/5f11b7c472ea26efd95ba852b8fb78bc74c600e9))

## [0.53.0](https://github.com/lindell/multi-gitter/compare/v0.52.1...v0.53.0) (2024-08-06)


### Features

* adding bitbucket cloud support ([#479](https://github.com/lindell/multi-gitter/issues/479)) ([cbe65fa](https://github.com/lindell/multi-gitter/commit/cbe65fa747552883afa2776be8bc216828b9e4e2))


### Dependencies

* update golang.org/x/exp digest to 8a7402a ([2bceed5](https://github.com/lindell/multi-gitter/commit/2bceed5bb5aaec96821a657002bb3e4ff6548a37))
* update module code.gitea.io/sdk/gitea to v0.19.0 ([769d20e](https://github.com/lindell/multi-gitter/commit/769d20e4724efcb3ead9fd52c51b4bc2a7057356))
* update module github.com/google/go-github/v59 to v63 ([#497](https://github.com/lindell/multi-gitter/issues/497)) ([05c819f](https://github.com/lindell/multi-gitter/commit/05c819f994d97a5ea2868d39c640cd02ade6c934))
* update module github.com/xanzy/go-gitlab to v0.107.0 ([c1be1eb](https://github.com/lindell/multi-gitter/commit/c1be1eb511ae4872ece9d94819ea6551be2c47c7))

## [0.52.1](https://github.com/lindell/multi-gitter/compare/v0.52.1...v0.52.1) (2024-07-02)


### Bug Fixes

* accept capital chars in run command ([#488](https://github.com/lindell/multi-gitter/issues/488)) ([6a9ad1b](https://github.com/lindell/multi-gitter/commit/6a9ad1b82f69c3408ee3642c2cb50cc7f99ae924))
* **github:** include draft PR status to when updating PR ([#478](https://github.com/lindell/multi-gitter/issues/478)) ([bef2b44](https://github.com/lindell/multi-gitter/commit/bef2b443f85257df8c7d91cdfbf6a0a0f3772941))
* **release:** goreleaser config ([#490](https://github.com/lindell/multi-gitter/issues/490)) ([4491a1a](https://github.com/lindell/multi-gitter/commit/4491a1a3734767cd99d7845ba8fe8462baad5d76))


### Miscellaneous

* **master:** release 0.52.1 ([#480](https://github.com/lindell/multi-gitter/issues/480)) ([206b6b4](https://github.com/lindell/multi-gitter/commit/206b6b459a5ae618c3acb14f538130a1e8507210))
* **tmp:** fix go-releaser version and changelog ([29226d3](https://github.com/lindell/multi-gitter/commit/29226d39bc5efd994a63fc3d0392732106aea997))


### Dependencies

* update golang.org/x/exp digest to 7f521ea ([5e45ec3](https://github.com/lindell/multi-gitter/commit/5e45ec350066b826db8fc0c836d159ffdefa60d3))
* update module github.com/spf13/cobra to v1.8.1 ([a4f429f](https://github.com/lindell/multi-gitter/commit/a4f429ffdb238c35af37ae8af097d04e999a6e55))
* update module github.com/spf13/viper to v1.19.0 ([934a1df](https://github.com/lindell/multi-gitter/commit/934a1df68417d53d68ae5564c5b8e883e562648c))
* update module github.com/xanzy/go-gitlab to v0.105.0 ([4bcbe9c](https://github.com/lindell/multi-gitter/commit/4bcbe9caa5aec9ea71f5b9d35149e0646a204037))
* update module github.com/xanzy/go-gitlab to v0.106.0 ([c63b8b6](https://github.com/lindell/multi-gitter/commit/c63b8b6527eb9173f54788cbec4cedacd96e762b))
* update module golang.org/x/oauth2 to v0.20.0 ([d1876a6](https://github.com/lindell/multi-gitter/commit/d1876a6acb510d7a9af9543e97a728addeab6277))
* update module golang.org/x/oauth2 to v0.21.0 ([f970bf2](https://github.com/lindell/multi-gitter/commit/f970bf292a6afc62df05c92037d91329b01269d9))

## [0.52.1](https://github.com/lindell/multi-gitter/compare/v0.52.0...v0.52.1) (2024-07-01)


### Bug Fixes

* accept capital chars in run command ([#488](https://github.com/lindell/multi-gitter/issues/488)) ([6a9ad1b](https://github.com/lindell/multi-gitter/commit/6a9ad1b82f69c3408ee3642c2cb50cc7f99ae924))
* **github:** include draft PR status to when updating PR ([#478](https://github.com/lindell/multi-gitter/issues/478)) ([bef2b44](https://github.com/lindell/multi-gitter/commit/bef2b443f85257df8c7d91cdfbf6a0a0f3772941))


### Dependencies

* update golang.org/x/exp digest to 7f521ea ([5e45ec3](https://github.com/lindell/multi-gitter/commit/5e45ec350066b826db8fc0c836d159ffdefa60d3))
* update module github.com/spf13/cobra to v1.8.1 ([a4f429f](https://github.com/lindell/multi-gitter/commit/a4f429ffdb238c35af37ae8af097d04e999a6e55))
* update module github.com/spf13/viper to v1.19.0 ([934a1df](https://github.com/lindell/multi-gitter/commit/934a1df68417d53d68ae5564c5b8e883e562648c))
* update module github.com/xanzy/go-gitlab to v0.105.0 ([4bcbe9c](https://github.com/lindell/multi-gitter/commit/4bcbe9caa5aec9ea71f5b9d35149e0646a204037))
* update module github.com/xanzy/go-gitlab to v0.106.0 ([c63b8b6](https://github.com/lindell/multi-gitter/commit/c63b8b6527eb9173f54788cbec4cedacd96e762b))
* update module golang.org/x/oauth2 to v0.20.0 ([d1876a6](https://github.com/lindell/multi-gitter/commit/d1876a6acb510d7a9af9543e97a728addeab6277))
* update module golang.org/x/oauth2 to v0.21.0 ([f970bf2](https://github.com/lindell/multi-gitter/commit/f970bf292a6afc62df05c92037d91329b01269d9))

## [0.52.0](https://github.com/lindell/multi-gitter/compare/v0.51.0...v0.52.0) (2024-05-04)


### Features

* add ability to configure repository clone directory ([#366](https://github.com/lindell/multi-gitter/issues/366)) ([6345c6b](https://github.com/lindell/multi-gitter/commit/6345c6b0064a9df81cfee5a7106e190169fa2523))


### Dependencies

* update golang.org/x/exp digest to a685a6e ([cc21b76](https://github.com/lindell/multi-gitter/commit/cc21b769f8b1293d37fd329683027871de90dcca))
* update golang.org/x/exp digest to fe59bbe ([32ff1ed](https://github.com/lindell/multi-gitter/commit/32ff1edfa5e716d2c463129b1002ad8866db37e4))
* update module code.gitea.io/sdk/gitea to v0.18.0 ([42f4451](https://github.com/lindell/multi-gitter/commit/42f4451381a80ae3234558e0bb9d48282fa4c15f))
* update module github.com/go-git/go-git/v5 to v5.12.0 ([eb3810a](https://github.com/lindell/multi-gitter/commit/eb3810aa42f51e65376ba8e95ab5cc1010a22cfd))
* update module github.com/xanzy/go-gitlab to v0.103.0 ([4082500](https://github.com/lindell/multi-gitter/commit/408250009597d9ec35cba2eda3e717e87f1bb67b))
* update module golang.org/x/oauth2 to v0.19.0 ([b556a44](https://github.com/lindell/multi-gitter/commit/b556a44cb772f3139ad806df40619cbc65f50c91))

## [0.51.0](https://github.com/lindell/multi-gitter/compare/v0.50.1...v0.51.0) (2024-03-14)


### Features

* --push-only flag to allow developers to only push without creating a PR ([#466](https://github.com/lindell/multi-gitter/issues/466)) ([76dcabd](https://github.com/lindell/multi-gitter/commit/76dcabda33d11ff40dcdf31cd296b64a472587ad))


### Miscellaneous

* **deps:** bump google.golang.org/protobuf from 1.31.0 to 1.33.0 ([#467](https://github.com/lindell/multi-gitter/issues/467)) ([beff881](https://github.com/lindell/multi-gitter/commit/beff8810075a77682d189c62cc49c15f98f65c0f))


### Dependencies

* update golang.org/x/exp digest to 814bf88 ([a393e22](https://github.com/lindell/multi-gitter/commit/a393e2280ebdb737faf7de273ce9fce3ccaeaa0a))
* update module github.com/google/go-github/v58 to v59 ([#465](https://github.com/lindell/multi-gitter/issues/465)) ([a572c31](https://github.com/lindell/multi-gitter/commit/a572c31247985e0c114faad9d21ffc49259a7be2))
* update module github.com/xanzy/go-gitlab to v0.98.0 ([60e218d](https://github.com/lindell/multi-gitter/commit/60e218d75726b9c6b8a0a574c7c3b5de2f8035f0))
* update module golang.org/x/oauth2 to v0.17.0 ([28f6a82](https://github.com/lindell/multi-gitter/commit/28f6a82be47bb286395078c28b626cb783cb9a93))

## [0.50.1](https://github.com/lindell/multi-gitter/compare/v0.50.0...v0.50.1) (2024-02-21)


### Bug Fixes

* **github:** team reviewers no set without also setting reviewers ([#461](https://github.com/lindell/multi-gitter/issues/461)) ([edf8735](https://github.com/lindell/multi-gitter/commit/edf873526f92109132271e326cd366738fb61ece))

## [0.50.0](https://github.com/lindell/multi-gitter/compare/v0.49.1...v0.50.0) (2024-02-03)


### Features

* when using replace strategy also update PR ([#368](https://github.com/lindell/multi-gitter/issues/368)) ([3f2d821](https://github.com/lindell/multi-gitter/commit/3f2d8219b8a8cb62a027966f3dd796d63b6f0726))


### Dependencies

* update github.com/cloudflare/circl from 1.3.3 to 1.3.7 ([#451](https://github.com/lindell/multi-gitter/issues/451)) ([09b1ed8](https://github.com/lindell/multi-gitter/commit/09b1ed88dbd8aad62ed1cb18a255e2af32269a93))
* update github.com/gfleury/go-bitbucket-v1 digest to 0b41d78 ([0fb5cdb](https://github.com/lindell/multi-gitter/commit/0fb5cdba8ecfdd54b47f2fc9556092242f8e8902))
* update golang.org/x/exp digest to 1b97071 ([fbb68c2](https://github.com/lindell/multi-gitter/commit/fbb68c28f5422da08eee3c41e9ea5c466cf475e7))
* update module code.gitea.io/sdk/gitea to v0.17.1 ([6922222](https://github.com/lindell/multi-gitter/commit/692222204b02292d205a522962a397575ca55ebc))
* update module github.com/google/go-github/v57 to v58 ([#458](https://github.com/lindell/multi-gitter/issues/458)) ([281f130](https://github.com/lindell/multi-gitter/commit/281f130aea48d6dc463b2c87d3cd4272371fdd77))
* update module github.com/xanzy/go-gitlab to v0.96.0 ([51e5dd0](https://github.com/lindell/multi-gitter/commit/51e5dd018b7788987b83f965b18ebfc882c64e8d))
* update module golang.org/x/oauth2 to v0.16.0 ([5b76dad](https://github.com/lindell/multi-gitter/commit/5b76dadd6aa377fc4ae94f64e22cd613315b3794))

## [0.49.1](https://github.com/lindell/multi-gitter/compare/v0.49.1...v0.49.1) (2024-01-06)


### Bug Fixes

* cmdgit BranchExist should match full branch name ([#433](https://github.com/lindell/multi-gitter/issues/433)) ([c7a6e69](https://github.com/lindell/multi-gitter/commit/c7a6e69aafb87efafa25248c73d7afa1a8ee76ac))


### Dependencies

* update golang.org/x/exp digest to 02704c9 ([f7e273e](https://github.com/lindell/multi-gitter/commit/f7e273e6ebf4ee52d16e76e8472de87eb9c3a52e))
* update golang.org/x/exp digest to 6522937 ([cab859f](https://github.com/lindell/multi-gitter/commit/cab859fdb40c181e9b1dc58448290eec800f6aae))
* update module code.gitea.io/sdk/gitea to v0.17.0 ([3949d2f](https://github.com/lindell/multi-gitter/commit/3949d2f4a3d7f315ca48a6c8c18910a1bcce3443))
* update module github.com/go-git/go-git/v5 to v5.10.1 ([40f62a1](https://github.com/lindell/multi-gitter/commit/40f62a11cacfd429e232451aeab9e11825de9ce3))
* update module github.com/go-git/go-git/v5 to v5.11.0 [security] ([5fef1cc](https://github.com/lindell/multi-gitter/commit/5fef1ccc936c2d6f31a8d4ae7ac0ebed6409f2c1))
* update module github.com/google/go-github/v56 to v57 ([#445](https://github.com/lindell/multi-gitter/issues/445)) ([28a3279](https://github.com/lindell/multi-gitter/commit/28a32793edd1c63bb66b2008ef333f2f7b31c07b))
* update module github.com/spf13/cobra to v1.8.0 ([f976ac2](https://github.com/lindell/multi-gitter/commit/f976ac2d91254e92f5e937f9e0fad99802b8ce79))
* update module github.com/spf13/viper to v1.18.2 ([29a205e](https://github.com/lindell/multi-gitter/commit/29a205e9db876a0baf6091415f47085bb2876b5e))
* update module github.com/xanzy/go-gitlab to v0.94.0 ([38666d9](https://github.com/lindell/multi-gitter/commit/38666d9b5ae79783ea161a20ad566480e5c1b23a))
* update module github.com/xanzy/go-gitlab to v0.95.2 ([#446](https://github.com/lindell/multi-gitter/issues/446)) ([61f0110](https://github.com/lindell/multi-gitter/commit/61f0110512e4ff464315e3791e6393e62830f112))
* update module golang.org/x/oauth2 to v0.15.0 ([3874ccb](https://github.com/lindell/multi-gitter/commit/3874ccb93ab76c3a2724358f825880b750a5dbea))


### Miscellaneous

* **master:** release 0.49.0 ([#428](https://github.com/lindell/multi-gitter/issues/428)) ([89ef3b7](https://github.com/lindell/multi-gitter/commit/89ef3b77e51433735e667d0953c696b724f81b6f))
* **master:** release 0.49.1 ([#434](https://github.com/lindell/multi-gitter/issues/434)) ([1693f01](https://github.com/lindell/multi-gitter/commit/1693f018a8ea273e3787b9d4e4606dc6a2f2a860))

## [0.49.1](https://github.com/lindell/multi-gitter/compare/v0.49.0...v0.49.1) (2024-01-05)


### Bug Fixes

* cmdgit BranchExist should match full branch name ([#433](https://github.com/lindell/multi-gitter/issues/433)) ([c7a6e69](https://github.com/lindell/multi-gitter/commit/c7a6e69aafb87efafa25248c73d7afa1a8ee76ac))


### Dependencies

* update golang.org/x/exp digest to 02704c9 ([f7e273e](https://github.com/lindell/multi-gitter/commit/f7e273e6ebf4ee52d16e76e8472de87eb9c3a52e))
* update golang.org/x/exp digest to 6522937 ([cab859f](https://github.com/lindell/multi-gitter/commit/cab859fdb40c181e9b1dc58448290eec800f6aae))
* update module code.gitea.io/sdk/gitea to v0.17.0 ([3949d2f](https://github.com/lindell/multi-gitter/commit/3949d2f4a3d7f315ca48a6c8c18910a1bcce3443))
* update module github.com/go-git/go-git/v5 to v5.10.1 ([40f62a1](https://github.com/lindell/multi-gitter/commit/40f62a11cacfd429e232451aeab9e11825de9ce3))
* update module github.com/go-git/go-git/v5 to v5.11.0 [security] ([5fef1cc](https://github.com/lindell/multi-gitter/commit/5fef1ccc936c2d6f31a8d4ae7ac0ebed6409f2c1))
* update module github.com/google/go-github/v56 to v57 ([#445](https://github.com/lindell/multi-gitter/issues/445)) ([28a3279](https://github.com/lindell/multi-gitter/commit/28a32793edd1c63bb66b2008ef333f2f7b31c07b))
* update module github.com/spf13/cobra to v1.8.0 ([f976ac2](https://github.com/lindell/multi-gitter/commit/f976ac2d91254e92f5e937f9e0fad99802b8ce79))
* update module github.com/spf13/viper to v1.18.2 ([29a205e](https://github.com/lindell/multi-gitter/commit/29a205e9db876a0baf6091415f47085bb2876b5e))
* update module github.com/xanzy/go-gitlab to v0.94.0 ([38666d9](https://github.com/lindell/multi-gitter/commit/38666d9b5ae79783ea161a20ad566480e5c1b23a))
* update module github.com/xanzy/go-gitlab to v0.95.2 ([#446](https://github.com/lindell/multi-gitter/issues/446)) ([61f0110](https://github.com/lindell/multi-gitter/commit/61f0110512e4ff464315e3791e6393e62830f112))
* update module golang.org/x/oauth2 to v0.15.0 ([3874ccb](https://github.com/lindell/multi-gitter/commit/3874ccb93ab76c3a2724358f825880b750a5dbea))

## [0.49.0](https://github.com/lindell/multi-gitter/compare/v0.48.2...v0.49.0) (2023-11-09)


### Features

* add repo-include and repo-exclude options ([#426](https://github.com/lindell/multi-gitter/issues/426)) ([faf0092](https://github.com/lindell/multi-gitter/commit/faf0092a4c5411420f721973595588f6303253da))
* **github:** use code search to select repositories ([#399](https://github.com/lindell/multi-gitter/issues/399)) ([d8b75f4](https://github.com/lindell/multi-gitter/commit/d8b75f4ed173c2389dcb3dd89a4213fd8ce78f42))

## [0.48.2](https://github.com/lindell/multi-gitter/compare/v0.48.1...v0.48.2) (2023-11-04)


### Bug Fixes

* **typo:** fixed panicked typo ([#423](https://github.com/lindell/multi-gitter/issues/423)) ([9b5774a](https://github.com/lindell/multi-gitter/commit/9b5774ad8e95f849d9af0b76a58183c7bbdf0462))

## [0.48.1](https://github.com/lindell/multi-gitter/compare/v0.48.0...v0.48.1) (2023-11-02)


### Bug Fixes

* mitigated script injection in test install action ([#404](https://github.com/lindell/multi-gitter/issues/404)) ([f77ef91](https://github.com/lindell/multi-gitter/commit/f77ef91416f3b13080372bb00831824eea37c130))


### Dependencies

* update github.com/gfleury/go-bitbucket-v1 digest to 6e30c57 ([#382](https://github.com/lindell/multi-gitter/issues/382)) ([c201f42](https://github.com/lindell/multi-gitter/commit/c201f425b4fbde46c3d27fa380ab099e0a6f8608))
* update module github.com/go-git/go-git/v5 to v5.10.0 ([077d637](https://github.com/lindell/multi-gitter/commit/077d637789ce7943212ca01827dd06fe314ad75d))
* update module github.com/google/go-github/v55 to v56 ([#412](https://github.com/lindell/multi-gitter/issues/412)) ([946afac](https://github.com/lindell/multi-gitter/commit/946afac76f4a1884823da591d04236daaf3fb795))
* update module github.com/spf13/viper to v1.17.0 ([cfe3409](https://github.com/lindell/multi-gitter/commit/cfe3409acee757b78c542e106436e7ca177cf82b))
* update module github.com/xanzy/go-gitlab to v0.93.2 ([76fd29b](https://github.com/lindell/multi-gitter/commit/76fd29b07a7561223adb474bf4fd5eedae6a4298))
* update module golang.org/x/oauth2 to v0.13.0 ([3b3e9c0](https://github.com/lindell/multi-gitter/commit/3b3e9c009d1d4a3634ce8decb75625f2ed8e4d0d))

## [0.48.0](https://github.com/lindell/multi-gitter/compare/v0.47.4...v0.48.0) (2023-10-27)


### Features

* added --plain-output flag ([#378](https://github.com/lindell/multi-gitter/issues/378)) ([356f471](https://github.com/lindell/multi-gitter/commit/356f471f720e6efe0146bfabcb99b2c214d9c4db))
* use repo search to select repositories ([#397](https://github.com/lindell/multi-gitter/issues/397)) ([0f8c2dc](https://github.com/lindell/multi-gitter/commit/0f8c2dcceeb9b635c7405e878df608318b518de4))


### Bug Fixes

* **gitlab:** make sure entire project path is shown ([#392](https://github.com/lindell/multi-gitter/issues/392)) ([280dfc7](https://github.com/lindell/multi-gitter/commit/280dfc7b6ed5c8a5345f2207e58e81202a451e33))


### Dependencies

* update module code.gitea.io/sdk/gitea to v0.16.0 ([ff04448](https://github.com/lindell/multi-gitter/commit/ff0444885bfbf657b4813efdb53986af67b0ac58))
* update module github.com/go-git/go-git/v5 to v5.9.0 ([a954c7c](https://github.com/lindell/multi-gitter/commit/a954c7c0c20cb0a930203c92143456c1571d2e2f))
* update module github.com/google/go-github/v53 to v55 ([#390](https://github.com/lindell/multi-gitter/issues/390)) ([d92cb29](https://github.com/lindell/multi-gitter/commit/d92cb29cc96e8a78d19ccdd1816643510169f6c9))
* update module github.com/xanzy/go-gitlab to v0.92.1 ([19c2925](https://github.com/lindell/multi-gitter/commit/19c292523f3442766f09d5811ec9b38ecb26c9bf))
* update module github.com/xanzy/go-gitlab to v0.92.3 ([3e6cd75](https://github.com/lindell/multi-gitter/commit/3e6cd75ad0923ad535f2125f1c94cba6b9072f05))
* update module golang.org/x/oauth2 to v0.12.0 ([b9c258a](https://github.com/lindell/multi-gitter/commit/b9c258a2b2924ebafa37864159154dc7ed09449c))


### Miscellaneous

* update to Go 1.21 ([#402](https://github.com/lindell/multi-gitter/issues/402)) ([d454e5b](https://github.com/lindell/multi-gitter/commit/d454e5b17e90fa2b2d36fa60d15b51df3e7701fa))

## [0.47.4](https://github.com/lindell/multi-gitter/compare/v0.47.3...v0.47.4) (2023-09-12)


### Bug Fixes

* don't panic when a PR branch is deleted ([#385](https://github.com/lindell/multi-gitter/issues/385)) ([fca98e1](https://github.com/lindell/multi-gitter/commit/fca98e134a6640d79aae6bffbe154d42b3393d40))


### Dependencies

* update module github.com/go-git/go-git/v5 to v5.8.1 ([8de2001](https://github.com/lindell/multi-gitter/commit/8de20010a3c8c7ac5eecb6c366975d164e9a8409))
* update module github.com/xanzy/go-gitlab to v0.88.0 ([c0f0bb4](https://github.com/lindell/multi-gitter/commit/c0f0bb4ba45c9834fe67a44774a96a984a16913c))
* update module github.com/xanzy/go-gitlab to v0.90.0 ([fd66cd2](https://github.com/lindell/multi-gitter/commit/fd66cd200c08b911fb19dae40dafa6c91170a269))
* update module golang.org/x/oauth2 to v0.10.0 ([a82fc38](https://github.com/lindell/multi-gitter/commit/a82fc380c95ab1bec3a20a2da0465444b8d91cd2))
* update module golang.org/x/oauth2 to v0.11.0 ([7820c22](https://github.com/lindell/multi-gitter/commit/7820c228f69386a12df3ddc4c908bb1940b9aa2e))

## [0.47.3](https://github.com/lindell/multi-gitter/compare/v0.47.2...v0.47.3) (2023-07-16)


### Bug Fixes

* changed the order of version and os in the released archives ([656e9de](https://github.com/lindell/multi-gitter/commit/656e9de09c0bdb9064d47bd2b6adeb23f971eea3))

## [0.47.2](https://github.com/lindell/multi-gitter/compare/v0.47.1...v0.47.2) (2023-07-16)


### Bug Fixes

* fixed archive release names ([1462b90](https://github.com/lindell/multi-gitter/commit/1462b901c373c0a1f04c73f38784fac01cb65189))

## [0.47.1](https://github.com/lindell/multi-gitter/compare/v0.47.0...v0.47.1) (2023-07-15)


### Bug Fixes

* ensure pull request exists during conflict resolution ([#369](https://github.com/lindell/multi-gitter/issues/369)) ([2b7166a](https://github.com/lindell/multi-gitter/commit/2b7166a203ddd7d939bc28a90ee26e08adb5a771))


### Dependencies

* update github.com/gfleury/go-bitbucket-v1 digest to 8d7be58 ([1d8a19f](https://github.com/lindell/multi-gitter/commit/1d8a19f8316dd8874a0755189902dce24acd09c5))
* update module github.com/go-git/go-git/v5 to v5.7.0 ([d407eb9](https://github.com/lindell/multi-gitter/commit/d407eb9ef7bb06ca54b0d28ad992c8832ecb6c41))
* update module github.com/google/go-github/v50 to v50.2.0 ([#359](https://github.com/lindell/multi-gitter/issues/359)) ([481c5da](https://github.com/lindell/multi-gitter/commit/481c5da7223eb798bd04b21eb839aa6aa563a763))
* update module github.com/google/go-github/v50 to v53 ([#362](https://github.com/lindell/multi-gitter/issues/362)) ([ff85919](https://github.com/lindell/multi-gitter/commit/ff85919b1a264ce042e9e2bbca24e356be15e623))
* update module github.com/sirupsen/logrus to v1.9.3 ([3f0d4c7](https://github.com/lindell/multi-gitter/commit/3f0d4c707636a595404839deecc6be9204cf0407))
* update module github.com/spf13/cobra to v1.7.0 ([#360](https://github.com/lindell/multi-gitter/issues/360)) ([212a9b6](https://github.com/lindell/multi-gitter/commit/212a9b686db37c58205d7f2e20778ec592e15388))
* update module github.com/spf13/viper to v1.16.0 ([#364](https://github.com/lindell/multi-gitter/issues/364)) ([af41308](https://github.com/lindell/multi-gitter/commit/af4130863a62217bcf2c5f4fda163b521112a7a0))
* update module github.com/stretchr/testify to v1.8.4 ([#361](https://github.com/lindell/multi-gitter/issues/361)) ([2686055](https://github.com/lindell/multi-gitter/commit/2686055d74f2f2af416ff6ed05eb4f47647648be))
* update module github.com/xanzy/go-gitlab to v0.86.0 ([#365](https://github.com/lindell/multi-gitter/issues/365)) ([79b9a0e](https://github.com/lindell/multi-gitter/commit/79b9a0e57a45ca5c55af310d1a619018166d2362))
* update module golang.org/x/oauth2 to v0.9.0 ([#363](https://github.com/lindell/multi-gitter/issues/363)) ([58030bd](https://github.com/lindell/multi-gitter/commit/58030bd778db562dedcb6cf48eef9dbb2a8039d9))

## [0.47.0](https://www.github.com/lindell/multi-gitter/compare/v0.46.0...v0.47.0) (2023-05-02)


### Features

* **github:** added option to add team reviewers ([#351](https://www.github.com/lindell/multi-gitter/issues/351)) ([bfe05b9](https://www.github.com/lindell/multi-gitter/commit/bfe05b9b5c53307a8c429278b6491bafe57a2f26))
* OS and Arch info added to the version command ([#348](https://www.github.com/lindell/multi-gitter/issues/348)) ([12c0422](https://www.github.com/lindell/multi-gitter/commit/12c04221fa678bf230a50f4a4386aebe4cfa593f))


### Bug Fixes

* update error message to fix grammar ([#345](https://www.github.com/lindell/multi-gitter/issues/345)) ([5a4c990](https://www.github.com/lindell/multi-gitter/commit/5a4c990b7f9325d1a5c5b4ee619e792478517754))


### Dependencies

* update module github.com/go-git/go-git/v5 to v5.6.1 ([1fddf2e](https://www.github.com/lindell/multi-gitter/commit/1fddf2e26cd3cb9f201325decc356d26a1f1444e))

## [0.46.0](https://www.github.com/lindell/multi-gitter/compare/v0.45.0...v0.46.0) (2023-04-09)


### Features

* option to skip repositories that are forks ([#341](https://www.github.com/lindell/multi-gitter/issues/341)) ([941731b](https://www.github.com/lindell/multi-gitter/commit/941731bfc0a9a89b2abef18286a7a3b06ab5d1db))

## [0.45.0](https://www.github.com/lindell/multi-gitter/compare/v0.44.2...v0.45.0) (2023-04-01)


### Features

* set DRY_RUN when --dry-run is used ([#337](https://www.github.com/lindell/multi-gitter/issues/337)) ([e4390ee](https://www.github.com/lindell/multi-gitter/commit/e4390ee8eddc8a37ea73fd5f29d3e9151221900e))

### [0.44.2](https://www.github.com/lindell/multi-gitter/compare/v0.44.1...v0.44.2) (2023-03-25)


### Bug Fixes

* **github:** allow GitHub app tokens to be used ([#334](https://www.github.com/lindell/multi-gitter/issues/334)) ([8d86544](https://www.github.com/lindell/multi-gitter/commit/8d865447765d70c6bdde393ef3ee450355b61ae0))

### [0.44.1](https://www.github.com/lindell/multi-gitter/compare/v0.44.0...v0.44.1) (2023-03-16)


### Bug Fixes

* **github:** chunk get pull requests ([#330](https://www.github.com/lindell/multi-gitter/issues/330)) ([488cd63](https://www.github.com/lindell/multi-gitter/commit/488cd6339bd659e88cd89d207ae1d5eb5e40b988))


### Dependencies

* bump golang.org/x/net from 0.3.0 to 0.7.0 ([#325](https://www.github.com/lindell/multi-gitter/issues/325)) ([9d0ea43](https://www.github.com/lindell/multi-gitter/commit/9d0ea43c5ad46a76d8a596e0d33082ce51579aa6))
* update module github.com/google/go-github/v50 to v50.1.0 ([366f201](https://www.github.com/lindell/multi-gitter/commit/366f201f77bc46aaeedfa34fd6ed40dc99a007f6))
* update module github.com/stretchr/testify to v1.8.2 ([4f3ce98](https://www.github.com/lindell/multi-gitter/commit/4f3ce98307815934149fbef6da211280bbd581dd))
* update module golang.org/x/oauth2 to v0.5.0 ([#327](https://www.github.com/lindell/multi-gitter/issues/327)) ([fefceee](https://www.github.com/lindell/multi-gitter/commit/fefceeea27305bb94702b53ad5cfa0bfb6cf973f))

## [0.44.0](https://www.github.com/lindell/multi-gitter/compare/v0.43.3...v0.44.0) (2023-02-13)


### Features

* filter repositories using topics ([#320](https://www.github.com/lindell/multi-gitter/issues/320)) ([d3c5403](https://www.github.com/lindell/multi-gitter/commit/d3c54034d56f7826dfa7dbc13851b152334fbf58))


### Bug Fixes

* input description for platform args ([#321](https://www.github.com/lindell/multi-gitter/issues/321)) ([6816c86](https://www.github.com/lindell/multi-gitter/commit/6816c86ea534112ef55c24036940f2c44b50e1ab))


### Dependencies

* update module github.com/go-git/go-git/v5 to v5.5.1 ([#312](https://www.github.com/lindell/multi-gitter/issues/312)) ([7c9136c](https://www.github.com/lindell/multi-gitter/commit/7c9136c7427fcb1d103c0f1e004059f7a793f25d))
* update module github.com/go-git/go-git/v5 to v5.5.2 ([83032fb](https://www.github.com/lindell/multi-gitter/commit/83032fb7e4cd197c703c7eb8e272938a315c5ef5))
* update module github.com/google/go-github/v47 to v48 ([#311](https://www.github.com/lindell/multi-gitter/issues/311)) ([c3ffe09](https://www.github.com/lindell/multi-gitter/commit/c3ffe095a56d450ea2d5aa81384a4578cc069a12))
* update module github.com/google/go-github/v48 to v50 ([#319](https://www.github.com/lindell/multi-gitter/issues/319)) ([6f1fe90](https://www.github.com/lindell/multi-gitter/commit/6f1fe9009131d1d0326c7f63cf6d07b2cd1983f3))
* update module github.com/xanzy/go-gitlab to v0.77.0 ([5e39817](https://www.github.com/lindell/multi-gitter/commit/5e3981748c08e5ee4d63b0a1de1b8b4df50b84fc))
* update module golang.org/x/oauth2 to v0.3.0 ([4ae8184](https://www.github.com/lindell/multi-gitter/commit/4ae81844ffe59a397753f046ae9cb87e2c1bac48))

### [0.43.3](https://www.github.com/lindell/multi-gitter/compare/v0.43.2...v0.43.3) (2022-12-30)


### Bug Fixes

* allow individual merge failures without aborting all merges ([#310](https://www.github.com/lindell/multi-gitter/issues/310)) ([e067502](https://www.github.com/lindell/multi-gitter/commit/e067502f2366e86ce6b979130233d41017f40caf))
* typos in docs and code ([#303](https://www.github.com/lindell/multi-gitter/issues/303)) ([45ddb60](https://www.github.com/lindell/multi-gitter/commit/45ddb60cd438e9251b670c0884cc851c29f09d8f))


### Dependencies

* update module github.com/spf13/viper to v1.14.0 ([294eced](https://www.github.com/lindell/multi-gitter/commit/294eced3db7de848f4c721a651e4833007bb3281))
* update module github.com/xanzy/go-gitlab to v0.76.0 ([0ce73dc](https://www.github.com/lindell/multi-gitter/commit/0ce73dc36d03ea6fa94a7203c0825028e1a97c0b))

### [0.43.2](https://www.github.com/lindell/multi-gitter/compare/v0.43.1...v0.43.2) (2022-11-10)


### Bug Fixes

* **github:** made sure GraphQL requests, with non-GraphQL errors is reported properly ([#301](https://www.github.com/lindell/multi-gitter/issues/301)) ([d7e1fda](https://www.github.com/lindell/multi-gitter/commit/d7e1fda392d1046fa93c2f0304295c0fd7872292))
* **github:** use other format when cloning with token to support more token formats ([#302](https://www.github.com/lindell/multi-gitter/issues/302)) ([a74cc60](https://www.github.com/lindell/multi-gitter/commit/a74cc60d8257e69a99f224150f45400223b5911b))


### Dependencies

* update module github.com/spf13/cobra to v1.6.1 ([cfc2861](https://www.github.com/lindell/multi-gitter/commit/cfc2861089ac4e8697202c6bcf5daf01021fd8bf))
* update module github.com/stretchr/testify to v1.8.1 ([e5158dc](https://www.github.com/lindell/multi-gitter/commit/e5158dc7b3536ec681d090ae18d5db88feb19fe0))

### [0.43.1](https://www.github.com/lindell/multi-gitter/compare/v0.43.0...v0.43.1) (2022-10-25)


### Bug Fixes

* **github:** add retry mechanism to all requests ([#289](https://www.github.com/lindell/multi-gitter/issues/289)) ([89a642c](https://www.github.com/lindell/multi-gitter/commit/89a642c551fa032d4389883acd26146109ebfa99))
* added support for cancellation of git remote commands ([#296](https://www.github.com/lindell/multi-gitter/issues/296)) ([83bfbc7](https://www.github.com/lindell/multi-gitter/commit/83bfbc764a920ffbbedc5a80028b889391360dfd))

## [0.43.0](https://www.github.com/lindell/multi-gitter/compare/v0.42.4...v0.43.0) (2022-10-18)


### Features

* added option to add labels to creates pull requests ([#292](https://www.github.com/lindell/multi-gitter/issues/292)) ([fccf678](https://www.github.com/lindell/multi-gitter/commit/fccf678c384ff01cd0247c35860acf0d257e41a7))

### [0.42.4](https://www.github.com/lindell/multi-gitter/compare/v0.42.3...v0.42.4) (2022-10-17)


### Bug Fixes

* **github:** added missing closed pr status ([#290](https://www.github.com/lindell/multi-gitter/issues/290)) ([9e3644a](https://www.github.com/lindell/multi-gitter/commit/9e3644a899197470985707112238f9990df99564))
* better error message when the same feature and base branch is used ([#281](https://www.github.com/lindell/multi-gitter/issues/281)) ([ff98e8f](https://www.github.com/lindell/multi-gitter/commit/ff98e8fff43a3ccc14feb2f24f6c54c134dbc21c))
* retry when encounting the GitHub rate limit ([#280](https://www.github.com/lindell/multi-gitter/issues/280)) ([008a26a](https://www.github.com/lindell/multi-gitter/commit/008a26ae0182c8e69cc0679a0d7ee776415c1d62))


### Dependencies

* update golang.org/x/oauth2 digest to f213421 ([dfd1837](https://www.github.com/lindell/multi-gitter/commit/dfd18376c44f4b9a36628142fc52277b0aa48ec0))
* update module github.com/spf13/viper to v1.13.0 ([099a9c9](https://www.github.com/lindell/multi-gitter/commit/099a9c9f3e5341b207ec298356319303df67a31f))
* update module github.com/xanzy/go-gitlab to v0.73.1 ([badc233](https://www.github.com/lindell/multi-gitter/commit/badc23353c3f611031fa70483b6892cf8f2e0b99))
* update module go to 1.19 ([2fdbcde](https://www.github.com/lindell/multi-gitter/commit/2fdbcde5f6160ece5b8fac38d65761278b9f0f6a))
* update module go-github to v47 ([#286](https://www.github.com/lindell/multi-gitter/issues/286)) ([68fb1e2](https://www.github.com/lindell/multi-gitter/commit/68fb1e28af23bbdd8c77323e572a3c43d06a4445))

### [0.42.3](https://www.github.com/lindell/multi-gitter/compare/v0.42.2...v0.42.3) (2022-08-12)


### Bug Fixes

* deleted files are now detected with `git-type: go` ([#273](https://www.github.com/lindell/multi-gitter/issues/273)) ([b21509c](https://www.github.com/lindell/multi-gitter/commit/b21509c3b392fbe681c1cc5315ccdc63942abbc2))

### [0.42.2](https://www.github.com/lindell/multi-gitter/compare/v0.42.1...v0.42.2) (2022-08-07)


### Bug Fixes

* **github:** correctly map merged prs ([#268](https://www.github.com/lindell/multi-gitter/issues/268)) ([0474040](https://www.github.com/lindell/multi-gitter/commit/0474040c86d7c213987fb5dfc503d6c46288cb3a))


### Miscellaneous

* updated to go modules to 1.18 ([#272](https://www.github.com/lindell/multi-gitter/issues/272)) ([d70a038](https://www.github.com/lindell/multi-gitter/commit/d70a03855a0a3da5b70e0ee85f53326cc4c137e6))

### [0.42.1](https://www.github.com/lindell/multi-gitter/compare/v0.42.0...v0.42.1) (2022-08-06)


### Bug Fixes

* **github:** allow only pull permission for print command ([#262](https://www.github.com/lindell/multi-gitter/issues/262)) ([582c706](https://www.github.com/lindell/multi-gitter/commit/582c70633e0dcef04699c62b160a57fedb50c00d))


### Miscellaneous

* **gitlab:** fixed subgroup spelling ([46f178a](https://www.github.com/lindell/multi-gitter/commit/46f178ab097fefb3d07b65f3522e3e516638107a))


### Dependencies

* update github.com/eiannone/keyboard digest to 0d22619 ([f38b2f5](https://www.github.com/lindell/multi-gitter/commit/f38b2f5b2bf17afab06ed709c6b5ba4c9c9a6075))
* update golang.org/x/oauth2 digest to 128564f ([63eab95](https://www.github.com/lindell/multi-gitter/commit/63eab95d69715ca1794f05447e3a588b70d99e62))
* update golang.org/x/oauth2 digest to 2104d58 ([c4605e2](https://www.github.com/lindell/multi-gitter/commit/c4605e2c8db5440fc68b5b779ee46b360c4459db))
* update module github.com/sirupsen/logrus to v1.9.0 ([1c8201a](https://www.github.com/lindell/multi-gitter/commit/1c8201a3b748b511effeb02b98ae1485f0e97b31))
* update module github.com/spf13/cobra to v1.5.0 ([eb15db4](https://www.github.com/lindell/multi-gitter/commit/eb15db4fc137d5a23f3d137a778e4235b26b4e74))
* update module github.com/spf13/viper to v1.12.0 ([ffdf7ae](https://www.github.com/lindell/multi-gitter/commit/ffdf7ae901b1f98fdd279fd5d1aeb72095bf2ad2))
* update module github.com/stretchr/testify to v1.8.0 ([81a757c](https://www.github.com/lindell/multi-gitter/commit/81a757c88d3942ff5295a8edfcec6ad99ff9e669))
* update module github.com/xanzy/go-gitlab to v0.68.0 ([78ca7f3](https://www.github.com/lindell/multi-gitter/commit/78ca7f343b846c56a7fdc76f59ec6a7591d7c3da))
* update module github.com/xanzy/go-gitlab to v0.68.2 ([dab0985](https://www.github.com/lindell/multi-gitter/commit/dab09851cf9b694096ec11084568685efcd860ff))

## [0.42.0](https://www.github.com/lindell/multi-gitter/compare/v0.41.0...v0.42.0) (2022-05-06)


### Features

* **github:** use graphql endpoint to get pull request status ([#242](https://www.github.com/lindell/multi-gitter/issues/242)) ([60bbbdf](https://www.github.com/lindell/multi-gitter/commit/60bbbdf526ce6e87d0f952fdae4858e4c6954952))


### Dependencies

* update github.com/gfleury/go-bitbucket-v1 digest to 711d7d5 ([0ecf9ee](https://www.github.com/lindell/multi-gitter/commit/0ecf9ee2e17b162218b251db63b5e9946369df39))
* update module github.com/mitchellh/mapstructure to v1.5.0 ([152c3b1](https://www.github.com/lindell/multi-gitter/commit/152c3b1aeebeb996221d28ca6072342e9188493c))
* update module github.com/spf13/cobra to v1.4.0 ([d378aa0](https://www.github.com/lindell/multi-gitter/commit/d378aa00a1b54f8482ed4d18d94ef47651b44273))
* update module github.com/spf13/viper to v1.11.0 ([a8e01ef](https://www.github.com/lindell/multi-gitter/commit/a8e01ef104ee09a38fe3d3551caa97fb5d00dc0e))
* update module github.com/stretchr/testify to v1.7.1 ([7506930](https://www.github.com/lindell/multi-gitter/commit/750693020fffae4aef811558fcdd65abf3662935))

## [0.41.0](https://www.github.com/lindell/multi-gitter/compare/v0.40.1...v0.41.0) (2022-03-28)


### Features

* **gitlab:** skip archived repos ([#240](https://www.github.com/lindell/multi-gitter/issues/240)) ([10df83a](https://www.github.com/lindell/multi-gitter/commit/10df83a80e486dc7f2c8ec085c1111d8fab42cfb))

### [0.40.1](https://www.github.com/lindell/multi-gitter/compare/v0.40.0...v0.40.1) (2022-03-01)


### Bug Fixes

* **gitlab:** made entire owner structure a part of logging and $REPOSITORY ([ccac98a](https://www.github.com/lindell/multi-gitter/commit/ccac98a8c6ab7e4dc23e19519de7ccd958e1be43))


### Dependencies

* update module github.com/spf13/viper to v1.10.1 ([6052e73](https://www.github.com/lindell/multi-gitter/commit/6052e73c7e2f1a790fa4c23732aec0c23dcd131c))
* update module github.com/xanzy/go-gitlab to v0.55.1 ([ea0eacc](https://www.github.com/lindell/multi-gitter/commit/ea0eacce1c3a711b9f3c0d51c2b714ebc72ddb23))


### Miscellaneous

* fixed gitlab api pointer change ([5c39b22](https://www.github.com/lindell/multi-gitter/commit/5c39b2208cb3480eaab816a18d029bd9b20b7ddc))

## [0.40.0](https://www.github.com/lindell/multi-gitter/compare/v0.39.0...v0.40.0) (2022-02-08)


### Features

* add ability to create PR as draft ([#232](https://www.github.com/lindell/multi-gitter/issues/232)) ([dbfef2b](https://www.github.com/lindell/multi-gitter/commit/dbfef2b0f8c3692d5f281d2269bc680263ec2406))

## [0.39.0](https://www.github.com/lindell/multi-gitter/compare/v0.38.3...v0.39.0) (2022-02-05)


### Features

* **gitlab:** respect project level squash setting ([#228](https://www.github.com/lindell/multi-gitter/issues/228)) ([b189661](https://www.github.com/lindell/multi-gitter/commit/b1896610c6f4f88099848f99163984fbf4de113f))


### Bug Fixes

* **gitlab:** close MR instead of deleting it ([#230](https://www.github.com/lindell/multi-gitter/issues/230)) ([af2c2d9](https://www.github.com/lindell/multi-gitter/commit/af2c2d9b86a8cd0c6c09e3667a9f7c7689cf915c))
* better logs when repositories are not used due to permissions ([#226](https://www.github.com/lindell/multi-gitter/issues/226)) ([668d0b0](https://www.github.com/lindell/multi-gitter/commit/668d0b0458988dc24de7beb4d087c2cccc7d3167))


### Dependencies

* update module code.gitea.io/sdk/gitea to v0.15.1 ([c8b4ab8](https://www.github.com/lindell/multi-gitter/commit/c8b4ab8cf55ace9e4f4751b540ba2e0dc7fd2807))
* update module github.com/spf13/cobra to v1.3.0 ([afbe211](https://www.github.com/lindell/multi-gitter/commit/afbe21104568c9550e7cbaa48342ed5bcf3de3b8))

### [0.38.3](https://www.github.com/lindell/multi-gitter/compare/v0.38.2...v0.38.3) (2022-01-21)


### Bug Fixes

* fixed multi line commit message ([#222](https://www.github.com/lindell/multi-gitter/issues/222)) ([995a93c](https://www.github.com/lindell/multi-gitter/commit/995a93cf552300e3c4b580a0ffa2aeb3cdfd61a7))


### Dependencies

* update module github.com/mitchellh/mapstructure to v1.4.3 ([ea97fa2](https://www.github.com/lindell/multi-gitter/commit/ea97fa2010378b353c0a43f832aced2054ae182d))
* update module github.com/xanzy/go-gitlab to v0.52.2 ([c88f791](https://www.github.com/lindell/multi-gitter/commit/c88f79152e1b99381fcc8de249149aa49089c77e))

### [0.38.2](https://www.github.com/lindell/multi-gitter/compare/v0.38.1...v0.38.2) (2021-12-27)


### Bug Fixes

* fixed fury.io token in release ([9deb2d2](https://www.github.com/lindell/multi-gitter/commit/9deb2d258a6b84c8f002b4aaab0ffc8ca135540a))

### [0.38.1](https://www.github.com/lindell/multi-gitter/compare/v0.38.0...v0.38.1) (2021-12-27)


### Bug Fixes

* make sure autocompletion works with settings from config files ([#217](https://www.github.com/lindell/multi-gitter/issues/217)) ([45e855c](https://www.github.com/lindell/multi-gitter/commit/45e855c314738f710092f2babb6a213727a63467))

## [0.38.0](https://www.github.com/lindell/multi-gitter/compare/v0.37.0...v0.38.0) (2021-12-16)


### Features

* added --ssh-auth option ([#215](https://www.github.com/lindell/multi-gitter/issues/215)) ([f5767a8](https://www.github.com/lindell/multi-gitter/commit/f5767a86c44562f3191eb8cff0d3084393ed1ac7))

## [0.37.0](https://www.github.com/lindell/multi-gitter/compare/v0.36.1...v0.37.0) (2021-11-08)


### Features

* added --conflict-strategy ([#210](https://www.github.com/lindell/multi-gitter/issues/210)) ([5dfd6d9](https://www.github.com/lindell/multi-gitter/commit/5dfd6d9fc877d06f905cbeb27e39305d16afee65))


### Bug Fixes

* **bitbucket:** ensure username is set ([#212](https://www.github.com/lindell/multi-gitter/issues/212)) ([a463709](https://www.github.com/lindell/multi-gitter/commit/a4637093e71c3b667afb58e67439bb2b3c9fe927))


### Dependencies

* update module code.gitea.io/sdk/gitea to v0.15.0 ([1b0ac09](https://www.github.com/lindell/multi-gitter/commit/1b0ac094015c4b398147c3fc8759e83462b656b7))
* update module github.com/google/go-github/v39 to v39.2.0 ([45f20a0](https://www.github.com/lindell/multi-gitter/commit/45f20a0e070e71231d785d1bb12cc04ee0d0e2e2))
* update module github.com/xanzy/go-gitlab to v0.51.1 ([78fb3dc](https://www.github.com/lindell/multi-gitter/commit/78fb3dca3b3d5e1aff66799814e3c4a92edda0d7))

### [0.36.1](https://www.github.com/lindell/multi-gitter/compare/v0.36.0...v0.36.1) (2021-10-28)


### Bug Fixes

* make sure GitHub's secondary rate limit is not reached ([#207](https://www.github.com/lindell/multi-gitter/issues/207)) ([8a5fabd](https://www.github.com/lindell/multi-gitter/commit/8a5fabdc9e54bdfbba421a466bd323aae8114bdd))

## [0.36.0](https://www.github.com/lindell/multi-gitter/compare/v0.35.0...v0.36.0) (2021-10-24)


### Features

* add the ability to skip repos from the run command ([#197](https://www.github.com/lindell/multi-gitter/issues/197)) ([d4de4dc](https://www.github.com/lindell/multi-gitter/commit/d4de4dc5dc0d05726db2dabeb515303c21d53994))

## [0.35.0](https://www.github.com/lindell/multi-gitter/compare/v0.34.0...v0.35.0) (2021-10-20)


### Features

* add possibility to add assignees to pull request ([#196](https://www.github.com/lindell/multi-gitter/issues/196)) ([6b685ba](https://www.github.com/lindell/multi-gitter/commit/6b685ba18ce7107e92984fd9654c9c1af274bf95))

## [0.34.0](https://www.github.com/lindell/multi-gitter/compare/v0.33.3...v0.34.0) (2021-10-17)


### Features

* added more information to the version command ([#198](https://www.github.com/lindell/multi-gitter/issues/198)) ([ebf4578](https://www.github.com/lindell/multi-gitter/commit/ebf457822693000fe04caf4c36a5db70c9feab6c))

### [0.33.3](https://www.github.com/lindell/multi-gitter/compare/v0.33.2...v0.33.3) (2021-10-11)


### Bug Fixes

* **github:** fixed that the fetching of pullrequests always pull the latest pr ([#195](https://www.github.com/lindell/multi-gitter/issues/195)) ([aa33af8](https://www.github.com/lindell/multi-gitter/commit/aa33af834d71e7122955b5023ab028c2d5fa42f8))


### Dependencies

* update github.com/gfleury/go-bitbucket-v1 commit hash to dff2223 ([f570ee5](https://www.github.com/lindell/multi-gitter/commit/f570ee5086369b50091f5ad21f6762d96d93782c))
* update module github.com/google/go-github/v38 to v39 ([#191](https://www.github.com/lindell/multi-gitter/issues/191)) ([5088532](https://www.github.com/lindell/multi-gitter/commit/508853232485cd4dd4886f46fead14fa71d7ae59))
* update module github.com/spf13/viper to v1.9.0 ([becff1f](https://www.github.com/lindell/multi-gitter/commit/becff1f7d6fd755565601fd6eb4d321cac6d54a2))

### [0.33.2](https://www.github.com/lindell/multi-gitter/compare/v0.33.1...v0.33.2) (2021-09-29)


### Bug Fixes

* **github:** ignore branch deletion error if branch is already deleted ([#189](https://www.github.com/lindell/multi-gitter/issues/189)) ([d63d041](https://www.github.com/lindell/multi-gitter/commit/d63d04184dc10d3c6538676dacdd63d973d06e02))
* censor http authentication header ([#185](https://www.github.com/lindell/multi-gitter/issues/185)) ([633a2cc](https://www.github.com/lindell/multi-gitter/commit/633a2ccc973070790b0cb644aa9029727a220e20))

### [0.33.1](https://www.github.com/lindell/multi-gitter/compare/v0.33.0...v0.33.1) (2021-09-23)


### Bug Fixes

* **gitlab:** only list projects with Merge Requests enabled ([#184](https://www.github.com/lindell/multi-gitter/issues/184)) ([5d45121](https://www.github.com/lindell/multi-gitter/commit/5d4512112715dbe9ce7cba214531ce93c8b1a360))


### Miscellaneous

* added CODEOWNERS file ([7b85777](https://www.github.com/lindell/multi-gitter/commit/7b8577798fbcc3159dfc06d920ee5b33183f0ce9))

## [0.33.0](https://www.github.com/lindell/multi-gitter/compare/v0.32.0...v0.33.0) (2021-09-10)


### Features

* **bitbucketserver:** added support for bitbucket server ([#178](https://www.github.com/lindell/multi-gitter/issues/178)) ([2f7a1b6](https://www.github.com/lindell/multi-gitter/commit/2f7a1b6e313355a8aa4176cc216bd2d9ad6494a7))


### Dependencies

* update golang.org/x/oauth2 commit hash to 2bc19b1 ([858441a](https://www.github.com/lindell/multi-gitter/commit/858441a9822b6f86d9e68216742f550eb80f7e05))
* update module github.com/google/go-github/v37 to v38 ([#176](https://www.github.com/lindell/multi-gitter/issues/176)) ([f15aaad](https://www.github.com/lindell/multi-gitter/commit/f15aaad21ba92a4d2c05c039f0b7f8963f245e75))

## [0.32.0](https://www.github.com/lindell/multi-gitter/compare/v0.31.1...v0.32.0) (2021-08-12)


### Features

* added --config to status command ([#174](https://www.github.com/lindell/multi-gitter/issues/174)) ([8c52c93](https://www.github.com/lindell/multi-gitter/commit/8c52c931df5fe786a9b9c26e77aebe50241f8391))

### [0.31.1](https://www.github.com/lindell/multi-gitter/compare/v0.31.0...v0.31.1) (2021-08-12)


### Bug Fixes

* added support for GitLab subgroups with --project ([#171](https://www.github.com/lindell/multi-gitter/issues/171)) ([25b5d54](https://www.github.com/lindell/multi-gitter/commit/25b5d543056909fdb1a937118989f06dd4902f80))

## [0.31.0](https://www.github.com/lindell/multi-gitter/compare/v0.30.0...v0.31.0) (2021-08-08)


### Features

* interactive mode  ([#167](https://www.github.com/lindell/multi-gitter/issues/167)) ([7351520](https://www.github.com/lindell/multi-gitter/commit/73515206bc7201b28e0e1faef7e1009b3e5a34f9))

## [0.30.0](https://www.github.com/lindell/multi-gitter/compare/v0.29.2...v0.30.0) (2021-08-01)


### Features

* moved to built in completion command in cobra 1.2.x ([#163](https://www.github.com/lindell/multi-gitter/issues/163)) ([81a7187](https://www.github.com/lindell/multi-gitter/commit/81a7187fce1ab76e6d87bdeee02b268fdb21320b))


### Dependencies

* update module github.com/google/go-github/v36 to v37 ([213a1c6](https://www.github.com/lindell/multi-gitter/commit/213a1c6cc603cec49f889ffe52dd50d22f33ab44))
* update module github.com/xanzy/go-gitlab to v0.50.1 ([cac5518](https://www.github.com/lindell/multi-gitter/commit/cac5518094e4cc82bf2ad6d47c42a593f3031034))

### [0.29.2](https://www.github.com/lindell/multi-gitter/compare/v0.29.1...v0.29.2) (2021-07-01)


### Bug Fixes

* push hooks no longer run with cmd-git implementation ([#159](https://www.github.com/lindell/multi-gitter/issues/159)) ([7360c0d](https://www.github.com/lindell/multi-gitter/commit/7360c0d14b83be627325d0b4ea95177e71c2a565))


### Dependencies

* update golang.org/x/oauth2 commit hash to a41e5a7 ([234ce36](https://www.github.com/lindell/multi-gitter/commit/234ce36753e5eec8d73700a4b65e4ee8ad0773a7))
* update module github.com/go-git/go-git/v5 to v5.4.2 ([016f54d](https://www.github.com/lindell/multi-gitter/commit/016f54d39a8df80558b7c46880a7dfabd16c7e28))
* update module github.com/google/go-github/v35 to v36 ([#162](https://www.github.com/lindell/multi-gitter/issues/162)) ([893d9ea](https://www.github.com/lindell/multi-gitter/commit/893d9eae5dd5f8abcf6c00cb233957aea532d1c2))

### [0.29.1](https://www.github.com/lindell/multi-gitter/compare/v0.29.0...v0.29.1) (2021-06-28)


### Bug Fixes

* commit hooks no longer run with cmd-git implementation ([#157](https://www.github.com/lindell/multi-gitter/issues/157)) ([ba12d08](https://www.github.com/lindell/multi-gitter/commit/ba12d08fee2e8cc0ef8015a1761afde747a2622c))
* downgraded go-diff to fix diff formating ([#156](https://www.github.com/lindell/multi-gitter/issues/156)) ([6ef43a8](https://www.github.com/lindell/multi-gitter/commit/6ef43a847f14d5b81745e9978732eebda5bf8ca9))

## [0.29.0](https://www.github.com/lindell/multi-gitter/compare/v0.28.0...v0.29.0) (2021-06-20)


### Features

* added configuration options through config files ([#150](https://www.github.com/lindell/multi-gitter/issues/150)) ([f38a7ad](https://www.github.com/lindell/multi-gitter/commit/f38a7ad3ffc9f6aaef60913a6a08006b5b672a93))


### Bug Fixes

* made sure any tokens output in the logs are now censored ([#143](https://www.github.com/lindell/multi-gitter/issues/143)) ([0e5cee7](https://www.github.com/lindell/multi-gitter/commit/0e5cee7ecd6dde23d21869058cc383e83b232703))

## [0.28.0](https://www.github.com/lindell/multi-gitter/compare/v0.27.0...v0.28.0) (2021-06-16)


### Features

* added --git-type flag ([cb4701e](https://www.github.com/lindell/multi-gitter/commit/cb4701eb90b98bf585b1a8835368c4cd8f0e0095))

## [0.27.0](https://www.github.com/lindell/multi-gitter/compare/v0.26.1...v0.27.0) (2021-06-14)


### Features

* added fork mode ([#128](https://www.github.com/lindell/multi-gitter/issues/128)) ([f9e7827](https://www.github.com/lindell/multi-gitter/commit/f9e78273440642be662686912b89ff38123bacf7))


### Miscellaneous

* improved logging and added stack trace if --log-level=trace is used ([#138](https://www.github.com/lindell/multi-gitter/issues/138)) ([abccc5f](https://www.github.com/lindell/multi-gitter/commit/abccc5f28ba22e3b2b99d6d3ee1c513a213caea7))

### [0.26.1](https://www.github.com/lindell/multi-gitter/compare/v0.26.0...v0.26.1) (2021-06-09)


### Bug Fixes

* made remove branch on merge the default behaviour for GitLab merge ([#135](https://www.github.com/lindell/multi-gitter/issues/135)) ([9cc5983](https://www.github.com/lindell/multi-gitter/commit/9cc5983407c3b5be4a42c55dbd7c4b03f54d3f23))

## [0.26.0](https://www.github.com/lindell/multi-gitter/compare/v0.25.6...v0.26.0) (2021-06-08)


### Features

* added --include-subgroups flag ([#131](https://www.github.com/lindell/multi-gitter/issues/131)) ([eff19a4](https://www.github.com/lindell/multi-gitter/commit/eff19a4b23030487fa9a3e64553443d2a8fb3133))


### Bug Fixes

* improved error messages for common problems with the script ([de9e525](https://www.github.com/lindell/multi-gitter/commit/de9e5259d2bd900abf72c56f40a76f223cbfffd0))

### [0.25.6](https://www.github.com/lindell/multi-gitter/compare/v0.25.5...v0.25.6) (2021-06-05)


### Bug Fixes

* fixed skip-pr flag description ([#127](https://www.github.com/lindell/multi-gitter/issues/127)) ([1c4e2ac](https://www.github.com/lindell/multi-gitter/commit/1c4e2acec3fee563eb3cfa7391f63ffd5fc1d61e))
* typo where archived should be achieved ([#125](https://www.github.com/lindell/multi-gitter/issues/125)) ([5373ea8](https://www.github.com/lindell/multi-gitter/commit/5373ea8fd37e39ce1eb8edbb860af85faa47e370))

### [0.25.5](https://www.github.com/lindell/multi-gitter/compare/v0.25.4...v0.25.5) (2021-06-01)


### Dependencies

* update golang.org/x/oauth2 commit hash to f6687ab ([cab768a](https://www.github.com/lindell/multi-gitter/commit/cab768a1a6bf93b8f113b0b7221db7a4bab375cd))
* update module github.com/go-git/go-git/v5 to v5.4.1 ([fe45f2e](https://www.github.com/lindell/multi-gitter/commit/fe45f2e9ad2031ae4f436271e4a072101ba80805))

### [0.25.4](https://www.github.com/lindell/multi-gitter/compare/v0.25.3...v0.25.4) (2021-05-16)


### Bug Fixes

* make sure gitignore is used ([#119](https://www.github.com/lindell/multi-gitter/issues/119)) ([f33dee9](https://www.github.com/lindell/multi-gitter/commit/f33dee9a7acd798ab6ad0a7255351c50c9bd456e))

### [0.25.3](https://www.github.com/lindell/multi-gitter/compare/v0.25.2...v0.25.3) (2021-05-11)


### Bug Fixes

* added panic recover on a run repo basis ([#114](https://www.github.com/lindell/multi-gitter/issues/114)) ([6d44adf](https://www.github.com/lindell/multi-gitter/commit/6d44adf5ddbf3783bc4a2224c35a923ab599e7c6))


### Dependencies

* update module github.com/sergi/go-diff to v1.2.0 ([#116](https://www.github.com/lindell/multi-gitter/issues/116)) ([0273abe](https://www.github.com/lindell/multi-gitter/commit/0273abeba104e2ce522b4a97b1498341ad9e41d6))

### [0.25.2](https://www.github.com/lindell/multi-gitter/compare/v0.25.1...v0.25.2) (2021-05-11)


### Bug Fixes

* skip running git diff if debug or lower is not set ([#113](https://www.github.com/lindell/multi-gitter/issues/113)) ([5189374](https://www.github.com/lindell/multi-gitter/commit/51893745153e7825339f7398e844bf6d53404cc8))


### Dependencies

* update module github.com/google/go-github/v33 to v35 ([#110](https://www.github.com/lindell/multi-gitter/issues/110)) ([b6c8667](https://www.github.com/lindell/multi-gitter/commit/b6c8667f1ca48c62b1ec1703f8afa1664dfeca95))

### [0.25.1](https://www.github.com/lindell/multi-gitter/compare/v0.25.0...v0.25.1) (2021-05-01)


### Dependencies

* update golang.org/x/oauth2 commit hash to 81ed05c ([#107](https://www.github.com/lindell/multi-gitter/issues/107)) ([b529c3f](https://www.github.com/lindell/multi-gitter/commit/b529c3f113ccda92ee0981c48b0c26c74facb142))
* update module github.com/go-git/go-git/v5 to v5.3.0 ([905dbdb](https://www.github.com/lindell/multi-gitter/commit/905dbdbfa5b420ee985bed2ff58cfb2399b051b7))
* update module github.com/xanzy/go-gitlab to v0.49.0 ([#109](https://www.github.com/lindell/multi-gitter/issues/109)) ([597d8b4](https://www.github.com/lindell/multi-gitter/commit/597d8b41751b0cf90bc4743fc367ed72487ae35f))

## [0.25.0](https://www.github.com/lindell/multi-gitter/compare/v0.24.2...v0.25.0) (2021-04-25)


### Features

* added Gitea support ([#105](https://www.github.com/lindell/multi-gitter/issues/105)) ([0f89791](https://www.github.com/lindell/multi-gitter/commit/0f89791d62fe32f0d2a98f0b735782898976e3f7))

### [0.24.2](https://www.github.com/lindell/multi-gitter/compare/v0.24.1...v0.24.2) (2021-04-01)


### Dependencies

* update golang.org/x/oauth2 commit hash to 22b0ada ([#92](https://www.github.com/lindell/multi-gitter/issues/92)) ([335eee3](https://www.github.com/lindell/multi-gitter/commit/335eee37c02c54fa7d006ff0aab837b424f7d514))
* update module github.com/google/go-github/v33 to v34 ([#93](https://www.github.com/lindell/multi-gitter/issues/93)) ([03d3278](https://www.github.com/lindell/multi-gitter/commit/03d327835bb7a99362e0b13224200a41d068a642))

### [0.24.1](https://www.github.com/lindell/multi-gitter/compare/v0.24.0...v0.24.1) (2021-03-31)


### Bug Fixes

* fixed windows filepaths ([#89](https://www.github.com/lindell/multi-gitter/issues/89)) ([cb38fc0](https://www.github.com/lindell/multi-gitter/commit/cb38fc08a084dd7b5b05717b852e9804d52e1720))

## [0.24.0](https://www.github.com/lindell/multi-gitter/compare/v0.23.1...v0.24.0) (2021-03-30)


### Features

* added static flag completion for enums ([#87](https://www.github.com/lindell/multi-gitter/issues/87)) ([586dd61](https://www.github.com/lindell/multi-gitter/commit/586dd616418affe1838b4ecfb5714458ffcafd0b))

### [0.23.1](https://www.github.com/lindell/multi-gitter/compare/v0.23.0...v0.23.1) (2021-03-30)


### Bug Fixes

* fixed brew test command ([fc243e8](https://www.github.com/lindell/multi-gitter/commit/fc243e8d7d94c9b1793eb7299a893ba2ba14794c))

## [0.23.0](https://www.github.com/lindell/multi-gitter/compare/v0.22.1...v0.23.0) (2021-03-30)


### Features

* added GitHub autocompletion ([#84](https://www.github.com/lindell/multi-gitter/issues/84)) ([5fee0c4](https://www.github.com/lindell/multi-gitter/commit/5fee0c4b88e802a8be4168f802b79a1701afd3a6))

### [0.22.1](https://www.github.com/lindell/multi-gitter/compare/v0.22.0...v0.22.1) (2021-03-12)


### Dependencies

* update module github.com/google/go-github/v32 to v33 ([#82](https://www.github.com/lindell/multi-gitter/issues/82)) ([1c48de3](https://www.github.com/lindell/multi-gitter/commit/1c48de3a81a64cbac6481b3260bdc3512e98a34f))
* update module github.com/sirupsen/logrus to v1.8.1 ([31dad70](https://www.github.com/lindell/multi-gitter/commit/31dad70383ab5c6d742e393ad97c32c610f85c2b))
* update module github.com/xanzy/go-gitlab to v0.46.0 ([f0a3503](https://www.github.com/lindell/multi-gitter/commit/f0a350323dcee32acf20265b5ebcedce2f1531b9))
* update module github.com/xanzy/go-gitlab to v0.47.0 ([92a18a3](https://www.github.com/lindell/multi-gitter/commit/92a18a3fd27136b5a46c2de423c109d28ad9da71))

## [0.22.0](https://www.github.com/lindell/multi-gitter/compare/v0.21.1...v0.22.0) (2021-03-03)


### Features

* added skip-pr flag ([#80](https://www.github.com/lindell/multi-gitter/issues/80)) ([c4b85ea](https://www.github.com/lindell/multi-gitter/commit/c4b85ea5606a361b13b0a6308f3cfea776f954ad))


### Dependencies

* update module github.com/sirupsen/logrus to v1.8.0 ([8c132b4](https://www.github.com/lindell/multi-gitter/commit/8c132b410baef2812a5525727147eb11f939a870))
* update module github.com/xanzy/go-gitlab to v0.45.0 ([9e1bc9a](https://www.github.com/lindell/multi-gitter/commit/9e1bc9a163f151fddba8f24f44934111d7e9b810))

### [0.21.1](https://www.github.com/lindell/multi-gitter/compare/v0.21.0...v0.21.1) (2021-02-19)


### Bug Fixes

* fixed license file in release ([506084f](https://www.github.com/lindell/multi-gitter/commit/506084fd8b17f42a3311524bc0dbcc29ce39c50b))

## [0.21.0](https://www.github.com/lindell/multi-gitter/compare/v0.20.5...v0.21.0) (2021-02-19)


### Features

* added shell completion command ([c5782a2](https://www.github.com/lindell/multi-gitter/commit/c5782a2e377ecfc071c82c1db0a775e45215a0cc))

### [0.20.5](https://www.github.com/lindell/multi-gitter/compare/v0.20.4...v0.20.5) (2021-02-19)


### Miscellaneous

* moved brew release to Formula folder ([d1ae864](https://www.github.com/lindell/multi-gitter/commit/d1ae8644cd2a4e6138b3f23d23e792509ff7b3ef))

### [0.20.4](https://www.github.com/lindell/multi-gitter/compare/v0.20.3...v0.20.4) (2021-02-19)


### Miscellaneous

* removed brew download strategy ([6c35be5](https://www.github.com/lindell/multi-gitter/commit/6c35be50c14dff82363931bd12ade4de204103c1))

### [0.20.3](https://www.github.com/lindell/multi-gitter/compare/v0.20.2...v0.20.3) (2021-02-19)


### Bug Fixes

* fixed homebrew release ([dece0d8](https://www.github.com/lindell/multi-gitter/commit/dece0d8ad5e40c20be37eeb9db42dcdfd9eaf4d4))

### [0.20.2](https://www.github.com/lindell/multi-gitter/compare/v0.20.1...v0.20.2) (2021-02-19)


### Miscellaneous

* added brew install ([#73](https://www.github.com/lindell/multi-gitter/issues/73)) ([3f56a4a](https://www.github.com/lindell/multi-gitter/commit/3f56a4aefe6a984b781e2e5792b929ea6b6962e3))
* improved the base-url description ([5e7ec24](https://www.github.com/lindell/multi-gitter/commit/5e7ec248b5dee732fc276d7c40a62a8c4fb76c1c))

### [0.20.1](https://www.github.com/lindell/multi-gitter/compare/v0.20.0...v0.20.1) (2021-02-17)


### Miscellaneous

* updated to go 1.16 ([c8fa961](https://www.github.com/lindell/multi-gitter/commit/c8fa96154f2925ea724bf9ff0a74027dfc0a9286))

## [0.20.0](https://www.github.com/lindell/multi-gitter/compare/v0.19.1...v0.20.0) (2021-02-16)


### Features

* **gitlab:** option to change base-url for gitlab ([#69](https://www.github.com/lindell/multi-gitter/issues/69)) ([147ebe6](https://www.github.com/lindell/multi-gitter/commit/147ebe67d2902850f06c7575bbe8e43b0372eccd))


### Dependencies

* update module spf13/cobra to v1.1.3 ([7a32bb6](https://www.github.com/lindell/multi-gitter/commit/7a32bb615e0969aa41618885023d797ea101cf5b))
* update module xanzy/go-gitlab to v0.44.0 ([53f834b](https://www.github.com/lindell/multi-gitter/commit/53f834b29f9e801a9fa5d8416ad18b22635ab058))

### [0.19.1](https://www.github.com/lindell/multi-gitter/compare/v0.19.0...v0.19.1) (2021-02-02)


### Dependencies

* update golang.org/x/oauth2 commit hash to f9ce19e ([#66](https://www.github.com/lindell/multi-gitter/issues/66)) ([64d9095](https://www.github.com/lindell/multi-gitter/commit/64d90952856fdfd0517cf03bb752603c708ff6b9))
* update module xanzy/go-gitlab to v0.43.0 ([1a44511](https://www.github.com/lindell/multi-gitter/commit/1a44511a7cb27aefb3e0e6d8e4309e3fc78f4756))

## [0.19.0](https://www.github.com/lindell/multi-gitter/compare/v0.18.0...v0.19.0) (2021-01-21)


### Features

* added --merge-type flag ([#64](https://www.github.com/lindell/multi-gitter/issues/64)) ([dd18402](https://www.github.com/lindell/multi-gitter/commit/dd18402365c0f41440bd580497cbd12e0738bc7e))

## [0.18.0](https://www.github.com/lindell/multi-gitter/compare/v0.17.0...v0.18.0) (2021-01-20)


### Features

* added --fetch-depth flag ([#62](https://www.github.com/lindell/multi-gitter/issues/62)) ([5cdb723](https://www.github.com/lindell/multi-gitter/commit/5cdb72334f151c4950ffd9763b8ee760dbc3f8a5))

## [0.17.0](https://www.github.com/lindell/multi-gitter/compare/v0.16.4...v0.17.0) (2021-01-20)


### Features

* added links to printed prs ([#58](https://www.github.com/lindell/multi-gitter/issues/58)) ([cd76c61](https://www.github.com/lindell/multi-gitter/commit/cd76c6143a9b008f6be08748b77f7c8acc36aaf9))


### Bug Fixes

* added the number of created pull requests ([#56](https://www.github.com/lindell/multi-gitter/issues/56)) ([d432430](https://www.github.com/lindell/multi-gitter/commit/d4324307441ffc74002e1cb4f5c08b83f45a2781))

### [0.16.4](https://www.github.com/lindell/multi-gitter/compare/v0.16.3...v0.16.4) (2021-01-16)


### Bug Fixes

* multi-gitter does now only fetch the base and head branch ([b272644](https://www.github.com/lindell/multi-gitter/commit/b272644355d9291c23de8f028a3132de5a5eb99e))


### Dependencies

* update module stretchr/testify to v1.7.0 ([0a06a24](https://www.github.com/lindell/multi-gitter/commit/0a06a247d93d34986504608d1ff437aa17869d53))

### [0.16.3](https://www.github.com/lindell/multi-gitter/compare/v0.16.2...v0.16.3) (2021-01-15)


### Bug Fixes

* fixed presentation of repos with existing repo ([ac8027b](https://www.github.com/lindell/multi-gitter/commit/ac8027b3cf6c8df46ae3c4e2b79891c14962f7bc))

### [0.16.2](https://www.github.com/lindell/multi-gitter/compare/v0.16.1...v0.16.2) (2021-01-14)


### Bug Fixes

* fixed bug where base branch was left empty ([64d5e22](https://www.github.com/lindell/multi-gitter/commit/64d5e225e631f8b3a0dac3fc3145f0168dacba70))


### Dependencies

* update golang.org/x/oauth2 commit hash to d3ed898 ([feea168](https://www.github.com/lindell/multi-gitter/commit/feea168f7a2d44d9fe08c8b1a995dfc5b213f7ce))

### [0.16.1](https://www.github.com/lindell/multi-gitter/compare/v0.16.0...v0.16.1) (2021-01-12)


### Dependencies

* update module xanzy/go-gitlab to v0.41.0 ([f713ee2](https://www.github.com/lindell/multi-gitter/commit/f713ee227b1013d3e2f293fa4d50dbdbbf980b17))
* update module xanzy/go-gitlab to v0.42.0 ([fd8e373](https://www.github.com/lindell/multi-gitter/commit/fd8e3737e9db7348cf271adab5d6a958e1a794f4))

## [0.16.0](https://www.github.com/lindell/multi-gitter/compare/v0.15.3...v0.16.0) (2020-12-18)


### Features

* added base-branch flag ([8c04b8d](https://www.github.com/lindell/multi-gitter/commit/8c04b8d241f66ec8def92baf8ae27a39a24abcff))


### Dependencies

* update module xanzy/go-gitlab to v0.40.2 ([ce33ff5](https://www.github.com/lindell/multi-gitter/commit/ce33ff5e69a9d984199c0f00e0b8c57ef6bfbc93))

### [0.15.3](https://www.github.com/lindell/multi-gitter/compare/v0.15.2...v0.15.3) (2020-12-08)


### Dependencies

* update golang.org/x/oauth2 commit hash to 08078c5 ([8b94c50](https://www.github.com/lindell/multi-gitter/commit/8b94c50acf0df6c5af2a9b4e81a7aea296575bc8))
* update golang.org/x/oauth2 commit hash to 9317641 ([242cdd0](https://www.github.com/lindell/multi-gitter/commit/242cdd09b5c62813336059f8ac73cf662bc4f71e))

### [0.15.2](https://www.github.com/lindell/multi-gitter/compare/v0.15.1...v0.15.2) (2020-12-03)


### Miscellaneous

* bump github.com/xanzy/go-gitlab from 0.40.0 to 0.40.1 ([550f302](https://www.github.com/lindell/multi-gitter/commit/550f302b23ac1301e84994846766c95d2011fb6e))


### Dependencies

* update golang.org/x/oauth2 commit hash to 0b49973 ([ee02a57](https://www.github.com/lindell/multi-gitter/commit/ee02a57a4512e9e8b29770ec610974ad5ecdf7d2))

### [0.15.1](https://www.github.com/lindell/multi-gitter/compare/v0.15.0...v0.15.1) (2020-12-02)


### Bug Fixes

* corrected the name of the REPOSITORY env var ([9b87070](https://www.github.com/lindell/multi-gitter/commit/9b8707096a85d1106045fb79d13b87c5fe8b99de))


### Miscellaneous

* bump github.com/xanzy/go-gitlab from 0.39.0 to 0.40.0 ([e65e1a8](https://www.github.com/lindell/multi-gitter/commit/e65e1a8a480202e81a3b2488d0c0d350fa3f265d))
