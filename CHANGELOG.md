## [unreleased]

### ⛰️  Features

- *(server)* Send the CSP as an HTTP header and add opt-in HSTS ([#2336](https://github.com/f-eld-ch/sitrep/issues/2336)) - ([532526c](https://github.com/f-eld-ch/sitrep/commit/532526c1d92f4c42187a3736c605b0a5e2a674e7))
- *(tour)* Add the tour of the journal ([#2342](https://github.com/f-eld-ch/sitrep/issues/2342)) - ([335e98a](https://github.com/f-eld-ch/sitrep/commit/335e98aeb1d17290e97c71c28b25c3ad992619aa))

### 🐛 Bug Fixes

- *(cli)* Warn when cookie-key is not set, document rate limiting ([#2338](https://github.com/f-eld-ch/sitrep/issues/2338)) - ([c138373](https://github.com/f-eld-ch/sitrep/commit/c1383733bd1b3c8c8234793186667e46ff7e7f2c))
- *(deps)* Update glob and minimatch to fix Dependabot alerts ([#2350](https://github.com/f-eld-ch/sitrep/issues/2350)) - ([f99d24a](https://github.com/f-eld-ch/sitrep/commit/f99d24a06500f582288d5206d8e08d3ff8afb816))
- *(deps)* Update node-gyp to 13 to pull in tar 8 ([#2332](https://github.com/f-eld-ch/sitrep/issues/2332)) - ([9a696a8](https://github.com/f-eld-ch/sitrep/commit/9a696a8e7996924c178e9d49c338181f73e09f3e))
- *(export)* Report a broken download as a network error ([#2337](https://github.com/f-eld-ch/sitrep/issues/2337)) - ([5de0b09](https://github.com/f-eld-ch/sitrep/commit/5de0b09c263b04aade28c6bc09deafe082ee0e88))
- *(export)* Require the CSRF header on incident export ([#2334](https://github.com/f-eld-ch/sitrep/issues/2334)) - ([ce40f19](https://github.com/f-eld-ch/sitrep/commit/ce40f19dd0f46df89a376be534f0ecaff72591ad))
- *(tour)* Use the established terminology in the tour texts ([#2340](https://github.com/f-eld-ch/sitrep/issues/2340)) - ([f3c88b5](https://github.com/f-eld-ch/sitrep/commit/f3c88b5f9b9bb52a5cce2d880d5c1ba167b87dda))

### 🧪 Testing

- *(projection)* Wait for the checkpoint before stopping the projector ([#2333](https://github.com/f-eld-ch/sitrep/issues/2333)) - ([ecc1410](https://github.com/f-eld-ch/sitrep/commit/ecc14109f69ec2feb90ef59ffe0fb076896cbb5c))

### ⚙️  Other

- *(deps)* Bump the npm_and_yarn group across 1 directory with 2 updates ([#2349](https://github.com/f-eld-ch/sitrep/issues/2349)) - ([685ab9a](https://github.com/f-eld-ch/sitrep/commit/685ab9a7d9efc31d7647661457dd018a4fd40a90))
- *(deps)* Bump proj4 ([#2344](https://github.com/f-eld-ch/sitrep/issues/2344)) - ([b8c0c41](https://github.com/f-eld-ch/sitrep/commit/b8c0c416718e78d0d4afce5ae2b15877a02580b6))
- *(deps)* Bump github.com/jackc/pgx/v5 ([#2348](https://github.com/f-eld-ch/sitrep/issues/2348)) - ([10065ad](https://github.com/f-eld-ch/sitrep/commit/10065ad4177927dd81ddbf3d307d8dfe4f8a0db6))
- *(deps)* Bump react-i18next from 18.0.4 to 18.0.5 in /ui ([#2324](https://github.com/f-eld-ch/sitrep/issues/2324)) - ([45d361f](https://github.com/f-eld-ch/sitrep/commit/45d361f96f97150230ea2f70bab6cc96f6f3f6ff))
- *(deps)* Bump github.com/jackc/pgx/v5 ([#2327](https://github.com/f-eld-ch/sitrep/issues/2327)) - ([c2a0700](https://github.com/f-eld-ch/sitrep/commit/c2a0700f027e2375fab549fdfba3db608423976f))
- *(deps)* Bump react-map-gl from 8.1.3 to 8.2.0 in /ui ([#2322](https://github.com/f-eld-ch/sitrep/issues/2322)) - ([f1d279e](https://github.com/f-eld-ch/sitrep/commit/f1d279ecb14cd591d6fe9b9234969e50bb489324))
- *(deps)* Bump i18next from 27.2.16 to 27.2.17 in /ui ([#2323](https://github.com/f-eld-ch/sitrep/issues/2323)) - ([5c56dc5](https://github.com/f-eld-ch/sitrep/commit/5c56dc50839e967cd35ba0ce71bffc35c87b7f3b))
- *(deps)* Bump @uiw/react-md-editor from 4.2.7 to 4.2.8 in /ui ([#2321](https://github.com/f-eld-ch/sitrep/issues/2321)) - ([42d44af](https://github.com/f-eld-ch/sitrep/commit/42d44af8ebc51e94c33058a2e94a4137f55b81e3))
- *(deps)* Bump github.com/zitadel/oidc/v3 from 3.55.1 to 3.56.0 ([#2319](https://github.com/f-eld-ch/sitrep/issues/2319)) - ([3e27ed9](https://github.com/f-eld-ch/sitrep/commit/3e27ed92412614c96f653b928cfb349eeae7c7a1))
- *(scorecard)* Use the upstream actions in the Scorecard job ([#2335](https://github.com/f-eld-ch/sitrep/issues/2335)) - ([884ed2b](https://github.com/f-eld-ch/sitrep/commit/884ed2b3c7ba0f99908b66e4464555410abeb4d2))
- Support the merge queue ([#2331](https://github.com/f-eld-ch/sitrep/issues/2331)) - ([e8f1c45](https://github.com/f-eld-ch/sitrep/commit/e8f1c45e458d2fac3e8c6eb80901d15c6a6b7839))
- Use Chainguard postgres in compose files and integration tests ([#2330](https://github.com/f-eld-ch/sitrep/issues/2330)) - ([2b9755f](https://github.com/f-eld-ch/sitrep/commit/2b9755fc0781101e3662cf8c21862a2505d28db6))


## [26.12.5](https://github.com/f-eld-ch/sitrep/compare/v26.12.4..v26.12.5) - 2026-12-22

### ⛰️  Features

- *(auth)* Make the OIDC user id claim configurable ([#2315](https://github.com/f-eld-ch/sitrep/issues/2315)) - ([c447c6a](https://github.com/f-eld-ch/sitrep/commit/c447c6a5ed7e354ce2a935d34b87317a7df6daf5))
- *(tour)* Add the tour of the incident dashboard ([#2293](https://github.com/f-eld-ch/sitrep/issues/2293)) - ([6eeeffc](https://github.com/f-eld-ch/sitrep/commit/6eeeffc57231457394e05df6950058550f9c4841))
- *(tour)* Add the tour of the incident list ([#2291](https://github.com/f-eld-ch/sitrep/issues/2291)) - ([1c25c89](https://github.com/f-eld-ch/sitrep/commit/1c25c89f63a01eb146abdb22473989c728975939))

### 🐛 Bug Fixes

- *(graphql)* Require system admin to read the default access template ([#2314](https://github.com/f-eld-ch/sitrep/issues/2314)) - ([7aec0bf](https://github.com/f-eld-ch/sitrep/commit/7aec0bf52a09e78fcd2bf411f9dee5e5c48eb720))
- *(graphql)* Check incident read access for resource and schadenplatz reads ([#2313](https://github.com/f-eld-ch/sitrep/issues/2313)) - ([44dd8ea](https://github.com/f-eld-ch/sitrep/commit/44dd8eadb715ae03e5db9940450c17e0382ec32f))
- *(incident)* Require owner or manager rights to grant gated roles ([#2310](https://github.com/f-eld-ch/sitrep/issues/2310)) - ([ec19b98](https://github.com/f-eld-ch/sitrep/commit/ec19b98b105573d3e229edd022f7f122b2fe8334))
- *(incident)* Count group owners when restricting an open incident ([#2309](https://github.com/f-eld-ch/sitrep/issues/2309)) - ([1315bfa](https://github.com/f-eld-ch/sitrep/commit/1315bfa4a1d1e40f7f3e9e0dde730222b7238750))
- *(incident)* Validate the format of access subjects and principal ids ([#2306](https://github.com/f-eld-ch/sitrep/issues/2306)) - ([d43df24](https://github.com/f-eld-ch/sitrep/commit/d43df244f1a2471fa7e8d22975d9439c2532a6af))
- *(projection)* Rebuild the access read model atomically ([#2312](https://github.com/f-eld-ch/sitrep/issues/2312)) - ([b04f57a](https://github.com/f-eld-ch/sitrep/commit/b04f57a4b493a05cad7caa969ddaa6233518eabf))
- *(server)* Bound GraphQL requests and validate import keys and geometry ([#2311](https://github.com/f-eld-ch/sitrep/issues/2311)) - ([e79357f](https://github.com/f-eld-ch/sitrep/commit/e79357f9f1ff73d13c773debd42c59a17cf8fa18))
- *(service)* Check scope of referenced ids and parents ([#2308](https://github.com/f-eld-ch/sitrep/issues/2308)) - ([99242b4](https://github.com/f-eld-ch/sitrep/commit/99242b401d4ac9aaa34801f3d6f21f30a182560f))
- *(tour)* Drop the waitForElement timeout of driver.js ([#2294](https://github.com/f-eld-ch/sitrep/issues/2294)) - ([23a72ea](https://github.com/f-eld-ch/sitrep/commit/23a72ea6278f66576f4788a5599a794b018e404c))
- *(ui)* Update parse5 to 8.1.1 and yarn to 4.19.0 ([#2316](https://github.com/f-eld-ch/sitrep/issues/2316)) - ([389f6e0](https://github.com/f-eld-ch/sitrep/commit/389f6e044d2a778c971be6b1cb3869239bec0a36))

### ⚙️  Other

- *(deps)* Bump maplibre-gl from 6.22.0 to 6.23.1 in /ui ([#2298](https://github.com/f-eld-ch/sitrep/issues/2298)) - ([d916f4d](https://github.com/f-eld-ch/sitrep/commit/d916f4d6cb9a34310a9048f5fd1410d683e7c3cf))
- *(deps)* Bump github.com/vektah/gqlparser/v2 from 2.5.66 to 2.5.67 ([#2296](https://github.com/f-eld-ch/sitrep/issues/2296)) - ([ff94e4f](https://github.com/f-eld-ch/sitrep/commit/ff94e4fcfa2ba1adaad8025d294a287535cd02b8))
- *(deps)* Bump react-i18next from 18.0.3 to 18.0.4 in /ui ([#2299](https://github.com/f-eld-ch/sitrep/issues/2299)) - ([1d80cc9](https://github.com/f-eld-ch/sitrep/commit/1d80cc937ac269437f30f3790338feb6ddddb554))
- *(deps)* Bump @apollo/client from 4.3.11 to 4.3.12 in /ui ([#2301](https://github.com/f-eld-ch/sitrep/issues/2301)) - ([6566e4b](https://github.com/f-eld-ch/sitrep/commit/6566e4b34fe70437cefbe78e44a54961b93f98a9))
- *(deps)* Bump i18next from 27.2.15 to 27.2.16 in /ui ([#2300](https://github.com/f-eld-ch/sitrep/issues/2300)) - ([b91b875](https://github.com/f-eld-ch/sitrep/commit/b91b875470e6fb63efc8f9154f79a90dcb11f6a1))


## [26.12.4](https://github.com/f-eld-ch/sitrep/compare/v26.12.3..v26.12.4) - 2026-12-21

### ⛰️  Features

- *(auth)* Make the OIDC scopes configurable ([#2295](https://github.com/f-eld-ch/sitrep/issues/2295)) - ([98617eb](https://github.com/f-eld-ch/sitrep/commit/98617ebc087870428f8bf262ad9936d4c4c5d113))

### 🐛 Bug Fixes

- *(tour)* Keep the highlighted element from being used during a tour ([#2292](https://github.com/f-eld-ch/sitrep/issues/2292)) - ([0908c4d](https://github.com/f-eld-ch/sitrep/commit/0908c4d7f6d7fcf3be6aa86987ac2aa392d558a7))

### ⚙️  Other

- *(cicd)* Migrate GitHub Actions to Chainguard equivalents ([#2290](https://github.com/f-eld-ch/sitrep/issues/2290)) - ([5cf241f](https://github.com/f-eld-ch/sitrep/commit/5cf241f36410a1eb04e25016466b8fbdbe504204))
- *(deps)* Enable chainguard action - ([07e7d60](https://github.com/f-eld-ch/sitrep/commit/07e7d60788dfc47f2e01c988927c419840d5cdc9))
- *(deps)* Add chainguard configuration - ([e0f75e3](https://github.com/f-eld-ch/sitrep/commit/e0f75e3938b389f1941af292d9a270aec9adaada))

## New Contributors ❤️

* @chainguard[bot] made their first contribution in [#2290](https://github.com/f-eld-ch/sitrep/pull/2290)

## [26.12.3](https://github.com/f-eld-ch/sitrep/compare/v26.12.2..v26.12.3) - 2026-12-18

### ⛰️  Features

- *(cli)* Disable OTel signals via OTEL_*_EXPORTER=none and honour endpoint variables ([#2263](https://github.com/f-eld-ch/sitrep/issues/2263)) - ([740ac7c](https://github.com/f-eld-ch/sitrep/commit/740ac7ca646eacbdcb07bac2b4859fbebd9e1e56))
- *(helm)* Keep the map tiles on the main volume with mapTiles.persistence.type=data ([#2285](https://github.com/f-eld-ch/sitrep/issues/2285)) - ([7b906f5](https://github.com/f-eld-ch/sitrep/commit/7b906f5e50cb1591ededd18be9e70a97421d8646))
- *(tiles)* Let only the leader download when several replicas share the tile directory ([#2286](https://github.com/f-eld-ch/sitrep/issues/2286)) - ([57cb881](https://github.com/f-eld-ch/sitrep/commit/57cb88163df950a61a23b950ca20b9be287975e0))
- *(tour)* Add the framework for guided tours of the UI ([#2245](https://github.com/f-eld-ch/sitrep/issues/2245)) - ([48f5421](https://github.com/f-eld-ch/sitrep/commit/48f54212c31993733336d3e09c3aa657951ea8b5))
- *(ui)* Add a feature flag for the UI tour ([#2272](https://github.com/f-eld-ch/sitrep/issues/2272)) - ([cd4001e](https://github.com/f-eld-ch/sitrep/commit/cd4001e1263bdddd5702ca0e9e01744d6bd4f99c))

### 🐛 Bug Fixes

- *(postgres)* Make the projector lock liveness check work for every lock name ([#2289](https://github.com/f-eld-ch/sitrep/issues/2289)) - ([e0dcdc7](https://github.com/f-eld-ch/sitrep/commit/e0dcdc749d6e47de49b91b5434675c81e6fee856))

### ⚙️  Other

- *(deps)* Bump i18next-browser-languagedetector in /ui ([#2283](https://github.com/f-eld-ch/sitrep/issues/2283)) - ([7ea1e6b](https://github.com/f-eld-ch/sitrep/commit/7ea1e6be8dc54f10957825be8b2fbc8c5d638a74))
- *(deps)* Bump i18next from 27.2.12 to 27.2.15 in /ui ([#2282](https://github.com/f-eld-ch/sitrep/issues/2282)) - ([7c3825b](https://github.com/f-eld-ch/sitrep/commit/7c3825b0be80108b43b593dc087a18fb8e2d50f0))
- *(deps)* Bump react-router from 8.5.4 to 8.5.5 in /ui ([#2278](https://github.com/f-eld-ch/sitrep/issues/2278)) - ([39af136](https://github.com/f-eld-ch/sitrep/commit/39af1361a155e68a138c468baa479c078e565aad))
- *(deps)* Bump github.com/klauspost/compress from 1.20.5 to 1.21.0 ([#2279](https://github.com/f-eld-ch/sitrep/issues/2279)) - ([bd6880b](https://github.com/f-eld-ch/sitrep/commit/bd6880ba45af64aa6e5b9913f7ffe0c8ef389eda))
- *(deps)* Bump golang.org/x/crypto from 0.61.0 to 0.62.0 ([#2281](https://github.com/f-eld-ch/sitrep/issues/2281)) - ([df578c2](https://github.com/f-eld-ch/sitrep/commit/df578c2e68e11e2a2ab630f37fdd465d7b94ab2a))
- *(deps)* Bump semver ([#2277](https://github.com/f-eld-ch/sitrep/issues/2277)) - ([6cc3067](https://github.com/f-eld-ch/sitrep/commit/6cc3067f69dd92bc87f813b6b784136d7fcd0d6e))
- *(deps)* Bump github.com/vektah/gqlparser/v2 from 2.5.65 to 2.5.66 ([#2274](https://github.com/f-eld-ch/sitrep/issues/2274)) - ([85cdc7f](https://github.com/f-eld-ch/sitrep/commit/85cdc7f1aa67ddbaaa38ce66920c1ae372b2f127))
- *(deps)* Bump github.com/labstack/echo/v5 from 5.4.7 to 5.5.0 ([#2273](https://github.com/f-eld-ch/sitrep/issues/2273)) - ([766a821](https://github.com/f-eld-ch/sitrep/commit/766a821629d2a452ad010881ffc1d9928c48c581))
- *(deps)* Bump github.com/vektah/gqlparser/v2 from 2.5.64 to 2.5.65 ([#2265](https://github.com/f-eld-ch/sitrep/issues/2265)) - ([a7d0746](https://github.com/f-eld-ch/sitrep/commit/a7d074643034c4f84526cb227619bda30ea5af27))
- *(deps)* Bump @apollo/client from 4.3.10 to 4.3.11 in /ui ([#2270](https://github.com/f-eld-ch/sitrep/issues/2270)) - ([40fda09](https://github.com/f-eld-ch/sitrep/commit/40fda0910c1397c36bd2576457b8383cc0636596))
- *(deps)* Bump golang.org/x/crypto from 0.60.0 to 0.61.0 ([#2266](https://github.com/f-eld-ch/sitrep/issues/2266)) - ([b15b6d5](https://github.com/f-eld-ch/sitrep/commit/b15b6d5b9ccabb22bbe4d13ba8477a4df3d0dbfe))
- *(deps)* Bump @uiw/react-md-editor from 4.2.6 to 4.2.7 in /ui ([#2269](https://github.com/f-eld-ch/sitrep/issues/2269)) - ([ca05ad2](https://github.com/f-eld-ch/sitrep/commit/ca05ad21dbe018bf027553f20ac8db7b454c0bd5))
- *(deps)* Bump react-dropzone from 20.2.1 to 20.2.3 in /ui ([#2268](https://github.com/f-eld-ch/sitrep/issues/2268)) - ([af99842](https://github.com/f-eld-ch/sitrep/commit/af99842d0f224adec8298856bce25cf8ab20841c))
- *(deps)* Bump github.com/zitadel/oidc/v3 from 3.55.0 to 3.55.1 ([#2264](https://github.com/f-eld-ch/sitrep/issues/2264)) - ([90bf3bb](https://github.com/f-eld-ch/sitrep/commit/90bf3bbfe0e8bb6fe871f1252db8175b02a85238))
- *(deps)* Bump i18next from 27.2.11 to 27.2.12 in /ui ([#2262](https://github.com/f-eld-ch/sitrep/issues/2262)) - ([eaa9fc1](https://github.com/f-eld-ch/sitrep/commit/eaa9fc12ddd5e7a024a7848c6f7b96ef494f2ffa))
- *(deps)* Bump @apollo/client from 4.3.9 to 4.3.10 in /ui ([#2261](https://github.com/f-eld-ch/sitrep/issues/2261)) - ([406e5e9](https://github.com/f-eld-ch/sitrep/commit/406e5e94658939774071a0705202047bc960d35e))
- *(deps)* Bump github.com/zitadel/oidc/v3 from 3.53.2 to 3.55.0 ([#2259](https://github.com/f-eld-ch/sitrep/issues/2259)) - ([da93e3b](https://github.com/f-eld-ch/sitrep/commit/da93e3b3ae7ffcbf90473656a15ef93f2e45aaf0))


## [26.12.2](https://github.com/f-eld-ch/sitrep/compare/v26.12.1..v26.12.2) - 2026-12-11

### ⛰️  Features

- *(projection)* Keep event xids ordered across a restore with a stored offset ([#2254](https://github.com/f-eld-ch/sitrep/issues/2254)) - ([284b2a7](https://github.com/f-eld-ch/sitrep/commit/284b2a7d4fec340d1fc13f0f547a85eae2204dea))

### 🐛 Bug Fixes

- *(projection)* Refuse to rebuild when events are unreadable ([#2253](https://github.com/f-eld-ch/sitrep/issues/2253)) - ([eba1728](https://github.com/f-eld-ch/sitrep/commit/eba172879422d56e91a73124fc51acc3433ddd98))

### ⚙️  Other

- *(deps)* Bump react-router from 8.5.3 to 8.5.4 in /ui ([#2256](https://github.com/f-eld-ch/sitrep/issues/2256)) - ([5217a6c](https://github.com/f-eld-ch/sitrep/commit/5217a6c702fce218b4623e59d45961c6cf6fd482))
- *(deps)* Bump maplibre-gl from 6.21.0 to 6.22.0 in /ui ([#2257](https://github.com/f-eld-ch/sitrep/issues/2257)) - ([41e20f2](https://github.com/f-eld-ch/sitrep/commit/41e20f2455a31d7d923f287f5430add154e1079a))


## [26.12.1](https://github.com/f-eld-ch/sitrep/compare/v26.12.0..v26.12.1) - 2026-12-09

### ⛰️  Features

- *(api)* Add the API layer for completed UI tours ([#2240](https://github.com/f-eld-ch/sitrep/issues/2240)) - ([babe584](https://github.com/f-eld-ch/sitrep/commit/babe5846d21acc8311154092c3adc2b6520d7719))
- *(tour)* Add the GraphQL API for completed UI tours ([#2228](https://github.com/f-eld-ch/sitrep/issues/2228)) - ([5c341cf](https://github.com/f-eld-ch/sitrep/commit/5c341cf8a7f47702cd0286afb5ee0279bf1f7d50))
- *(tour)* Add the service for completed UI tours ([#2221](https://github.com/f-eld-ch/sitrep/issues/2221)) - ([a4aa1a4](https://github.com/f-eld-ch/sitrep/commit/a4aa1a414cb2a477fdb1fa2fbd520810f8f321ce))
- *(tour)* Add the repository of completed UI tours ([#2209](https://github.com/f-eld-ch/sitrep/issues/2209)) - ([1a4fe67](https://github.com/f-eld-ch/sitrep/commit/1a4fe675e6ada8bd30534e60f94068338043fdfc))
- *(tour)* Add the table of completed UI tours ([#2208](https://github.com/f-eld-ch/sitrep/issues/2208)) - ([719c59f](https://github.com/f-eld-ch/sitrep/commit/719c59fb72359521a015d79f5cafc28ff82ac22d))
- *(transfer)* Remove unfinished imports ([#2226](https://github.com/f-eld-ch/sitrep/issues/2226)) - ([4522e95](https://github.com/f-eld-ch/sitrep/commit/4522e95cfee8c101514326b41fb012884c480723))
- *(transfer)* Export and import incidents as signed bundles ([#2220](https://github.com/f-eld-ch/sitrep/issues/2220)) - ([fb71f58](https://github.com/f-eld-ch/sitrep/commit/fb71f58d35ca45037a3482fec3cac40962084314))
- *(ui)* Add the incident-export-import feature flag ([#2219](https://github.com/f-eld-ch/sitrep/issues/2219)) - ([0e88029](https://github.com/f-eld-ch/sitrep/commit/0e88029900290f917617af65e59c029986bcd4f5))

### 🐛 Bug Fixes

- *(service)* Wait for the projection poll in the import wait test ([#2247](https://github.com/f-eld-ch/sitrep/issues/2247)) - ([9c8e3d0](https://github.com/f-eld-ch/sitrep/commit/9c8e3d02e9d1f78276ecb3693a7838659b75f34f))
- *(ui)* Bump babs-icons to 1.0.0 and remap removed Flugzeugabsturz ids ([#2232](https://github.com/f-eld-ch/sitrep/issues/2232)) - ([2baed40](https://github.com/f-eld-ch/sitrep/commit/2baed406cf7d4a85b368796512a9b86a45c80a20))

### ⚙️  Other

- *(deps)* Bump the otel group across 1 directory with 3 updates ([#2248](https://github.com/f-eld-ch/sitrep/issues/2248)) - ([3749a51](https://github.com/f-eld-ch/sitrep/commit/3749a519c0898a07f14985d7559d9e7522337296))
- *(deps)* Bump golang.org/x/sys from 0.50.0 to 0.51.0 ([#2251](https://github.com/f-eld-ch/sitrep/issues/2251)) - ([5f36880](https://github.com/f-eld-ch/sitrep/commit/5f36880f2a31aecc7819c42539a516ae54d7cf71))
- *(deps)* Bump golang.org/x/crypto from 0.59.0 to 0.60.0 ([#2249](https://github.com/f-eld-ch/sitrep/issues/2249)) - ([91d41c8](https://github.com/f-eld-ch/sitrep/commit/91d41c8140a9d0a518638ab1f0c1a1746ce2e943))
- *(deps)* Upgrade otel semconv to v1.45.0 ([#2246](https://github.com/f-eld-ch/sitrep/issues/2246)) - ([393fc76](https://github.com/f-eld-ch/sitrep/commit/393fc76f3029b6bb7e4a92ab678b5d4561401922))
- *(deps)* Bump the otel group with 9 updates ([#2241](https://github.com/f-eld-ch/sitrep/issues/2241)) - ([9c68287](https://github.com/f-eld-ch/sitrep/commit/9c682877c3c8c809897977e93cc2a21cc8ea4faa))
- *(deps)* Bump github.com/exaring/otelpgx from 0.13.0 to 0.14.0 ([#2242](https://github.com/f-eld-ch/sitrep/issues/2242)) - ([27847da](https://github.com/f-eld-ch/sitrep/commit/27847da4f866543a689aff4dcee3cccb82e662b3))
- *(deps)* Bump dompurify ([#2239](https://github.com/f-eld-ch/sitrep/issues/2239)) - ([49dde11](https://github.com/f-eld-ch/sitrep/commit/49dde11b0aae2ed4e740e5b03a062236f7725a7f))
- *(deps)* Bump i18next from 27.2.10 to 27.2.11 in /ui ([#2237](https://github.com/f-eld-ch/sitrep/issues/2237)) - ([74ea801](https://github.com/f-eld-ch/sitrep/commit/74ea801e55e600ba632f86202d39408e2650dc6b))
- *(deps)* Bump github.com/zitadel/oidc/v3 from 3.53.0 to 3.53.2 ([#2233](https://github.com/f-eld-ch/sitrep/issues/2233)) - ([dc66e86](https://github.com/f-eld-ch/sitrep/commit/dc66e868895845befbec3274800f6dd3f888a610))
- *(deps)* Bump modernc.org/sqlite from 1.63.0 to 1.64.0 ([#2234](https://github.com/f-eld-ch/sitrep/issues/2234)) - ([1f5ff9b](https://github.com/f-eld-ch/sitrep/commit/1f5ff9b44629f1b65b1f465688c8d9b9d8fda9ad))
- *(deps)* Bump maplibre-gl from 6.20.0 to 6.21.0 in /ui ([#2238](https://github.com/f-eld-ch/sitrep/issues/2238)) - ([120fc6d](https://github.com/f-eld-ch/sitrep/commit/120fc6d00e71354a242d1e5eeaec199f7a609bf5))
- *(deps)* Bump @apollo/client from 4.3.8 to 4.3.9 in /ui ([#2230](https://github.com/f-eld-ch/sitrep/issues/2230)) - ([d80d363](https://github.com/f-eld-ch/sitrep/commit/d80d363370c199e3d775cf8d852eb460e321249e))
- *(deps)* Bump github.com/klauspost/compress from 1.20.4 to 1.20.5 ([#2229](https://github.com/f-eld-ch/sitrep/issues/2229)) - ([321a2c8](https://github.com/f-eld-ch/sitrep/commit/321a2c836ad4440327c4fd5fbf497322117331d2))
- *(deps)* Bump the turf group in /ui with 11 updates ([#2223](https://github.com/f-eld-ch/sitrep/issues/2223)) - ([53572fc](https://github.com/f-eld-ch/sitrep/commit/53572fc9da62f910258c63193254282d8fa47485))
- *(workflows)* Validate PR titles with pull_request instead of pull_request_target ([#2224](https://github.com/f-eld-ch/sitrep/issues/2224)) - ([ca2000e](https://github.com/f-eld-ch/sitrep/commit/ca2000e60065e3e829563fbb6a7f7aa75b195829))
- *(workflows)* Auto-assign only issues ([#2225](https://github.com/f-eld-ch/sitrep/issues/2225)) - ([071e0f3](https://github.com/f-eld-ch/sitrep/commit/071e0f301d177341814b2730248c9deb36ec932d))


## [26.12.0](https://github.com/f-eld-ch/sitrep/compare/v26.11.9..v26.12.0) - 2026-12-02

### ⛰️  Features

- *(map)* Update the swisstopo map styles and generate them with a script ([#2217](https://github.com/f-eld-ch/sitrep/issues/2217)) - ([8903208](https://github.com/f-eld-ch/sitrep/commit/89032086a489ffa87d12c5c5e4ed522de5507820))
- *(map)* Free colour and fill for lines and areas ([#2207](https://github.com/f-eld-ch/sitrep/issues/2207)) - ([11377dc](https://github.com/f-eld-ch/sitrep/commit/11377dc967bd5efde02e5180e07b6c9f42bfb129))
- *(release)* Add security policies and check alerts before a stable release ([#2199](https://github.com/f-eld-ch/sitrep/issues/2199)) - ([426f8be](https://github.com/f-eld-ch/sitrep/commit/426f8bed8cff9ad028b6472a2b71722bc4a6535a))

### 🐛 Bug Fixes

- *(map)* Replace the gzip-compressed @2x sprites and silence the style warnings ([#2218](https://github.com/f-eld-ch/sitrep/issues/2218)) - ([7b64c46](https://github.com/f-eld-ch/sitrep/commit/7b64c4631ddcfbdd48c5efa5a8dde4a9008cc5f4))
- *(map)* Rebuild the location search and search near the map first ([#2213](https://github.com/f-eld-ch/sitrep/issues/2213)) - ([13dd6e2](https://github.com/f-eld-ch/sitrep/commit/13dd6e283709f6732fcce5a78e48bfa0c7b7e9cd))
- *(map)* Use a fieldset for the colour rows, fixing the lint warning on develop ([#2216](https://github.com/f-eld-ch/sitrep/issues/2216)) - ([4c162e7](https://github.com/f-eld-ch/sitrep/commit/4c162e7764a04514db4432f9c44ec069a1515c09))
- *(map)* Label smoothed zones along the curve and space labels out ([#2211](https://github.com/f-eld-ch/sitrep/issues/2211)) - ([43e2489](https://github.com/f-eld-ch/sitrep/commit/43e2489b1a25e7e8fbe5c49da9c2668cd51a91c9))

### 📚 Documentation

- Document the security response process, maintainers and DCO ([#2198](https://github.com/f-eld-ch/sitrep/issues/2198)) - ([929e237](https://github.com/f-eld-ch/sitrep/commit/929e23756a19c631aac649d56eeec9aa59121f44))

### ⚙️  Other

- *(deps)* Prune and update the UI dependencies ([#2214](https://github.com/f-eld-ch/sitrep/issues/2214)) - ([0b623ef](https://github.com/f-eld-ch/sitrep/commit/0b623efcb7c3eee3e33d0c0ce97f4125c5128f3c))
- *(deps)* Bump the npm_and_yarn group across 1 directory with 2 updates ([#2212](https://github.com/f-eld-ch/sitrep/issues/2212)) - ([48e093a](https://github.com/f-eld-ch/sitrep/commit/48e093a5693c87c283be251ea071a8ae3ac1a505))
- *(deps)* Bump @uiw/react-md-editor from 4.2.5 to 4.2.6 in /ui ([#2203](https://github.com/f-eld-ch/sitrep/issues/2203)) - ([d0ad9cd](https://github.com/f-eld-ch/sitrep/commit/d0ad9cd713e994226d11dee2f6eccbb61cb00a37))
- *(deps)* Bump github.com/pressly/goose/v3 from 3.30.1 to 3.30.2 ([#2201](https://github.com/f-eld-ch/sitrep/issues/2201)) - ([738cef8](https://github.com/f-eld-ch/sitrep/commit/738cef8f1f79661afc24fa15f78826533c2c4ce9))
- *(ui)* Drop git-rev-sync and fail lint on warnings ([#2210](https://github.com/f-eld-ch/sitrep/issues/2210)) - ([38c2ff0](https://github.com/f-eld-ch/sitrep/commit/38c2ff045e6e2aa3b6ec1b1dacacfe3ddf66ff29))
- Stop building the retired main branch ([#2200](https://github.com/f-eld-ch/sitrep/issues/2200)) - ([9d17970](https://github.com/f-eld-ch/sitrep/commit/9d17970366aeb689a820c9fe3414a189e9f14dc3))


## [26.11.9](https://github.com/f-eld-ch/sitrep/compare/v26.11.8..v26.11.9) - 2026-11-30

### 🐛 Bug Fixes

- *(server)* Do not trace the liveness, readiness and health probes ([#2197](https://github.com/f-eld-ch/sitrep/issues/2197)) - ([fa12809](https://github.com/f-eld-ch/sitrep/commit/fa12809dbc852259c5a5874b300fe1a48cf1f992))

### ⚙️  Other

- *(deps)* Bump @uiw/react-md-editor from 4.2.4 to 4.2.5 in /ui ([#2195](https://github.com/f-eld-ch/sitrep/issues/2195)) - ([967eba9](https://github.com/f-eld-ch/sitrep/commit/967eba9bfd419ae9a84fca8e33454395be71210c))
- *(deps)* Bump i18next from 27.2.9 to 27.2.10 in /ui ([#2193](https://github.com/f-eld-ch/sitrep/issues/2193)) - ([42dcf50](https://github.com/f-eld-ch/sitrep/commit/42dcf50ef3e8818bb981d70bf732f935290eecc1))
- *(deps)* Bump maplibre-gl from 6.19.0 to 6.20.0 in /ui ([#2194](https://github.com/f-eld-ch/sitrep/issues/2194)) - ([8f15d98](https://github.com/f-eld-ch/sitrep/commit/8f15d98a2ae233b28d68ca18cd853c1a42fbe70e))


## [26.11.8](https://github.com/f-eld-ch/sitrep/compare/v26.11.7..v26.11.8) - 2026-11-27

### 🐛 Bug Fixes

- *(map)* Date a feature at the time given, and open messages of the active Nachrichtenkarte ([#2192](https://github.com/f-eld-ch/sitrep/issues/2192)) - ([9ba99d8](https://github.com/f-eld-ch/sitrep/commit/9ba99d86cf4072a8408d74170461edf2ed3ab37a))
- *(ui)* Import the style type from maplibre-gl ([#2162](https://github.com/f-eld-ch/sitrep/issues/2162)) - ([bcef19b](https://github.com/f-eld-ch/sitrep/commit/bcef19b50f1b44bcb5d6d895a29b86131ac8232a))

### ⚙️  Other

- *(deps)* Bump react-router from 8.5.2 to 8.5.3 in /ui ([#2185](https://github.com/f-eld-ch/sitrep/issues/2185)) - ([ef50cf4](https://github.com/f-eld-ch/sitrep/commit/ef50cf424e327307a38599cb712b5a7c53c93b72))
- *(deps)* Bump modernc.org/sqlite from 1.62.0 to 1.63.0 ([#2182](https://github.com/f-eld-ch/sitrep/issues/2182)) - ([6ad2801](https://github.com/f-eld-ch/sitrep/commit/6ad28010b72dd4a4156f8bc8e40e523b676f1768))
- *(deps)* Bump i18next from 27.2.7 to 27.2.9 in /ui ([#2186](https://github.com/f-eld-ch/sitrep/issues/2186)) - ([81490cd](https://github.com/f-eld-ch/sitrep/commit/81490cd43348dab51c147236260e89e03fd91339))
- *(deps)* Bump github.com/zitadel/oidc/v3 from 3.52.0 to 3.53.0 ([#2189](https://github.com/f-eld-ch/sitrep/issues/2189)) - ([2a5041a](https://github.com/f-eld-ch/sitrep/commit/2a5041a54a8fa70579d7a297ec8651639840796c))


## [26.11.7](https://github.com/f-eld-ch/sitrep/compare/v26.11.6..v26.11.7) - 2026-11-25

### 🐛 Bug Fixes

- *(map)* Show the time a saved feature was placed at in the time field ([#2187](https://github.com/f-eld-ch/sitrep/issues/2187)) - ([08ef636](https://github.com/f-eld-ch/sitrep/commit/08ef63625301e9ff52f271a397b855e0d54b118f))


## [26.11.6](https://github.com/f-eld-ch/sitrep/compare/v26.11.5..v26.11.6) - 2026-11-25

### ⛰️  Features

- *(feature)* Date a feature before its first placement time ([#2181](https://github.com/f-eld-ch/sitrep/issues/2181)) - ([301b7d6](https://github.com/f-eld-ch/sitrep/commit/301b7d6f258fb9a6eebcf36c5aa32314784f9cb0))

### 🐛 Bug Fixes

- *(map)* Draw the features of a layer switched to after the map has loaded ([#2180](https://github.com/f-eld-ch/sitrep/issues/2180)) - ([2cad003](https://github.com/f-eld-ch/sitrep/commit/2cad0034cb258f92021e41e5bc2d1899f600a009))


## [26.11.5](https://github.com/f-eld-ch/sitrep/compare/v26.11.4..v26.11.5) - 2026-11-25

### ⛰️  Features

- *(layer)* A new incident starts with the message map only ([#2173](https://github.com/f-eld-ch/sitrep/issues/2173)) - ([4993438](https://github.com/f-eld-ch/sitrep/commit/4993438180fa246b5399662c37a695a771de603d))
- *(map)* Upgrade the map export to v6 and add a BABS map header ([#2174](https://github.com/f-eld-ch/sitrep/issues/2174)) - ([4af9517](https://github.com/f-eld-ch/sitrep/commit/4af95176d386efc93f3d9d5501a5a7bf9b1735f2))
- *(map)* Improve map edit panel with with symbol search and curved flooded areas ([#2172](https://github.com/f-eld-ch/sitrep/issues/2172)) - ([cf1ddeb](https://github.com/f-eld-ch/sitrep/commit/cf1ddebba37cd2cd4c97d5ac8edf241c8f388349))
- *(map)* Put a marker where the search took the map ([#2171](https://github.com/f-eld-ch/sitrep/issues/2171)) - ([abfd99c](https://github.com/f-eld-ch/sitrep/commit/abfd99c17dbfe126a20418fb736a5ddcb9178bb0))

### 🐛 Bug Fixes

- *(map)* Translate the message map layer in the layer card of read-only maps ([#2146](https://github.com/f-eld-ch/sitrep/issues/2146)) - ([6ffa6d8](https://github.com/f-eld-ch/sitrep/commit/6ffa6d87db71e0b6d7db60c9e5e601f5006be9e4))
- *(service)* Don't flag expected conflicts and domain errors as trace errors ([#2159](https://github.com/f-eld-ch/sitrep/issues/2159)) - ([41a7011](https://github.com/f-eld-ch/sitrep/commit/41a7011cfc15ab089570b6de5cd7209b9f8359f2))
- *(ui)* Compute the pie slices without reassigning during render ([#2145](https://github.com/f-eld-ch/sitrep/issues/2145)) - ([75071d9](https://github.com/f-eld-ch/sitrep/commit/75071d9d47eba3455b7a52951f73866fb437b96e))

### 📚 Documentation

- *(readme)* Dev.sitrep.ch is restricted to selected users ([#2178](https://github.com/f-eld-ch/sitrep/issues/2178)) - ([b7ec19e](https://github.com/f-eld-ch/sitrep/commit/b7ec19e89011fb6fa60599d197a0120a0215ffa0))
- *(security)* Add the security assurance case ([#2153](https://github.com/f-eld-ch/sitrep/issues/2153)) - ([e9c801c](https://github.com/f-eld-ch/sitrep/commit/e9c801c4f9f82cfb15924fc2992a2979b446b539))
- Refresh README and developer documentation ([#2177](https://github.com/f-eld-ch/sitrep/issues/2177)) - ([c972df4](https://github.com/f-eld-ch/sitrep/commit/c972df4c7f9535e0288324365939ea1d5eb9259b))
- Move the administrator documentation to sitrep.ch ([#2158](https://github.com/f-eld-ch/sitrep/issues/2158)) - ([b4db2ed](https://github.com/f-eld-ch/sitrep/commit/b4db2edab649ae6fef189183ee407663eebf1c48))

### 🧪 Testing

- *(postgres)* Run PostgreSQL integration tests with testcontainers ([#2160](https://github.com/f-eld-ch/sitrep/issues/2160)) - ([1d4fe61](https://github.com/f-eld-ch/sitrep/commit/1d4fe610d3b9110a4353dade3b97225508a7ffee))
- *(ui)* Improve the UI test harness and fix the bugs it found ([#2150](https://github.com/f-eld-ch/sitrep/issues/2150)) - ([2a96a5c](https://github.com/f-eld-ch/sitrep/commit/2a96a5cce1ff29185f73604dbfa8c73dba0bfd9d))
- Raise the Go test coverage and fix the bugs it found ([#2149](https://github.com/f-eld-ch/sitrep/issues/2149)) - ([eed9fdf](https://github.com/f-eld-ch/sitrep/commit/eed9fdf60766dd8c0500749788898c688220b2d6))

### ⚙️  Other

- *(deps)* Bump i18next from 27.2.6 to 27.2.7 in /ui ([#2176](https://github.com/f-eld-ch/sitrep/issues/2176)) - ([e0b4a39](https://github.com/f-eld-ch/sitrep/commit/e0b4a39835960a557d1b8af78de04936a8755ab4))
- *(deps)* Bump github.com/labstack/echo/v5 from 5.4.6 to 5.4.7 ([#2175](https://github.com/f-eld-ch/sitrep/issues/2175)) - ([3836273](https://github.com/f-eld-ch/sitrep/commit/3836273a130719d86a66ac963d244f27aec50609))
- *(deps)* Bump i18next from 27.2.2 to 27.2.6 in /ui ([#2165](https://github.com/f-eld-ch/sitrep/issues/2165)) - ([e72c428](https://github.com/f-eld-ch/sitrep/commit/e72c428f7d62b7b08d65e65327901c2283bc33ef))
- *(deps)* Bump react-i18next from 18.0.2 to 18.0.3 in /ui ([#2154](https://github.com/f-eld-ch/sitrep/issues/2154)) - ([3286653](https://github.com/f-eld-ch/sitrep/commit/3286653e80e7e6bc32cfa86104832388c404b7ed))
- *(deps)* Bump react-dropzone from 20.2.0 to 20.2.1 in /ui ([#2155](https://github.com/f-eld-ch/sitrep/issues/2155)) - ([131d0f8](https://github.com/f-eld-ch/sitrep/commit/131d0f8a8492a40914d1c65ee605f09160626107))
- *(deps)* Bump i18next from 27.1.5 to 27.2.2 in /ui ([#2157](https://github.com/f-eld-ch/sitrep/issues/2157)) - ([8f13e07](https://github.com/f-eld-ch/sitrep/commit/8f13e079343c95d638782751013aa44f2f048e97))
- *(go)* Run the tests under the race detector ([#2151](https://github.com/f-eld-ch/sitrep/issues/2151)) - ([2f764e0](https://github.com/f-eld-ch/sitrep/commit/2f764e07baae5d1b28c5b6db5dd1ec82b0433976))
- *(go)* Credit tests for the code they run in other packages ([#2148](https://github.com/f-eld-ch/sitrep/issues/2148)) - ([4c7d105](https://github.com/f-eld-ch/sitrep/commit/4c7d10527de749972782f8af70537f6f016ec159))
- *(go)* Leave generated code out of the coverage report ([#2147](https://github.com/f-eld-ch/sitrep/issues/2147)) - ([6f415d2](https://github.com/f-eld-ch/sitrep/commit/6f415d2eb328fae11975730eaf2e7bb62ff8f053))


## [26.11.4](https://github.com/f-eld-ch/sitrep/compare/v26.11.3..v26.11.4) - 2026-11-19

### ⛰️  Features

- *(image)* Ship the UI SBOM in the container image for image scanners ([#2142](https://github.com/f-eld-ch/sitrep/issues/2142)) - ([54c0422](https://github.com/f-eld-ch/sitrep/commit/54c0422b2294847b1deb5836006dcfe317a47fc4))
- *(tiles)* Serve swisstopo vector tiles from sitrep, with offline support ([#2128](https://github.com/f-eld-ch/sitrep/issues/2128)) - ([dea26d6](https://github.com/f-eld-ch/sitrep/commit/dea26d6c2d88830ca76079abd37ae0d90795313f))

### 🐛 Bug Fixes

- *(image)* Correct license, created date, vendor and authors on container images ([#2139](https://github.com/f-eld-ch/sitrep/issues/2139)) - ([0f375cf](https://github.com/f-eld-ch/sitrep/commit/0f375cf1eea74530ac2395fc2fb9539afa19ed97))
- *(release)* Read the image digest from extra.Digest, add licenses to the UI SBOM ([#2141](https://github.com/f-eld-ch/sitrep/issues/2141)) - ([2fb32eb](https://github.com/f-eld-ch/sitrep/commit/2fb32ebcd9307a5ff5c119fc65934ce7dfdbd942))
- *(release)* Point the UI SBOM at ../ui, goreleaser runs syft from dist/ ([#2140](https://github.com/f-eld-ch/sitrep/issues/2140)) - ([d0f33e1](https://github.com/f-eld-ch/sitrep/commit/d0f33e15fd0a30761f09620546a702caca3589c9))
- *(scripts)* Make approve-dependabot-prs fail loudly and continue on errors ([#2125](https://github.com/f-eld-ch/sitrep/issues/2125)) - ([c2bfd40](https://github.com/f-eld-ch/sitrep/commit/c2bfd40f82b7ed3a33ee0c788a065074b0c585c5))
- *(ui)* Update babs-icons to 0.8.1 for the French Feuerwehr icon ([#2131](https://github.com/f-eld-ch/sitrep/issues/2131)) - ([64cb035](https://github.com/f-eld-ch/sitrep/commit/64cb0359ee0df1a289a46a341520e8993473ecd1))
- *(ui)* Translate the Nachrichtenkarte division in the triage picker ([#2130](https://github.com/f-eld-ch/sitrep/issues/2130)) - ([530952e](https://github.com/f-eld-ch/sitrep/commit/530952eb992d98fbc5d771d1dfde5733ee6bfeff))

### 📚 Documentation

- Add GOVERNANCE.md describing roles and decision making ([#2137](https://github.com/f-eld-ch/sitrep/issues/2137)) - ([6b05cb1](https://github.com/f-eld-ch/sitrep/commit/6b05cb19a5bbfe7f35b6e44f3becdea17adc7a6b))
- Add CONTRIBUTING.md with the requirements for contributions ([#2136](https://github.com/f-eld-ch/sitrep/issues/2136)) - ([7632e3d](https://github.com/f-eld-ch/sitrep/commit/7632e3d7096ef23940433eeea53cc216e487cf5c))

### ⚙️  Other

- *(deps)* Bump react-router from 8.5.1 to 8.5.2 in /ui ([#2135](https://github.com/f-eld-ch/sitrep/issues/2135)) - ([4d1b4a0](https://github.com/f-eld-ch/sitrep/commit/4d1b4a0013b9b7788b50e039ea3fe0d176cadc3d))
- *(deps)* Bump github.com/labstack/echo/v5 from 5.4.5 to 5.4.6 ([#2132](https://github.com/f-eld-ch/sitrep/issues/2132)) - ([a53c96e](https://github.com/f-eld-ch/sitrep/commit/a53c96edf415ffaeee103f9dd16e34704e74c95a))
- *(deps)* Bump @uiw/react-md-editor from 4.2.3 to 4.2.4 in /ui ([#2120](https://github.com/f-eld-ch/sitrep/issues/2120)) - ([f0b85b4](https://github.com/f-eld-ch/sitrep/commit/f0b85b4fde9dfa2df1c6388f20907def23408424))
- *(deps)* Bump i18next-browser-languagedetector in /ui ([#2121](https://github.com/f-eld-ch/sitrep/issues/2121)) - ([a7a866d](https://github.com/f-eld-ch/sitrep/commit/a7a866dcfa9d065f35702f16a9a89d9e6dbc0b9e))
- *(deps)* Bump html-react-parser from 6.1.9 to 6.1.10 in /ui ([#2122](https://github.com/f-eld-ch/sitrep/issues/2122)) - ([fd20e83](https://github.com/f-eld-ch/sitrep/commit/fd20e8368ede25ca8f84cb05b33c7facf2c59678))
- *(deps)* Bump maplibre-gl from 6.18.0 to 6.19.0 in /ui ([#2123](https://github.com/f-eld-ch/sitrep/issues/2123)) - ([5646d5e](https://github.com/f-eld-ch/sitrep/commit/5646d5ec0adbfdfb285535715008884755f4771b))
- *(deps)* Bump i18next from 27.1.3 to 27.1.5 in /ui ([#2124](https://github.com/f-eld-ch/sitrep/issues/2124)) - ([8825113](https://github.com/f-eld-ch/sitrep/commit/8825113d708a43ea18fd15ff4566180577d0e89f))
- *(release)* Attach the provenance to the release as .intoto.jsonl ([#2144](https://github.com/f-eld-ch/sitrep/issues/2144)) - ([96ac49e](https://github.com/f-eld-ch/sitrep/commit/96ac49ecf1305fe1fcabae718eff2330e6976809))
- *(release)* Allow the image attestation to create its storage record ([#2143](https://github.com/f-eld-ch/sitrep/issues/2143)) - ([4fc1bb2](https://github.com/f-eld-ch/sitrep/commit/4fc1bb214bd0767da788f48218f28b194a66b212))
- *(release)* Sign release artifacts and tags, attest build provenance ([#2138](https://github.com/f-eld-ch/sitrep/issues/2138)) - ([e382e88](https://github.com/f-eld-ch/sitrep/commit/e382e8810763e0bf84c26e474654f0e0005fada4))


## [26.11.3](https://github.com/f-eld-ch/sitrep/compare/v26.11.2..v26.11.3) - 2026-11-16

### ⛰️  Features

- *(helm)* Read the database URL from a separate Secret ([#2116](https://github.com/f-eld-ch/sitrep/issues/2116)) - ([5cd45fb](https://github.com/f-eld-ch/sitrep/commit/5cd45fb206d5a0f1ed0eb41593f1683c091c7c6c))

### ⚙️  Other

- *(deps)* Bump react-i18next from 18.0.1 to 18.0.2 in /ui ([#2118](https://github.com/f-eld-ch/sitrep/issues/2118)) - ([d5f4602](https://github.com/f-eld-ch/sitrep/commit/d5f4602c5ae310d47899836c52a86eca9d13a9a0))
- *(deps)* Bump i18next from 27.1.1 to 27.1.3 in /ui ([#2119](https://github.com/f-eld-ch/sitrep/issues/2119)) - ([11aacb5](https://github.com/f-eld-ch/sitrep/commit/11aacb544ba5dbc1ca46fa4cfa54d07074bd6168))


## [26.11.2](https://github.com/f-eld-ch/sitrep/compare/v26.11.1..v26.11.2) - 2026-11-16

### ⛰️  Features

- *(helm)* Add Helm chart published as OCI artifact ([#2113](https://github.com/f-eld-ch/sitrep/issues/2113)) - ([5371dc7](https://github.com/f-eld-ch/sitrep/commit/5371dc7f8968a10daea2945fec28e01321c044fa))
- *(release)* Add --chart flag to release the Helm chart ([#2114](https://github.com/f-eld-ch/sitrep/issues/2114)) - ([c6bdca3](https://github.com/f-eld-ch/sitrep/commit/c6bdca30b8c79479e6f1357e40db563ab1011583))

### 🐛 Bug Fixes

- *(build)* Give develop images a real creation time, labels and version tag ([#2115](https://github.com/f-eld-ch/sitrep/issues/2115)) - ([35d279b](https://github.com/f-eld-ch/sitrep/commit/35d279b3541caa1e398dc0e11e0f25537cd62dd2))

### ⚙️  Other

- *(deps)* Bump github.com/pressly/goose/v3 from 3.29.0 to 3.30.1 ([#2110](https://github.com/f-eld-ch/sitrep/issues/2110)) - ([c3b7b3e](https://github.com/f-eld-ch/sitrep/commit/c3b7b3ec22e31e792be6806a1dc32ae355eae31b))
- *(deps)* Bump github.com/labstack/echo/v5 from 5.4.4 to 5.4.5 ([#2109](https://github.com/f-eld-ch/sitrep/issues/2109)) - ([b718317](https://github.com/f-eld-ch/sitrep/commit/b7183171e4887496a9d2a3bccae672e02af27e96))
- *(deps)* Bump github.com/jackc/pgx/v5 from 5.12.0 to 5.13.0 ([#2111](https://github.com/f-eld-ch/sitrep/issues/2111)) - ([a9c04cd](https://github.com/f-eld-ch/sitrep/commit/a9c04cd48a07e13f4110400fec5767aae466b20d))
- *(deps)* Bump golang.org/x/crypto from 0.58.0 to 0.59.0 ([#2112](https://github.com/f-eld-ch/sitrep/issues/2112)) - ([414cf85](https://github.com/f-eld-ch/sitrep/commit/414cf8513823ff006bf831ffe691bee150c01f82))
- *(deps)* Bump github.com/zitadel/oidc/v3 from 3.51.17 to 3.52.0 ([#2105](https://github.com/f-eld-ch/sitrep/issues/2105)) - ([5cbeb87](https://github.com/f-eld-ch/sitrep/commit/5cbeb8780ae828e80f8bb6c3d9b148ea3bef0661))
- *(deps)* Bump proj4 from 2.22.0 to 2.23.0 in /ui ([#2108](https://github.com/f-eld-ch/sitrep/issues/2108)) - ([c4c89e6](https://github.com/f-eld-ch/sitrep/commit/c4c89e6fce9f83034a22b661feec6ff8efb99e0c))
- *(deps)* Bump maplibre-gl from 6.17.0 to 6.18.0 in /ui ([#2104](https://github.com/f-eld-ch/sitrep/issues/2104)) - ([3a067d4](https://github.com/f-eld-ch/sitrep/commit/3a067d4556ccad275c0c6418435214a66bf12eb8))


## [26.11.1](https://github.com/f-eld-ch/sitrep/compare/v26.11.0..v26.11.1) - 2026-11-11

### ⛰️  Features

- *(graphql)* Hide the review button for closed incidents without a review ([#2084](https://github.com/f-eld-ch/sitrep/issues/2084)) - ([6a291e9](https://github.com/f-eld-ch/sitrep/commit/6a291e98f287389bca17c36df5b1bc09d9f8bd60))

### 🐛 Bug Fixes

- *(resource)* Let the unit size follow a corrected headcount ([#2096](https://github.com/f-eld-ch/sitrep/issues/2096)) - ([09bbf00](https://github.com/f-eld-ch/sitrep/commit/09bbf008ee9b769b94fafd409db20145c4f09d97))
- *(ui)* Draw the removed-feature halo solid and soft like the others ([#2098](https://github.com/f-eld-ch/sitrep/issues/2098)) - ([aa7efad](https://github.com/f-eld-ch/sitrep/commit/aa7efadfa578fd79aa0b2fd80aa51165b38ddd32))
- *(ui)* Only draw on the Nachrichtenkarte layer in the Nachrichtenkarte ([#2097](https://github.com/f-eld-ch/sitrep/issues/2097)) - ([e4176a9](https://github.com/f-eld-ch/sitrep/commit/e4176a94c4705e405e9c7326e66337cf56196321))

### ⚙️  Other

- *(deps)* Bump i18next from 26.7.2 to 27.1.1 in /ui ([#2100](https://github.com/f-eld-ch/sitrep/issues/2100)) - ([c5ec7a0](https://github.com/f-eld-ch/sitrep/commit/c5ec7a0a040cbcc7852b3e39b1059a41e1e98ae4))
- *(deps)* Bump @apollo/client from 4.3.7 to 4.3.8 in /ui ([#2101](https://github.com/f-eld-ch/sitrep/issues/2101)) - ([7886698](https://github.com/f-eld-ch/sitrep/commit/7886698d0c5c8b3ba63ee4b19502b039f617bcf3))
- *(deps)* Bump modernc.org/sqlite from 1.61.1 to 1.62.0 ([#2099](https://github.com/f-eld-ch/sitrep/issues/2099)) - ([cdb2135](https://github.com/f-eld-ch/sitrep/commit/cdb213576b866cf9698d720ca4cfd398ff0bfe72))
- *(deps)* Bump @flipt-io/flipt-client-js from 0.6.0 to 0.7.0 in /ui ([#2087](https://github.com/f-eld-ch/sitrep/issues/2087)) - ([9edd90b](https://github.com/f-eld-ch/sitrep/commit/9edd90bc6466da4bc09ac9559d765a62b18ec453))
- *(deps)* Bump maplibre-gl from 6.16.0 to 6.17.0 in /ui ([#2090](https://github.com/f-eld-ch/sitrep/issues/2090)) - ([18b7595](https://github.com/f-eld-ch/sitrep/commit/18b7595195bdaacd277b4cd0f9d4038e48726dc4))
- *(deps)* Bump react-dropzone from 20.1.4 to 20.2.0 in /ui ([#2092](https://github.com/f-eld-ch/sitrep/issues/2092)) - ([83d3ab1](https://github.com/f-eld-ch/sitrep/commit/83d3ab19b34b816742086033168f483f0e5acaa5))
- *(deps)* Bump react-i18next from 17.1.13 to 18.0.1 in /ui ([#2086](https://github.com/f-eld-ch/sitrep/issues/2086)) - ([9bd3524](https://github.com/f-eld-ch/sitrep/commit/9bd352488079fa0abfcc343dec779ab281e10c35))
- *(deps)* Bump github.com/spf13/pflag from 1.0.10 to 1.1.0 ([#2080](https://github.com/f-eld-ch/sitrep/issues/2080)) - ([f8fc12b](https://github.com/f-eld-ch/sitrep/commit/f8fc12bad41880ac424377ce4b134053c0425f84))
- *(deps)* Bump @apollo/client from 4.3.6 to 4.3.7 in /ui ([#2082](https://github.com/f-eld-ch/sitrep/issues/2082)) - ([a54e897](https://github.com/f-eld-ch/sitrep/commit/a54e8979b09b28cce59e458fa3f0ae46418d07b5))
- *(deps)* Bump github.com/zitadel/oidc/v3 from 3.51.16 to 3.51.17 ([#2074](https://github.com/f-eld-ch/sitrep/issues/2074)) - ([c506a76](https://github.com/f-eld-ch/sitrep/commit/c506a7645f6235b0f5be6627e094d18c43f95cf6))
- *(deps)* Bump graphql from 17.0.2 to 17.1.0 in /ui ([#2076](https://github.com/f-eld-ch/sitrep/issues/2076)) - ([4e96430](https://github.com/f-eld-ch/sitrep/commit/4e9643045e58e50d8b7061991dc14231a45d439f))
- *(deps)* Bump i18next from 26.7.1 to 26.7.2 in /ui ([#2077](https://github.com/f-eld-ch/sitrep/issues/2077)) - ([0bfd527](https://github.com/f-eld-ch/sitrep/commit/0bfd527fb2d8705b4a16d14e69b849e1ce08e2c0))
- *(deps)* Bump react-i18next from 17.1.12 to 17.1.13 in /ui ([#2078](https://github.com/f-eld-ch/sitrep/issues/2078)) - ([770fa8c](https://github.com/f-eld-ch/sitrep/commit/770fa8c02f81cd90f7370e8d7c1b36113dcc67bb))
- *(flags)* Remove the released show-resources and new-triage-view flags ([#2073](https://github.com/f-eld-ch/sitrep/issues/2073)) - ([9243f31](https://github.com/f-eld-ch/sitrep/commit/9243f31aa3e617a86a3d10616987247a3df4ca27))


## [26.11.0](https://github.com/f-eld-ch/sitrep/compare/v26.10.2..v26.11.0) - 2026-11-04

### ⛰️  Features

- *(incident)* Add a review of an incident's messages and compare incidents ([#2049](https://github.com/f-eld-ch/sitrep/issues/2049)) - ([072a799](https://github.com/f-eld-ch/sitrep/commit/072a7992bc8dc70c6ab3bdb8a0cef5dc88084391))
- *(resource)* Correct name, contact and headcount in the triage view ([#2069](https://github.com/f-eld-ch/sitrep/issues/2069)) - ([13de0cb](https://github.com/f-eld-ch/sitrep/commit/13de0cba0b6b5117923012bdc2ed55e86c189daa))
- *(ui)* Enable earlyadopter for demo.sitrep.ch - ([d1f437e](https://github.com/f-eld-ch/sitrep/commit/d1f437eecabbaddce105c94dbead2127b83e6143))
- *(ui)* Enable earlyadopter for demo.sitrep.ch ([#2067](https://github.com/f-eld-ch/sitrep/issues/2067)) - ([80f832f](https://github.com/f-eld-ch/sitrep/commit/80f832f082e01e502864e3401623dcff1e015466))

### 🐛 Bug Fixes

- *(ui)* Look up feature messages in the incident that drew the feature ([#2048](https://github.com/f-eld-ch/sitrep/issues/2048)) - ([052a39f](https://github.com/f-eld-ch/sitrep/commit/052a39f34d9a21e6f4d41fedd18577b283b9f157))
- *(ui)* Remove the Schadenplatz step from the triage ([#2047](https://github.com/f-eld-ch/sitrep/issues/2047)) - ([37692cc](https://github.com/f-eld-ch/sitrep/commit/37692cc847f33c8d79a406eeaf948af691c4e00d))
- Upggrade postgres image in compose files ([#2066](https://github.com/f-eld-ch/sitrep/issues/2066)) - ([48eefea](https://github.com/f-eld-ch/sitrep/commit/48eefeaa1d08e29ade47a5d0be38498337de3330))

### ⚙️  Other

- *(deps)* Bump i18next from 26.5.12 to 26.7.1 in /ui ([#2057](https://github.com/f-eld-ch/sitrep/issues/2057)) - ([9f70921](https://github.com/f-eld-ch/sitrep/commit/9f709216d62aa5287b88a7d984ccd1f5287f313b))
- *(deps)* Bump glob and minimatch to patched versions ([#2070](https://github.com/f-eld-ch/sitrep/issues/2070)) - ([fb3a725](https://github.com/f-eld-ch/sitrep/commit/fb3a725d2b4071a6186a1679f4f562fae77d03fe))
- *(deps)* Bump @uiw/react-md-editor from 4.1.6 to 4.2.3 in /ui ([#2064](https://github.com/f-eld-ch/sitrep/issues/2064)) - ([71481b1](https://github.com/f-eld-ch/sitrep/commit/71481b1268c33ba3254ce42d1d643a06797b1e54))
- *(deps)* Bump github.com/labstack/echo/v5 from 5.4.2 to 5.4.4 ([#2054](https://github.com/f-eld-ch/sitrep/issues/2054)) - ([a3454cf](https://github.com/f-eld-ch/sitrep/commit/a3454cfdcc725b19f920324d8277e2dbc249cc6d))
- *(deps)* Bump i18next-browser-languagedetector in /ui ([#2058](https://github.com/f-eld-ch/sitrep/issues/2058)) - ([cb4dadd](https://github.com/f-eld-ch/sitrep/commit/cb4dadd0519831c42b67e43d432fd1bd2afd5583))
- *(deps)* Bump github.com/jackc/pgx/v5 from 5.11.0 to 5.12.0 ([#2060](https://github.com/f-eld-ch/sitrep/issues/2060)) - ([31e1dfa](https://github.com/f-eld-ch/sitrep/commit/31e1dfa3b568a858703357b5a3b6adf644abe407))
- *(deps)* Bump modernc.org/sqlite from 1.61.0 to 1.61.1 ([#2061](https://github.com/f-eld-ch/sitrep/issues/2061)) - ([777a1ac](https://github.com/f-eld-ch/sitrep/commit/777a1ac4497d4c8897778aad2f5dd7d804917ef3))
- *(deps)* Bump react-i18next from 17.1.9 to 17.1.12 in /ui ([#2062](https://github.com/f-eld-ch/sitrep/issues/2062)) - ([95f3497](https://github.com/f-eld-ch/sitrep/commit/95f3497e73a623680a152e23e0d6a5ae52932a5b))
- *(deps)* Bump @apollo/client from 4.3.5 to 4.3.6 in /ui ([#2063](https://github.com/f-eld-ch/sitrep/issues/2063)) - ([9c590b0](https://github.com/f-eld-ch/sitrep/commit/9c590b09661e01bffb46eee3aadc9b9ae8627291))
- *(deps)* Bump i18next from 26.5.11 to 26.5.12 in /ui ([#2053](https://github.com/f-eld-ch/sitrep/issues/2053)) - ([a4e488f](https://github.com/f-eld-ch/sitrep/commit/a4e488fa6ae0e06ac34e85172f8e9a0033a4980c))
- *(deps)* Bump react-router from 8.5.0 to 8.5.1 in /ui ([#2045](https://github.com/f-eld-ch/sitrep/issues/2045)) - ([e3bc30a](https://github.com/f-eld-ch/sitrep/commit/e3bc30af5066efa4e61048172cd0ae50ba27aed8))
- *(release)* Rebuild sitrep.ch from the release job ([#2071](https://github.com/f-eld-ch/sitrep/issues/2071)) - ([2539e33](https://github.com/f-eld-ch/sitrep/commit/2539e3357569fbaf3b5c48f8e60e01752600d17b))
- *(ui)* Remove new-triage-view and show-resources flags from code ([#2068](https://github.com/f-eld-ch/sitrep/issues/2068)) - ([29a31c0](https://github.com/f-eld-ch/sitrep/commit/29a31c01c788fec1713be8ed53c6df3271a9d804))


## [26.10.2](https://github.com/f-eld-ch/sitrep/compare/v26.10.1..v26.10.2) - 2026-10-28

### ⛰️  Features

- *(ui)* Link changelog on sitrep.ch and add documentation menu item ([#2041](https://github.com/f-eld-ch/sitrep/issues/2041)) - ([253665c](https://github.com/f-eld-ch/sitrep/commit/253665c205bcf1bd87330e9dc6485353b92d5412))

### 🐛 Bug Fixes

- *(ui)* Make Navbar version link test independent of the git tag ([#2043](https://github.com/f-eld-ch/sitrep/issues/2043)) - ([9a0bd1c](https://github.com/f-eld-ch/sitrep/commit/9a0bd1c28ec480a176d7ffb53ba99e0fef9a19b4))
- *(ui)* Improve triage view ([#2039](https://github.com/f-eld-ch/sitrep/issues/2039)) - ([b8b5c64](https://github.com/f-eld-ch/sitrep/commit/b8b5c64f2aa0e202e49409724e722774ca40f914))
- *(ui)* Upgrade dependencies and yarn ([#2035](https://github.com/f-eld-ch/sitrep/issues/2035)) - ([f807bc1](https://github.com/f-eld-ch/sitrep/commit/f807bc159152a0e795d4a6675bebe1bd57c238c5))

### ⚙️  Other

- *(deps)* Bump babs-icons packages from 0.7.0 to 0.8.0 in /ui ([#2042](https://github.com/f-eld-ch/sitrep/issues/2042)) - ([27c9ebc](https://github.com/f-eld-ch/sitrep/commit/27c9ebc1f599db1a9dc8d3af6575188f58e91241))
- *(deps)* Bump github.com/samber/slog-multi from 1.8.0 to 1.9.0 ([#2036](https://github.com/f-eld-ch/sitrep/issues/2036)) - ([d2e6ba4](https://github.com/f-eld-ch/sitrep/commit/d2e6ba41fdfdb47c17319641f1b0a55bc11edba7))
- *(deps)* Bump maplibre-gl from 6.15.0 to 6.16.0 in /ui ([#2038](https://github.com/f-eld-ch/sitrep/issues/2038)) - ([954f667](https://github.com/f-eld-ch/sitrep/commit/954f667bebe9c19571e099761d7a9c4412f35794))
- *(deps)* Bump github.com/99designs/gqlgen from 0.17.95 to 0.17.98 ([#2024](https://github.com/f-eld-ch/sitrep/issues/2024)) - ([ca87358](https://github.com/f-eld-ch/sitrep/commit/ca87358efa06b344a5fa3cc1ac604133b607d2c1))
- *(deps)* Bump the npm_and_yarn group across 1 directory with 2 updates ([#2034](https://github.com/f-eld-ch/sitrep/issues/2034)) - ([ae3ed83](https://github.com/f-eld-ch/sitrep/commit/ae3ed832c7ac921159e03e25ab6a1c7da77ea6d8))
- *(deps)* Bump react-i18next from 17.1.5 to 17.1.9 in /ui ([#2029](https://github.com/f-eld-ch/sitrep/issues/2029)) - ([9d178c4](https://github.com/f-eld-ch/sitrep/commit/9d178c45dbf2ef24630551a2b7b6b49ef3e66b9f))
- *(deps)* Bump github.com/vektah/gqlparser/v2 from 2.5.63 to 2.5.64 ([#2022](https://github.com/f-eld-ch/sitrep/issues/2022)) - ([d498a58](https://github.com/f-eld-ch/sitrep/commit/d498a58a19c5a731e6dce6a74b3807f7695177bc))
- *(deps)* Bump maplibre-gl from 6.15.0 to 6.16.0 in /ui ([#2028](https://github.com/f-eld-ch/sitrep/issues/2028)) - ([c86601f](https://github.com/f-eld-ch/sitrep/commit/c86601f6ca9d0c8daa4fc4d8f6f21b5a5984d12b))
- *(deps)* Bump github.com/labstack/echo/v5 from 5.4.0 to 5.4.2 ([#2023](https://github.com/f-eld-ch/sitrep/issues/2023)) - ([1a4a523](https://github.com/f-eld-ch/sitrep/commit/1a4a523848d185652c02ed35f2fccd1245530632))
- *(deps)* Bump modernc.org/sqlite from 1.60.1 to 1.61.0 ([#2025](https://github.com/f-eld-ch/sitrep/issues/2025)) - ([c227ada](https://github.com/f-eld-ch/sitrep/commit/c227adac0604bc8931c382f5f7731ee8011f4510))
- *(deps)* Bump @uiw/react-md-editor from 4.1.3 to 4.1.5 in /ui ([#2030](https://github.com/f-eld-ch/sitrep/issues/2030)) - ([c0235aa](https://github.com/f-eld-ch/sitrep/commit/c0235aa987cd10944aeb9409d48ebc7e9964427f))
- *(deps)* Bump i18next from 26.5.7 to 26.5.11 in /ui ([#2027](https://github.com/f-eld-ch/sitrep/issues/2027)) - ([d341a7e](https://github.com/f-eld-ch/sitrep/commit/d341a7e7475f13bbc8ca453929fd418ea7981d74))
- *(deps)* Bump @uiw/react-md-editor from 4.1.2 to 4.1.3 in /ui ([#2012](https://github.com/f-eld-ch/sitrep/issues/2012)) - ([8079249](https://github.com/f-eld-ch/sitrep/commit/80792495691572dc88afe2aabec2570f5ca8eec0))
- *(deps)* Bump react-i18next from 17.1.0 to 17.1.5 in /ui ([#2017](https://github.com/f-eld-ch/sitrep/issues/2017)) - ([c6210f4](https://github.com/f-eld-ch/sitrep/commit/c6210f49f3db160f9e49a8758df5544810d57dcd))
- *(deps)* Bump i18next from 26.5.3 to 26.5.7 in /ui ([#2018](https://github.com/f-eld-ch/sitrep/issues/2018)) - ([683c847](https://github.com/f-eld-ch/sitrep/commit/683c84714e0aefa281f405a169b6f74fc8be55c8))

### Security

- *(ui)* Fix dependency alerts and drop obsolete resolutions ([#2040](https://github.com/f-eld-ch/sitrep/issues/2040)) - ([5e861b3](https://github.com/f-eld-ch/sitrep/commit/5e861b3cb2cef385ec3c469155cd979632a232c8))


## [26.10.1](https://github.com/f-eld-ch/sitrep/compare/v26.10.0..v26.10.1) - 2026-10-21

### ⛰️  Features

- *(ui)* Explain empty Mittel, casualty, triage and Nachrichtenkarte views ([#2007](https://github.com/f-eld-ch/sitrep/issues/2007)) - ([4fadf26](https://github.com/f-eld-ch/sitrep/commit/4fadf2693a15714b2583cc209fc6a719812ae382))
- Nachrichtenkarte rework — message-driven, time-aware Lagebild ([#1950](https://github.com/f-eld-ch/sitrep/issues/1950)) - ([01e15de](https://github.com/f-eld-ch/sitrep/commit/01e15defd0c41276d823142e1019e3e955dbea99))

### 🐛 Bug Fixes

- *(ui)* Align de/fr/it translations with the BABS terminology ([#1956](https://github.com/f-eld-ch/sitrep/issues/1956)) - ([b589429](https://github.com/f-eld-ch/sitrep/commit/b589429acd84cf10db287bf9e556304f330f6b72))

### 📚 Documentation

- *(readme)* Demo runs the latest release, dev runs develop ([#1973](https://github.com/f-eld-ch/sitrep/issues/1973)) - ([0c78524](https://github.com/f-eld-ch/sitrep/commit/0c78524ccd79502b53f0fbe2e58f46d4ae528558))

### ⚡ Performance

- Use indexes for the resource list and drop a redundant casualty index ([#2008](https://github.com/f-eld-ch/sitrep/issues/2008)) - ([9892ad7](https://github.com/f-eld-ch/sitrep/commit/9892ad7a03d9b6e92e9a278cd2100f858353155a))

### ⚙️  Other

- *(deps)* Bump maplibre-gl from 6.14.0 to 6.15.0 in /ui ([#2005](https://github.com/f-eld-ch/sitrep/issues/2005)) - ([6553d78](https://github.com/f-eld-ch/sitrep/commit/6553d78ae5314db9ffbe859152af323ab5af2c9d))
- *(deps)* Bump html-react-parser from 6.1.8 to 6.1.9 in /ui ([#2004](https://github.com/f-eld-ch/sitrep/issues/2004)) - ([7482536](https://github.com/f-eld-ch/sitrep/commit/748253651fbc1f36c38035803e61b59e5ec4594d))
- *(deps)* Bump @apollo/client from 4.3.4 to 4.3.5 in /ui ([#2006](https://github.com/f-eld-ch/sitrep/issues/2006)) - ([02ff880](https://github.com/f-eld-ch/sitrep/commit/02ff880c91525f0707f98307102f067310ee0f97))
- *(deps)* Bump react-dropzone from 20.1.3 to 20.1.4 in /ui ([#1995](https://github.com/f-eld-ch/sitrep/issues/1995)) - ([1d980bc](https://github.com/f-eld-ch/sitrep/commit/1d980bccdf4673808c8016399ef597f1dd554271))
- *(deps)* Bump github.com/vektah/gqlparser/v2 from 2.5.62 to 2.5.63 ([#1991](https://github.com/f-eld-ch/sitrep/issues/1991)) - ([6ca79f6](https://github.com/f-eld-ch/sitrep/commit/6ca79f6f9b00d12dbc6d3d0fbef7d84d490ef439))
- *(deps)* Bump github.com/zitadel/oidc/v3 from 3.51.14 to 3.51.16 ([#1992](https://github.com/f-eld-ch/sitrep/issues/1992)) - ([3b83b75](https://github.com/f-eld-ch/sitrep/commit/3b83b759fd1be06320c37219702951e2ccea1472))
- *(deps)* Bump react-i18next from 17.0.20 to 17.1.0 in /ui ([#1997](https://github.com/f-eld-ch/sitrep/issues/1997)) - ([1f7aa12](https://github.com/f-eld-ch/sitrep/commit/1f7aa129a85c39c639b975f07066e172aade67d2))
- *(deps)* Bump react-router from 8.4.0 to 8.5.0 in /ui ([#1998](https://github.com/f-eld-ch/sitrep/issues/1998)) - ([a297c3b](https://github.com/f-eld-ch/sitrep/commit/a297c3b75e8ae53ba30ee98e9d26194a94507d9b))
- *(deps)* Bump maplibre-gl from 6.14.0 to 6.15.0 in /ui ([#1994](https://github.com/f-eld-ch/sitrep/issues/1994)) - ([7c0f728](https://github.com/f-eld-ch/sitrep/commit/7c0f7284663da131772b8898fe1691eac644efde))
- *(deps)* Bump i18next from 26.4.7 to 26.5.3 in /ui ([#1999](https://github.com/f-eld-ch/sitrep/issues/1999)) - ([692c651](https://github.com/f-eld-ch/sitrep/commit/692c651ba9be6b7f18b011c51f16ac9c63b9630a))
- *(deps)* Bump i18next from 26.4.6 to 26.4.7 in /ui ([#1987](https://github.com/f-eld-ch/sitrep/issues/1987)) - ([f5a8d7c](https://github.com/f-eld-ch/sitrep/commit/f5a8d7c6147f606b1068e0d7091212d7dcc5a118))
- *(deps)* Bump react-i18next from 17.0.17 to 17.0.20 in /ui ([#1989](https://github.com/f-eld-ch/sitrep/issues/1989)) - ([1730f45](https://github.com/f-eld-ch/sitrep/commit/1730f454e28121edb33478a23c3fdb3f6e546e51))
- *(deps)* Bump @apollo/client from 4.3.3 to 4.3.4 in /ui ([#1990](https://github.com/f-eld-ch/sitrep/issues/1990)) - ([2350e95](https://github.com/f-eld-ch/sitrep/commit/2350e956b0f00f659fbf6abfd1c6e6ca71543d44))
- *(deps)* Bump @watergis/maplibre-gl-export in /ui ([#1983](https://github.com/f-eld-ch/sitrep/issues/1983)) - ([186a811](https://github.com/f-eld-ch/sitrep/commit/186a8118bcd9bb90f3e616eb32a84f3c173fdd7f))
- *(deps)* Bump react-i18next from 17.0.16 to 17.0.17 in /ui ([#1984](https://github.com/f-eld-ch/sitrep/issues/1984)) - ([5b3c340](https://github.com/f-eld-ch/sitrep/commit/5b3c340678551ee6082602ef31070f383e89e9e6))
- *(deps)* Bump maplibre-gl from 6.13.0 to 6.14.0 in /ui ([#1985](https://github.com/f-eld-ch/sitrep/issues/1985)) - ([a2ab896](https://github.com/f-eld-ch/sitrep/commit/a2ab8963a467b5a890b6b502174c70a819e88d66))
- *(deps)* Bump i18next from 26.4.5 to 26.4.6 in /ui ([#1986](https://github.com/f-eld-ch/sitrep/issues/1986)) - ([7c5051c](https://github.com/f-eld-ch/sitrep/commit/7c5051cf42f289f9de273cdfcba55822caf71c43))
- *(deps)* Bump github.com/zitadel/oidc/v3 from 3.51.13 to 3.51.14 ([#1959](https://github.com/f-eld-ch/sitrep/issues/1959)) - ([961d795](https://github.com/f-eld-ch/sitrep/commit/961d795a3d88b2305ec5aebdc0c08fb4f0e94008))
- *(deps)* Bump react-dropzone from 20.1.2 to 20.1.3 in /ui ([#1963](https://github.com/f-eld-ch/sitrep/issues/1963)) - ([a3f1ba1](https://github.com/f-eld-ch/sitrep/commit/a3f1ba18bfae93a7bab86047d36d1c2dfccd774c))
- *(deps)* Bump github.com/pressly/goose/v3 from 3.28.0 to 3.29.0 ([#1976](https://github.com/f-eld-ch/sitrep/issues/1976)) - ([fd7dfec](https://github.com/f-eld-ch/sitrep/commit/fd7dfec99172c9f7aceaff1587b6b352d3eacd8f))
- *(deps)* Bump i18next from 26.4.2 to 26.4.5 in /ui ([#1977](https://github.com/f-eld-ch/sitrep/issues/1977)) - ([c89f76c](https://github.com/f-eld-ch/sitrep/commit/c89f76c3c177aae504301efa1f0722b988518488))
- *(deps)* Bump uuid from 14.0.2 to 14.0.3 in /ui ([#1967](https://github.com/f-eld-ch/sitrep/issues/1967)) - ([d1db360](https://github.com/f-eld-ch/sitrep/commit/d1db36002729c56f034b459c3ab64f348d3dfb58))
- *(deps)* Bump maplibre-gl from 6.13.0 to 6.14.0 in /ui ([#1966](https://github.com/f-eld-ch/sitrep/issues/1966)) - ([d564881](https://github.com/f-eld-ch/sitrep/commit/d5648813d30ccb2cbed43bde4cca4895d035fa2d))
- *(deps)* Bump github.com/vektah/gqlparser/v2 from 2.5.60 to 2.5.62 ([#1960](https://github.com/f-eld-ch/sitrep/issues/1960)) - ([2406fa7](https://github.com/f-eld-ch/sitrep/commit/2406fa7e41a6b75f1b0235d5acaa453605b2174b))
- *(deps)* Bump github.com/exaring/otelpgx from 0.12.1 to 0.13.0 ([#1958](https://github.com/f-eld-ch/sitrep/issues/1958)) - ([5585c12](https://github.com/f-eld-ch/sitrep/commit/5585c1206b2bf22f0af5200d150365e69c01dc9c))
- *(deps)* Bump golang.org/x/crypto from 0.57.0 to 0.58.0 ([#1961](https://github.com/f-eld-ch/sitrep/issues/1961)) - ([027acf7](https://github.com/f-eld-ch/sitrep/commit/027acf74cf2d37da0a35b06f3c04476cb33df8de))
- *(deps)* Bump the react group in /ui with 2 updates ([#1975](https://github.com/f-eld-ch/sitrep/issues/1975)) - ([3295785](https://github.com/f-eld-ch/sitrep/commit/329578548aa3fd9ed5191a54e12d88f7a324e803))
- *(deps)* Bump github.com/exaring/otelpgx from 0.12.0 to 0.12.1 ([#1951](https://github.com/f-eld-ch/sitrep/issues/1951)) - ([79fa4eb](https://github.com/f-eld-ch/sitrep/commit/79fa4eb11e81adb70e45bf90e8884aa3dc99e0e6))
- *(deps)* Bump github.com/zitadel/oidc/v3 from 3.51.11 to 3.51.13 ([#1952](https://github.com/f-eld-ch/sitrep/issues/1952)) - ([d224e00](https://github.com/f-eld-ch/sitrep/commit/d224e00088469242a86ffaae5b12244432bf551e))
- *(deps)* Bump @apollo/client from 4.3.2 to 4.3.3 in /ui ([#1949](https://github.com/f-eld-ch/sitrep/issues/1949)) - ([c321f13](https://github.com/f-eld-ch/sitrep/commit/c321f132a08c60f973b75c2293798b8166e9158b))
- *(deps)* Bump maplibre-gl from 6.11.2 to 6.13.0 in /ui ([#1948](https://github.com/f-eld-ch/sitrep/issues/1948)) - ([c8a79fb](https://github.com/f-eld-ch/sitrep/commit/c8a79fbf19411583c3ba4ad8ee5cf0e41f3eb051))
- *(go)* Bump golangci-lint to v2.14.0 ([#1954](https://github.com/f-eld-ch/sitrep/issues/1954)) - ([693ac24](https://github.com/f-eld-ch/sitrep/commit/693ac2406a793479100598acb0a4ccbe2b374aba))
- *(prs)* Fix Dependabot PR titles before the conventional commit check ([#1979](https://github.com/f-eld-ch/sitrep/issues/1979)) - ([43e7aed](https://github.com/f-eld-ch/sitrep/commit/43e7aedc4c697e84008ae8ee1387eccf94806d73))
- *(website)* Rebuild sitrep.ch when a release is published ([#1978](https://github.com/f-eld-ch/sitrep/issues/1978)) - ([4e461e0](https://github.com/f-eld-ch/sitrep/commit/4e461e0df011b636e2e735d0712ccad2718c0b20))


## [26.10.0](https://github.com/f-eld-ch/sitrep/compare/v26.9.9..v26.10.0) - 2026-10-08

### ⛰️  Features

- Reactivate relieved resources and improve resource/casualty views ([#1933](https://github.com/f-eld-ch/sitrep/issues/1933)) - ([882f737](https://github.com/f-eld-ch/sitrep/commit/882f737e76b1bcbd496e468470bfcf4ee72b22e9))

### 🐛 Bug Fixes

- *(triage)* Allow decrementing casualties again after saved delta ([#1945](https://github.com/f-eld-ch/sitrep/issues/1945)) - ([8e0d062](https://github.com/f-eld-ch/sitrep/commit/8e0d062da0238460c0f725fa6a193099cf10a8c3))
- *(ui)* Stop service-worker update prompt from lingering after update ([#1946](https://github.com/f-eld-ch/sitrep/issues/1946)) - ([67ed469](https://github.com/f-eld-ch/sitrep/commit/67ed469e5043d51841d871662e6ae2648b47040c))
- Correct casualties when re-triaging a message ([#1918](https://github.com/f-eld-ch/sitrep/issues/1918)) - ([5e0b4fc](https://github.com/f-eld-ch/sitrep/commit/5e0b4fc9edb64080e14211e079639c7c8a5a5430))

### ⚙️  Other

- *(deps)* Bump github.com/vektah/gqlparser/v2 from 2.5.59 to 2.5.60 ([#1936](https://github.com/f-eld-ch/sitrep/issues/1936)) - ([802b6f7](https://github.com/f-eld-ch/sitrep/commit/802b6f7252dbe534ec85411a954584a2ed4f772e))
- *(deps)* Bump maplibre-gl from 6.11.2 to 6.13.0 in /ui ([#1943](https://github.com/f-eld-ch/sitrep/issues/1943)) - ([2118ea9](https://github.com/f-eld-ch/sitrep/commit/2118ea97b2b896a1b1178fd455e0655b3f6272f8))
- *(deps)* Bump react-i18next from 17.0.15 to 17.0.16 in /ui ([#1939](https://github.com/f-eld-ch/sitrep/issues/1939)) - ([2ab84ef](https://github.com/f-eld-ch/sitrep/commit/2ab84efb7ccfa2af7f4d2074cc146fbaec9660ac))
- *(deps)* Bump @apollo/client from 4.3.1 to 4.3.2 in /ui ([#1938](https://github.com/f-eld-ch/sitrep/issues/1938)) - ([ca4a3dc](https://github.com/f-eld-ch/sitrep/commit/ca4a3dc7e2ef38a4ade78fec5bcf7ca0476a63c4))
- *(deps)* Bump the npm_and_yarn group across 1 directory with 2 updates ([#1935](https://github.com/f-eld-ch/sitrep/issues/1935)) - ([3490868](https://github.com/f-eld-ch/sitrep/commit/34908685dba5374a642a3a4a2b4e08980cb516d3))
- *(deps)* Bump ol from 10.10.0 to 10.11.0 in /ui ([#1927](https://github.com/f-eld-ch/sitrep/issues/1927)) - ([cfb88e1](https://github.com/f-eld-ch/sitrep/commit/cfb88e1513862a792b426332c94acc4c3bc6cb00))
- *(deps)* Bump the otel group across 1 directory with 9 updates ([#1931](https://github.com/f-eld-ch/sitrep/issues/1931)) - ([236b8be](https://github.com/f-eld-ch/sitrep/commit/236b8be3878f4ac7e5625ec0b8a251ec79a24cf4))
- *(deps)* Bump the npm_and_yarn group across 1 directory with 2 updates ([#1934](https://github.com/f-eld-ch/sitrep/issues/1934)) - ([b2c28ad](https://github.com/f-eld-ch/sitrep/commit/b2c28addc40a23c58dd9ba92b368efc6ddbfb2b6))
- *(deps)* Bump github.com/zitadel/oidc/v3 from 3.51.8 to 3.51.11 ([#1924](https://github.com/f-eld-ch/sitrep/issues/1924)) - ([3aa9cae](https://github.com/f-eld-ch/sitrep/commit/3aa9caefc28c2a366a7551d69dcf5b79567ce6e8))
- *(deps)* Bump http-cache-semantics ([#1932](https://github.com/f-eld-ch/sitrep/issues/1932)) - ([5802650](https://github.com/f-eld-ch/sitrep/commit/5802650d93a9f7559411fdbf8299e44e402181e8))
- *(deps)* Bump modernc.org/sqlite from 1.59.0 to 1.60.1 ([#1921](https://github.com/f-eld-ch/sitrep/issues/1921)) - ([c3a198f](https://github.com/f-eld-ch/sitrep/commit/c3a198f7ef84f5fe5f402a64f871868d0578b569))
- *(deps)* Bump @flipt-io/flipt-client-js from 0.5.1 to 0.6.0 in /ui ([#1928](https://github.com/f-eld-ch/sitrep/issues/1928)) - ([9369261](https://github.com/f-eld-ch/sitrep/commit/9369261e88568f9d69d810c1a01cee82f905f5d6))
- *(deps)* Bump maplibre-gl from 6.11.2 to 6.12.0 in /ui ([#1926](https://github.com/f-eld-ch/sitrep/issues/1926)) - ([29b5a50](https://github.com/f-eld-ch/sitrep/commit/29b5a5060a923822519fbd9efc7ae5b7188a8b69))
- *(deps)* Replace echo-opentelemetry with echo-otel/v5 ([#1919](https://github.com/f-eld-ch/sitrep/issues/1919)) - ([ced15b3](https://github.com/f-eld-ch/sitrep/commit/ced15b3cfba96ca0091c29949c7888cdd30fd616))
- *(deps)* Bump github.com/vektah/gqlparser/v2 from 2.5.58 to 2.5.59 ([#1925](https://github.com/f-eld-ch/sitrep/issues/1925)) - ([1183006](https://github.com/f-eld-ch/sitrep/commit/1183006448da119c8ef9d6c2536d1cc5ede7af60))
- *(deps)* Bump github.com/labstack/echo-opentelemetry ([#1913](https://github.com/f-eld-ch/sitrep/issues/1913)) - ([49dd2f8](https://github.com/f-eld-ch/sitrep/commit/49dd2f8d57900e907aa4be6a2ea7d7a54c4832c9))
- *(deps)* Bump the npm_and_yarn group across 1 directory with 3 updates ([#1917](https://github.com/f-eld-ch/sitrep/issues/1917)) - ([ccd9901](https://github.com/f-eld-ch/sitrep/commit/ccd990172c602634ba214ea394d203d9c4021040))
- *(deps)* Bump github.com/labstack/echo/v5 from 5.3.1 to 5.4.0 ([#1914](https://github.com/f-eld-ch/sitrep/issues/1914)) - ([17f73e1](https://github.com/f-eld-ch/sitrep/commit/17f73e1b00f42e55720507c0a349b845262ce1ba))
- *(deps)* Bump github.com/zitadel/oidc/v3 from 3.51.6 to 3.51.8 ([#1915](https://github.com/f-eld-ch/sitrep/issues/1915)) - ([03d0b79](https://github.com/f-eld-ch/sitrep/commit/03d0b79880e56ad9b81b67da7875008e8118b9a7))
- *(ui)* Improve UI linter configuration - ([be557c1](https://github.com/f-eld-ch/sitrep/commit/be557c1a6c3c865c6f37eb246cb62cee6df4c6bc))


## [26.9.9](https://github.com/f-eld-ch/sitrep/compare/v26.9.8..v26.9.9) - 2026-09-29

### ⛰️  Features

- *(ui)* Update earlyAdopter flags with new domainHash - ([4b07468](https://github.com/f-eld-ch/sitrep/commit/4b07468b8dbd691d9f9e05a9e50a46753b72c98a))
- *(ui)* Move earlyAdopters flags to domainHash approach - ([436ce10](https://github.com/f-eld-ch/sitrep/commit/436ce10b55f1328dc9665b08bca6b3c48bf9c7cc))

### ⚙️  Other

- *(deps)* Bump github.com/vektah/gqlparser/v2 from 2.5.37 to 2.5.58 ([#1905](https://github.com/f-eld-ch/sitrep/issues/1905)) - ([cbf46b0](https://github.com/f-eld-ch/sitrep/commit/cbf46b07c689003cd2071d066bbabbb830d73888))
- *(deps)* Bump ip-address ([#1910](https://github.com/f-eld-ch/sitrep/issues/1910)) - ([710a63e](https://github.com/f-eld-ch/sitrep/commit/710a63e95e267395e526e3e4e0c67783cef29f23))
- *(deps)* Bump github.com/zitadel/oidc/v3 from 3.51.3 to 3.51.6 ([#1906](https://github.com/f-eld-ch/sitrep/issues/1906)) - ([54d908c](https://github.com/f-eld-ch/sitrep/commit/54d908c4d7d63d13d1242c8eb70dbe5eaea1d91b))


## [26.9.8](https://github.com/f-eld-ch/sitrep/compare/v26.9.7..v26.9.8) - 2026-09-28

### ⛰️  Features

- *(access)* Add default access template and admin UI ([#1896](https://github.com/f-eld-ch/sitrep/issues/1896)) - ([1466784](https://github.com/f-eld-ch/sitrep/commit/1466784e99dcf1ebc6eb22a206b1948fd5da77d9))
- *(ui)* Add Personen und Mittelübersicht ([#1881](https://github.com/f-eld-ch/sitrep/issues/1881)) - ([83598d0](https://github.com/f-eld-ch/sitrep/commit/83598d0c70f30a08f4a94df7d5d8b349ca995b03))

### 🐛 Bug Fixes

- *(feature)* Retry on optimistic concurrency conflict in writeFeature ([#1901](https://github.com/f-eld-ch/sitrep/issues/1901)) - ([70836e6](https://github.com/f-eld-ch/sitrep/commit/70836e62e0b834d18aae275f8f73a3b58972d8fd))

### ⚙️  Other

- *(deps)* Bump maplibre-gl from 6.10.0 to 6.11.2 in /ui ([#1904](https://github.com/f-eld-ch/sitrep/issues/1904)) - ([d10ed5b](https://github.com/f-eld-ch/sitrep/commit/d10ed5bc35550e8e33e8f74a757cf0060de51b1a))
- *(deps)* Bump maplibre-gl from 6.10.0 to 6.11.2 in /ui ([#1899](https://github.com/f-eld-ch/sitrep/issues/1899)) - ([691fcab](https://github.com/f-eld-ch/sitrep/commit/691fcab946e943f10b0a7943fafd4eecbd68cd35))
- *(deps)* Upgrade @f-eld-ch/babs-icons to v0.7.0 - ([c7c31ea](https://github.com/f-eld-ch/sitrep/commit/c7c31ea18195eaf971f69feafc158818daabd421))
- *(deps)* Bump react-i18next from 17.0.14 to 17.0.15 in /ui ([#1895](https://github.com/f-eld-ch/sitrep/issues/1895)) - ([b0aede7](https://github.com/f-eld-ch/sitrep/commit/b0aede73672db3064333b4088107e2ed9c50f90c))
- *(deps)* Bump github.com/zitadel/oidc/v3 from 3.51.0 to 3.51.3 ([#1891](https://github.com/f-eld-ch/sitrep/issues/1891)) - ([4259ebc](https://github.com/f-eld-ch/sitrep/commit/4259ebc17539c5cec4875b015610faf11460cc6a))


## [26.9.7](https://github.com/f-eld-ch/sitrep/compare/v26.9.6..v26.9.7) - 2026-09-19

### 🐛 Bug Fixes

- *(ui)* Properly feature-flag the resource and casualities in the new triage flow - ([e76616f](https://github.com/f-eld-ch/sitrep/commit/e76616fbe4cbf350c7efd1801b095b0404b2dc98))


## [26.9.6](https://github.com/f-eld-ch/sitrep/compare/v26.9.5..v26.9.6) - 2026-09-19

### ⛰️  Features

- *(flags)* Add new-triage-view feature flag and earlyadopter segment ([#1860](https://github.com/f-eld-ch/sitrep/issues/1860)) - ([83c2830](https://github.com/f-eld-ch/sitrep/commit/83c28301e25325f1620ea344b2852d3b12bcafbe))
- *(telemetry)* Use telemetry.sitrep.ch as OTEL telemetry server ([#1886](https://github.com/f-eld-ch/sitrep/issues/1886)) - ([9cbfbae](https://github.com/f-eld-ch/sitrep/commit/9cbfbae3ab0ef155b91a785b999b99bc5b8c166c))
- *(ui)* Error pages, incident guard, and editor UX fixes ([#1876](https://github.com/f-eld-ch/sitrep/issues/1876)) - ([7b03e21](https://github.com/f-eld-ch/sitrep/commit/7b03e2122e13a2d12deff80cde1d87c27e9e5ce0))
- *(ui)* New triage view (feature-flagged) ([#1861](https://github.com/f-eld-ch/sitrep/issues/1861)) - ([64af16f](https://github.com/f-eld-ch/sitrep/commit/64af16f405fbd5a61153273dda8fd853426dcfbd))

### 🐛 Bug Fixes

- *(ui)* Remove visials ([#1874](https://github.com/f-eld-ch/sitrep/issues/1874)) - ([3de2cf7](https://github.com/f-eld-ch/sitrep/commit/3de2cf7b1106f6622569dfbe9faa7f659b0e4c28))
- *(ui)* Triage view UX polish — scrollable preview, keyboard shortcuts, keybinding help ([#1863](https://github.com/f-eld-ch/sitrep/issues/1863)) - ([a3f693d](https://github.com/f-eld-ch/sitrep/commit/a3f693d91f545b481193fb83c288c860e52a46cd))
- *(ui)* Visual improvements for the triage view ([#1862](https://github.com/f-eld-ch/sitrep/issues/1862)) - ([31ef72d](https://github.com/f-eld-ch/sitrep/commit/31ef72db44396b8ed7c9ddefd08a061b03a75f8a))
- *(ui)* Properly order tailwindcss classes - ([3149df9](https://github.com/f-eld-ch/sitrep/commit/3149df9bce71597ecaa31a21dee4e61295642e3f))

### ⚙️  Other

- *(deps)* Bump @apollo/client from 4.3.0 to 4.3.1 in /ui ([#1890](https://github.com/f-eld-ch/sitrep/issues/1890)) - ([ab3df1a](https://github.com/f-eld-ch/sitrep/commit/ab3df1a2ee4051eb3ac6ee3d73668bf496dec5df))
- *(deps)* Bump html-react-parser from 6.1.7 to 6.1.8 in /ui ([#1889](https://github.com/f-eld-ch/sitrep/issues/1889)) - ([eaf5c8b](https://github.com/f-eld-ch/sitrep/commit/eaf5c8b4f8dfb1fb06a1dce79df07f4c1c1e6547))
- *(deps)* Bump modernc.org/sqlite from 1.58.0 to 1.59.0 ([#1887](https://github.com/f-eld-ch/sitrep/issues/1887)) - ([d93368c](https://github.com/f-eld-ch/sitrep/commit/d93368cb7e8bc75404575ac510af1107d0731167))
- *(deps)* Bump maplibre-gl from 6.9.1 to 6.10.0 in /ui ([#1885](https://github.com/f-eld-ch/sitrep/issues/1885)) - ([c43d6ba](https://github.com/f-eld-ch/sitrep/commit/c43d6ba0225702377d66e50bdd01a0bb29ad933e))
- *(deps)* Bump github.com/zitadel/oidc/v3 from 3.49.6 to 3.51.0 ([#1883](https://github.com/f-eld-ch/sitrep/issues/1883)) - ([0c0b8e0](https://github.com/f-eld-ch/sitrep/commit/0c0b8e07c6e567205f40662aa1ad94082b399495))
- *(deps)* Bump maplibre-gl from 6.9.1 to 6.10.0 in /ui ([#1882](https://github.com/f-eld-ch/sitrep/issues/1882)) - ([7b7c7e0](https://github.com/f-eld-ch/sitrep/commit/7b7c7e07155b50f727255e94794abff1f246f5a4))
- *(deps)* Bump maplibre-gl from 6.9.0 to 6.9.1 in /ui ([#1880](https://github.com/f-eld-ch/sitrep/issues/1880)) - ([f00085a](https://github.com/f-eld-ch/sitrep/commit/f00085a0d3676e34cc4d02e702137e3667a6e166))
- *(deps)* Bump react-router from 8.3.1 to 8.4.0 in /ui ([#1879](https://github.com/f-eld-ch/sitrep/issues/1879)) - ([768455c](https://github.com/f-eld-ch/sitrep/commit/768455c2120fbe7db1be9d204eb4a2a3df6593ed))
- *(deps)* Bump react-i18next from 17.0.13 to 17.0.14 in /ui ([#1868](https://github.com/f-eld-ch/sitrep/issues/1868)) - ([8848c93](https://github.com/f-eld-ch/sitrep/commit/8848c9340b185d788e3d267f9a3e7ff6a4dee8bf))
- *(deps)* Bump @apollo/client from 4.2.12 to 4.3.0 in /ui ([#1867](https://github.com/f-eld-ch/sitrep/issues/1867)) - ([65bdd19](https://github.com/f-eld-ch/sitrep/commit/65bdd190b7a7262918aa9c71b2623848d4a4dde9))
- *(deps)* Bump golang.org/x/crypto from 0.56.0 to 0.57.0 ([#1864](https://github.com/f-eld-ch/sitrep/issues/1864)) - ([1d2497e](https://github.com/f-eld-ch/sitrep/commit/1d2497e6e4f30a57b453080353b9bbd52c600452))
- *(deps)* Bump github.com/exaring/otelpgx from 0.11.1 to 0.12.0 ([#1865](https://github.com/f-eld-ch/sitrep/issues/1865)) - ([858c553](https://github.com/f-eld-ch/sitrep/commit/858c553ea01cd5909dffef26e65e0aa57d72dce6))
- *(deps)* Bump react-dropzone from 20.1.1 to 20.1.2 in /ui ([#1869](https://github.com/f-eld-ch/sitrep/issues/1869)) - ([852fbc3](https://github.com/f-eld-ch/sitrep/commit/852fbc388e01b0c30bed2d9dd1dd179644a035c1))
- *(deps)* Bump @mapbox/mapbox-gl-draw from 1.5.1 to 1.5.2 in /ui ([#1870](https://github.com/f-eld-ch/sitrep/issues/1870)) - ([c35ce91](https://github.com/f-eld-ch/sitrep/commit/c35ce91e48da7f549382e8842cd23de65a177bf9))
- *(deps)* Bump maplibre-gl from 6.9.0 to 6.9.1 in /ui ([#1872](https://github.com/f-eld-ch/sitrep/issues/1872)) - ([1618352](https://github.com/f-eld-ch/sitrep/commit/161835228d55b1b1adf94e5a6a4873f71c39a4be))


## [26.9.5](https://github.com/f-eld-ch/sitrep/compare/v26.9.4..v26.9.5) - 2026-09-13

### ⛰️  Features

- *(attachments)* Message attachments (upload, download, remove) ([#1842](https://github.com/f-eld-ch/sitrep/issues/1842)) - ([cdd0375](https://github.com/f-eld-ch/sitrep/commit/cdd03759fb0d34428299e0b5c448e2777d4f8046))
- *(db)* Cleanup hasura and other legacy left-overs in database ([#1853](https://github.com/f-eld-ch/sitrep/issues/1853)) - ([cd7cd50](https://github.com/f-eld-ch/sitrep/commit/cd7cd50a43e109b6ddb3e0ff8d571888e893d940))
- *(map)* Add scrim layer for satellite basemap dimming ([#1845](https://github.com/f-eld-ch/sitrep/issues/1845)) - ([b2daa19](https://github.com/f-eld-ch/sitrep/commit/b2daa1926f40177a83f9c8a96d2a0f8eede2f2f4))
- *(sqlite)* SQLite storage backend — full event store, projections, queries, and read models ([#1858](https://github.com/f-eld-ch/sitrep/issues/1858)) - ([cc25fbb](https://github.com/f-eld-ch/sitrep/commit/cc25fbb85ae1824666bd2ea6e459c670400c90e7))
- *(ui)* Make RBAC editors generally available ([#1854](https://github.com/f-eld-ch/sitrep/issues/1854)) - ([e442f4a](https://github.com/f-eld-ch/sitrep/commit/e442f4a54d34d6ea5031a5b3e026b0654dc0d818))
- *(ui)* Migrate UI from Bulma to Tailwind CSS ([#1850](https://github.com/f-eld-ch/sitrep/issues/1850)) - ([f6a7aa8](https://github.com/f-eld-ch/sitrep/commit/f6a7aa8edc105c4819b117155dc387a629e9606a))
- Switch ID generation from UUIDv4 to UUIDv7 ([#1855](https://github.com/f-eld-ch/sitrep/issues/1855)) - ([9c371ee](https://github.com/f-eld-ch/sitrep/commit/9c371ee21c25984b627ae9b4a46540961dc1eae8))

### 🐛 Bug Fixes

- *(ui)* Reduce gap between Layer and Style control buttons ([#1859](https://github.com/f-eld-ch/sitrep/issues/1859)) - ([e947b27](https://github.com/f-eld-ch/sitrep/commit/e947b2701a78b144bab388200b27cbecdfd4c3db))
- *(ui)* Push down offline-ready reload prompt below navbar ([#1857](https://github.com/f-eld-ch/sitrep/issues/1857)) - ([a33595d](https://github.com/f-eld-ch/sitrep/commit/a33595dd8a5498565aae04cff12b90b66ced9ed3))
- *(ui)* Align message action buttons to bottom of action bar ([#1856](https://github.com/f-eld-ch/sitrep/issues/1856)) - ([91619ab](https://github.com/f-eld-ch/sitrep/commit/91619ab10ab08bac11b33012f86e6331aa5f1f4f))

### 📚 Documentation

- *(development)* Fix GettingStarted local setup steps ([#1846](https://github.com/f-eld-ch/sitrep/issues/1846)) - ([c75f625](https://github.com/f-eld-ch/sitrep/commit/c75f625b2d1d1d23e2200ecd9b8ffb46af9662c1))

### ⚙️  Other

- *(deps)* Bump github.com/jackc/pgx/v5 from 5.10.0 to 5.11.0 ([#1847](https://github.com/f-eld-ch/sitrep/issues/1847)) - ([e075032](https://github.com/f-eld-ch/sitrep/commit/e075032b7243514b7b90947da31b432342753419))
- *(deps)* Bump maplibre-gl from 6.7.0 to 6.9.0 in /ui ([#1844](https://github.com/f-eld-ch/sitrep/issues/1844)) - ([61d16b2](https://github.com/f-eld-ch/sitrep/commit/61d16b278951aabd4b23b7b9d7f7f284b3b8b7ae))

## New Contributors ❤️

* @raphaelthomas made their first contribution in [#1846](https://github.com/f-eld-ch/sitrep/pull/1846)

## [26.9.4](https://github.com/f-eld-ch/sitrep/compare/v26.9.3..v26.9.4) - 2026-09-10

### ⛰️  Features

- *(ui)* Apply new brand identity and fix dark-mode contrast issues ([#1837](https://github.com/f-eld-ch/sitrep/issues/1837)) - ([732c6fe](https://github.com/f-eld-ch/sitrep/commit/732c6feea4feaa4c6329dbbb6e695150da7453c9))

### 🐛 Bug Fixes

- *(ui)* Remove stale child count artefacts for incident view - ([6765c58](https://github.com/f-eld-ch/sitrep/commit/6765c5853cf99700bdd78480244b5e732b87e231))
- *(ui)* Improve coloring of navbar - ([7343ec5](https://github.com/f-eld-ch/sitrep/commit/7343ec5530425f21cdbc77c511c6ef80fbd5856d))
- *(ui)* Update PWA assets for new brand ([#1838](https://github.com/f-eld-ch/sitrep/issues/1838)) - ([1fc5992](https://github.com/f-eld-ch/sitrep/commit/1fc5992003c8371920a11d8f70feae330590b4a0))

### ⚙️  Other

- *(deps)* Bump maplibre-gl from 6.7.0 to 6.9.0 in /ui ([#1841](https://github.com/f-eld-ch/sitrep/issues/1841)) - ([08549b2](https://github.com/f-eld-ch/sitrep/commit/08549b25ed83b7e235cbc8cd3c375bb794e0201a))
- *(deps)* Bump the react group in /ui with 2 updates ([#1840](https://github.com/f-eld-ch/sitrep/issues/1840)) - ([19d0d22](https://github.com/f-eld-ch/sitrep/commit/19d0d22643bda6f67968afcc69e883ca765c01b0))


## [26.9.3](https://github.com/f-eld-ch/sitrep/compare/v26.9.2..v26.9.3) - 2026-09-09

### ⛰️  Features

- *(access)* Per-incident RBAC with groups and global roles ([#1828](https://github.com/f-eld-ch/sitrep/issues/1828)) - ([04d3618](https://github.com/f-eld-ch/sitrep/commit/04d361851eb6829ffc262a5e8825933265102d8c))
- *(migrations)* Move postgres migrations and introduce readmodel schema ([#1821](https://github.com/f-eld-ch/sitrep/issues/1821)) - ([ba3a12d](https://github.com/f-eld-ch/sitrep/commit/ba3a12dc5fbe0aa3db18f136542163eb5fcd20fd))

### 🐛 Bug Fixes

- *(access)* Hide Administration menu for non-admin users ([#1830](https://github.com/f-eld-ch/sitrep/issues/1830)) - ([4530580](https://github.com/f-eld-ch/sitrep/commit/45305809e2999e479f1c4dc464a0c781be558f32))
- *(admin)* Group UI polish — duplicate count, name wrapping, 64-char limit ([#1832](https://github.com/f-eld-ch/sitrep/issues/1832)) - ([c45c3b4](https://github.com/f-eld-ch/sitrep/commit/c45c3b4cbf50095f65f971d6cf22c4543f62ca35))
- *(incident)* Hide edit/close/delete buttons based on user permissions ([#1834](https://github.com/f-eld-ch/sitrep/issues/1834)) - ([117b911](https://github.com/f-eld-ch/sitrep/commit/117b9110e400568ae851f04990da419511055791))
- *(security)* Address sec-review-20260906 findings ([#1831](https://github.com/f-eld-ch/sitrep/issues/1831)) - ([9fbf271](https://github.com/f-eld-ch/sitrep/commit/9fbf271a3e9e4cd2e057d873c16c8cfe88c1d3cf))
- *(ui)* Show FontAwesome spinner on service worker update button ([#1833](https://github.com/f-eld-ch/sitrep/issues/1833)) - ([f415d45](https://github.com/f-eld-ch/sitrep/commit/f415d45143fe0b517c68351e424c09a3f18f0d73))
- *(ui)* Replace Bulma spinner with FontAwesome faSpinner on update button - ([5bb699f](https://github.com/f-eld-ch/sitrep/commit/5bb699f235b7cadd5fd878cfb19aaefdd9551ba2))
- *(ui)* Show spinner on update button while service worker reloads - ([2da66cc](https://github.com/f-eld-ch/sitrep/commit/2da66cc884ab127e0d1045603c1ff22ce8f5e91d))
- Fix switch directions of directional linetypes ([#1835](https://github.com/f-eld-ch/sitrep/issues/1835)) - ([818f5ac](https://github.com/f-eld-ch/sitrep/commit/818f5accf43057276ebbcee5e97c5b76d7bcfe82))

### 📚 Documentation

- *(admin)* Add local PostgreSQL administrator setup guide ([#1822](https://github.com/f-eld-ch/sitrep/issues/1822)) - ([ab8be1e](https://github.com/f-eld-ch/sitrep/commit/ab8be1e4ece4aacbec2e2b504136fe0cdfb3a943))

### ⚙️  Other

- *(ci)* Run the Go gates on every path, including releases ([#1820](https://github.com/f-eld-ch/sitrep/issues/1820)) - ([686db50](https://github.com/f-eld-ch/sitrep/commit/686db50405d2b927525def6b9acfde6760d46818))
- *(deps)* Bump maplibre-gl from 6.7.0 to 6.8.0 in /ui ([#1836](https://github.com/f-eld-ch/sitrep/issues/1836)) - ([9053c54](https://github.com/f-eld-ch/sitrep/commit/9053c547bbdb35aa57b1b629e4528c8da72481b7))
- *(deps)* Bump github.com/pressly/goose/v3 from 3.27.3 to 3.28.0 ([#1825](https://github.com/f-eld-ch/sitrep/issues/1825)) - ([bde97a7](https://github.com/f-eld-ch/sitrep/commit/bde97a7f83e0c01cbeeac21675d43f33a80d7e5b))
- *(deps)* Bump github.com/zitadel/oidc/v3 from 3.49.4 to 3.49.6 ([#1826](https://github.com/f-eld-ch/sitrep/issues/1826)) - ([bc7ed2a](https://github.com/f-eld-ch/sitrep/commit/bc7ed2a323a8f94d5e3778737f3e92cc5de317af))
- Remove Hasura leftovers ([#1829](https://github.com/f-eld-ch/sitrep/issues/1829)) - ([e1024e6](https://github.com/f-eld-ch/sitrep/commit/e1024e6365bc62b9e2ba6c0ac8f7229a8dd1f9a5))


## [26.9.2](https://github.com/f-eld-ch/sitrep/compare/v26.9.1..v26.9.2) - 2026-09-05

### ⛰️  Features

- *(packaging)* Build deb and rpm packages with a hardened systemd unit ([#1818](https://github.com/f-eld-ch/sitrep/issues/1818)) - ([2c6a980](https://github.com/f-eld-ch/sitrep/commit/2c6a9809160ae11e0ba6c04abb0097e06e3e73a8))
- *(server)* Add TLS support with optional ACME certificates ([#1814](https://github.com/f-eld-ch/sitrep/issues/1814)) - ([5dd1615](https://github.com/f-eld-ch/sitrep/commit/5dd161595c8b25cbef70ed220a157de7d8fcf6e1))

### 🐛 Bug Fixes

- *(otel)* Improve slog logs to have fully typed attributes ([#1811](https://github.com/f-eld-ch/sitrep/issues/1811)) - ([cb51fd8](https://github.com/f-eld-ch/sitrep/commit/cb51fd8dd92670c0effd098abdee4cc3dce8db1f))

### ⚙️  Other

- *(deps)* Bump i18next from 26.4.1 to 26.4.2 in /ui ([#1813](https://github.com/f-eld-ch/sitrep/issues/1813)) - ([60c0a77](https://github.com/f-eld-ch/sitrep/commit/60c0a77cf0135087ce8d06a733a6aca35aca60ff))
- *(deps)* Bump github.com/99designs/gqlgen from 0.17.94 to 0.17.95 ([#1816](https://github.com/f-eld-ch/sitrep/issues/1816)) - ([f371706](https://github.com/f-eld-ch/sitrep/commit/f371706aa65b63e673b00e0929c2f129e58980c9))


## [26.9.1](https://github.com/f-eld-ch/sitrep/compare/v26.9.0..v26.9.1) - 2026-09-04

### 🐛 Bug Fixes

- *(server)* Improve handling of stale clients to force cache clearning ([#1810](https://github.com/f-eld-ch/sitrep/issues/1810)) - ([4e83cf4](https://github.com/f-eld-ch/sitrep/commit/4e83cf431771365603dc5d325130eb53b8c8cc7f))


## [26.9.0](https://github.com/f-eld-ch/sitrep/compare/v26.8.2..v26.9.0) - 2026-09-03

### ⛰️  Features

- *(api)* Decouple the UI from Hasura behind an anti-corruption layer ([#1782](https://github.com/f-eld-ch/sitrep/issues/1782)) - ([cf699bf](https://github.com/f-eld-ch/sitrep/commit/cf699bf3adc0fda6ee0c6e68769fc614a0b14707))
- *(backend)* Replace Hasura with event-sourced Go/gqlgen API ([#1788](https://github.com/f-eld-ch/sitrep/issues/1788)) - ([bb6ce8b](https://github.com/f-eld-ch/sitrep/commit/bb6ce8ba190d268378ddbaf7c5cd1f797a9a562d))
- *(incident)* Add support for creating an incident hierarchy ([#1800](https://github.com/f-eld-ch/sitrep/issues/1800)) - ([22ee48e](https://github.com/f-eld-ch/sitrep/commit/22ee48e2ef8d23f9d42e4ed89c078dbd4b2ab91e))
- *(journal)* Refactor editor forms, fix dead labels and save semantics ([#1781](https://github.com/f-eld-ch/sitrep/issues/1781)) - ([1d4250c](https://github.com/f-eld-ch/sitrep/commit/1d4250c3bc89f168e646d4d67192fe824769f819))
- *(projection)* Trace projector work ([#1797](https://github.com/f-eld-ch/sitrep/issues/1797)) - ([49b72e3](https://github.com/f-eld-ch/sitrep/commit/49b72e34c2693c10400c58e6fd21e9bdf2ed7904))
- *(retention)* Archive expired incident streams ([#1794](https://github.com/f-eld-ch/sitrep/issues/1794)) - ([d285ac2](https://github.com/f-eld-ch/sitrep/commit/d285ac28bbe2e0b7beccd53eeb7e96461194fb75))
- *(ui)* Improve closed incident handling ([#1793](https://github.com/f-eld-ch/sitrep/issues/1793)) - ([750389f](https://github.com/f-eld-ch/sitrep/commit/750389f1bab290fc31429033995a3d89bffeca26))

### 🐛 Bug Fixes

- *(auth)* Bind API routes to configured enforcer ([#1808](https://github.com/f-eld-ch/sitrep/issues/1808)) - ([f023fe5](https://github.com/f-eld-ch/sitrep/commit/f023fe5138ea7a5dbee006011aefc4815af640b5))
- *(backend)* Improve startup behavior to wait for db conncetions - ([380f188](https://github.com/f-eld-ch/sitrep/commit/380f188d8377c0d08a3d88667f4e5ad8215819db))
- *(retention)* Base auto-close on updated time ([#1796](https://github.com/f-eld-ch/sitrep/issues/1796)) - ([8b3f1c4](https://github.com/f-eld-ch/sitrep/commit/8b3f1c4a8278db96944ce52d76a07f1abda8706f))
- *(ui)* Polish incident division controls ([#1802](https://github.com/f-eld-ch/sitrep/issues/1802)) - ([83fecb4](https://github.com/f-eld-ch/sitrep/commit/83fecb4e2de6ef638c6910fa3c0408f6112d35f0))
- *(ui)* Stabilize journal autocomplete dependencies ([#1801](https://github.com/f-eld-ch/sitrep/issues/1801)) - ([be6c8c2](https://github.com/f-eld-ch/sitrep/commit/be6c8c2f38236bb6ecd07c9d9d77525c535f2da1))

### ⚙️  Other

- *(deps)* Bump the npm_and_yarn group across 1 directory with 2 updates ([#1803](https://github.com/f-eld-ch/sitrep/issues/1803)) - ([0916b26](https://github.com/f-eld-ch/sitrep/commit/0916b26c005bb85f2ce7034a76390c3ddbbdbc4f))
- *(deps)* Bump react-map-gl from 8.1.2 to 8.1.3 in /ui ([#1806](https://github.com/f-eld-ch/sitrep/issues/1806)) - ([ed91c37](https://github.com/f-eld-ch/sitrep/commit/ed91c37ceea3e65ed76cb6e3bcc38e54865fbc91))
- *(deps)* Bump maplibre-gl from 6.6.0 to 6.7.0 in /ui ([#1807](https://github.com/f-eld-ch/sitrep/issues/1807)) - ([c078eff](https://github.com/f-eld-ch/sitrep/commit/c078eff540a06e0f7139e9f9991b66a96fc9cfb3))
- *(deps)* Bump maplibre-gl from 6.6.0 to 6.7.0 in /ui ([#1798](https://github.com/f-eld-ch/sitrep/issues/1798)) - ([af1c4eb](https://github.com/f-eld-ch/sitrep/commit/af1c4eb4c26ba28735621f3ad238df3d53b75133))
- *(deps)* Bump github.com/labstack/echo/v5 from 5.2.1 to 5.3.1 ([#1789](https://github.com/f-eld-ch/sitrep/issues/1789)) - ([d940def](https://github.com/f-eld-ch/sitrep/commit/d940def0f0d31e08ab75ae1e6c9df9fcf6412275))
- *(deps)* Bump react-i18next from 17.0.12 to 17.0.13 in /ui ([#1791](https://github.com/f-eld-ch/sitrep/issues/1791)) - ([9ce1f45](https://github.com/f-eld-ch/sitrep/commit/9ce1f452001f6530a9bcde54b7fec9a6040a65cc))
- *(deps)* Bump @flipt-io/flipt-client-js from 0.5.0 to 0.5.1 in /ui ([#1785](https://github.com/f-eld-ch/sitrep/issues/1785)) - ([39d3e49](https://github.com/f-eld-ch/sitrep/commit/39d3e497e5d219a0635fc1634fe59a879c8b21c5))
- *(deps)* Bump proj4 from 2.21.0 to 2.22.0 in /ui ([#1786](https://github.com/f-eld-ch/sitrep/issues/1786)) - ([268b39e](https://github.com/f-eld-ch/sitrep/commit/268b39ebe6eb1f5365bed5b5386588e372d1d999))
- *(deps)* Bump i18next from 26.4.0 to 26.4.1 in /ui ([#1792](https://github.com/f-eld-ch/sitrep/issues/1792)) - ([844db69](https://github.com/f-eld-ch/sitrep/commit/844db6964957670bab106473c7d8623c7b691e12))
- *(deps)* Bump maplibre-gl from 6.4.1 to 6.6.0 in /ui ([#1776](https://github.com/f-eld-ch/sitrep/issues/1776)) - ([dbe0b6e](https://github.com/f-eld-ch/sitrep/commit/dbe0b6e8b008058c5ea22940249a00d3743ef8b7))
- *(deps)* Bump the otel group with 9 updates ([#1778](https://github.com/f-eld-ch/sitrep/issues/1778)) - ([5f392b1](https://github.com/f-eld-ch/sitrep/commit/5f392b172b3707a6f7b7a7276a68f3debd4c1add))
- *(deps)* Bump the f-eld-ch group in /ui with 4 updates ([#1775](https://github.com/f-eld-ch/sitrep/issues/1775)) - ([ecaa3f1](https://github.com/f-eld-ch/sitrep/commit/ecaa3f1535d10cee2b4fa7900693c61852a75f90))
- *(deps)* Bump react-router from 8.3.0 to 8.3.1 in /ui ([#1779](https://github.com/f-eld-ch/sitrep/issues/1779)) - ([40b4842](https://github.com/f-eld-ch/sitrep/commit/40b4842ab449f5fb7a433be1758cd2a97b3c5659))
- *(deps)* Bump maplibre-gl from 6.4.1 to 6.6.0 in /ui ([#1772](https://github.com/f-eld-ch/sitrep/issues/1772)) - ([0bcec20](https://github.com/f-eld-ch/sitrep/commit/0bcec20f4bf505fbd80eb6da0c34a60d70f98b0c))


## [26.8.2](https://github.com/f-eld-ch/sitrep/compare/v26.8.1..v26.8.2) - 2026-08-24

### ⛰️  Features

- *(map)* Refine rotation and line direction controls ([#1769](https://github.com/f-eld-ch/sitrep/issues/1769)) - ([bb87ffc](https://github.com/f-eld-ch/sitrep/commit/bb87ffc3bb04aeaedcf92ba64bf50100533f4e55))
- *(map)* Add UN hazard plate popup editor ([#1765](https://github.com/f-eld-ch/sitrep/issues/1765)) - ([778c494](https://github.com/f-eld-ch/sitrep/commit/778c494cccf49dc36e05f5ed0b53c9a501c2ff13))
- *(map)* Icon-aware label editing with anchored popup ([#1762](https://github.com/f-eld-ch/sitrep/issues/1762)) - ([ce47c5f](https://github.com/f-eld-ch/sitrep/commit/ce47c5f1800f49cdb894efabd24cc431da103a1b))

### 🐛 Bug Fixes

- *(ci)* Run actions on Node 24 and clear lint warnings ([#1767](https://github.com/f-eld-ch/sitrep/issues/1767)) - ([8e87340](https://github.com/f-eld-ch/sitrep/commit/8e8734085c5bf295b8b9c3f438a32276395a9b75))
- *(map)* Preserve rotated popup positioning ([#1770](https://github.com/f-eld-ch/sitrep/issues/1770)) - ([144d6ce](https://github.com/f-eld-ch/sitrep/commit/144d6ce6135defeece448cc5d44d6716efc456d3))
- *(map)* Keep feature popups fully visible ([#1768](https://github.com/f-eld-ch/sitrep/issues/1768)) - ([15a5107](https://github.com/f-eld-ch/sitrep/commit/15a510764653be4dd1570c76e189ebfe27f23216))
- *(map)* Initialize popup label helper before use ([#1766](https://github.com/f-eld-ch/sitrep/issues/1766)) - ([d8feb2c](https://github.com/f-eld-ch/sitrep/commit/d8feb2c39c905395acf0c11206cd88558afb2174))
- *(map)* Stop drawing left/right labels after an icon change ([#1763](https://github.com/f-eld-ch/sitrep/issues/1763)) - ([e24836b](https://github.com/f-eld-ch/sitrep/commit/e24836b625293c010a83678b59196acb76146c22))


## [26.8.1](https://github.com/f-eld-ch/sitrep/compare/v26.8.0..v26.8.1) - 2026-08-23

### ⛰️  Features

- *(map)* Stretch BABS icons around their labels with icon-text-fit ([#1761](https://github.com/f-eld-ch/sitrep/issues/1761)) - ([b1f20aa](https://github.com/f-eld-ch/sitrep/commit/b1f20aa334ff35bb7f5e06ab70a7838f0fd6b787))
- *(map)* Add Trümmerbereich line type and Überschwemmtes Gebiet zone ([#1759](https://github.com/f-eld-ch/sitrep/issues/1759)) - ([8835b7a](https://github.com/f-eld-ch/sitrep/commit/8835b7aae44c634c13392786a2976b42f83662b2))
- *(map)* Add slide-direction arrow for Rutschgebiet ([#1758](https://github.com/f-eld-ch/sitrep/issues/1758)) - ([2c69cd6](https://github.com/f-eld-ch/sitrep/commit/2c69cd6ee8e0ec7c0d645b2627dfd6ff708758b0))
- *(map)* Add contaminated-area zone types ([#1740](https://github.com/f-eld-ch/sitrep/issues/1740)) - ([6d53129](https://github.com/f-eld-ch/sitrep/commit/6d531290ff431689bccc0c43c716dca3fbc82e80))
- *(map)* Support language-dependent map icons for situation map ([#1739](https://github.com/f-eld-ch/sitrep/issues/1739)) - ([8928cc0](https://github.com/f-eld-ch/sitrep/commit/8928cc09ac5059e19263c9d8f1f14d835a33d737))
- *(map)* Upgrade maplibre-gl to v6 for better performance ([#1732](https://github.com/f-eld-ch/sitrep/issues/1732)) - ([e5b6705](https://github.com/f-eld-ch/sitrep/commit/e5b6705a1c4a24045dcdc0453d4a97feacc186d7))
- *(ui)* Add a language switcher to the settings dropdown ([#1748](https://github.com/f-eld-ch/sitrep/issues/1748)) - ([3e8841c](https://github.com/f-eld-ch/sitrep/commit/3e8841c475e9742435b079e15d17f42185bda5dc))

### 🐛 Bug Fixes

- *(ci)* Ignore go-coverage.out, which no rule matched ([#1747](https://github.com/f-eld-ch/sitrep/issues/1747)) - ([18968eb](https://github.com/f-eld-ch/sitrep/commit/18968ebffdb567207978a2413e4120e88c1f2f0c))
- *(ci)* Upload coverage only where it can actually attach ([#1745](https://github.com/f-eld-ch/sitrep/issues/1745)) - ([0429392](https://github.com/f-eld-ch/sitrep/commit/042939291fdc5ba133259c9791eae8eddda600bc))
- *(map)* Match casualty icons by alias in the label filters ([#1743](https://github.com/f-eld-ch/sitrep/issues/1743)) - ([17dd478](https://github.com/f-eld-ch/sitrep/commit/17dd478aba11116c6a1c84d490ac191bcae0c5fb))
- *(ui)* Show the new version's changelog in the update prompt ([#1746](https://github.com/f-eld-ch/sitrep/issues/1746)) - ([a90eb03](https://github.com/f-eld-ch/sitrep/commit/a90eb03c6757ae9019cb49ded0fe9089e8b0db47))

### 🚜 Refactor

- *(map)* Derive the zone fill filters from ZoneTypes ([#1744](https://github.com/f-eld-ch/sitrep/issues/1744)) - ([1ab9772](https://github.com/f-eld-ch/sitrep/commit/1ab9772eb3c1b66935c312db2cbaa639eac34e06))

### 📚 Documentation

- *(map)* Correct the slide arrow's side in two stale comments ([#1760](https://github.com/f-eld-ch/sitrep/issues/1760)) - ([86e998c](https://github.com/f-eld-ch/sitrep/commit/86e998cdeb2dffb53bbaf7cb371315cc45bf656b))

### ⚙️  Other

- *(deps)* Bump @uiw/react-md-editor from 4.1.1 to 4.1.2 in /ui ([#1754](https://github.com/f-eld-ch/sitrep/issues/1754)) - ([f2afc33](https://github.com/f-eld-ch/sitrep/commit/f2afc33c093f4dbee50ae7213cf697bf246d087c))
- *(deps)* Bump maplibre-gl from 6.4.0 to 6.5.0 in /ui ([#1757](https://github.com/f-eld-ch/sitrep/issues/1757)) - ([293fc69](https://github.com/f-eld-ch/sitrep/commit/293fc69f66aa5a7ca474afef1a834d6fb6a01065))
- *(deps)* Bump i18next from 26.3.6 to 26.4.0 in /ui ([#1756](https://github.com/f-eld-ch/sitrep/issues/1756)) - ([dd6f733](https://github.com/f-eld-ch/sitrep/commit/dd6f733fc801599c4d27b8b3e230c9cebf78f810))
- *(deps)* Bump react-i18next from 17.0.11 to 17.0.12 in /ui ([#1755](https://github.com/f-eld-ch/sitrep/issues/1755)) - ([8dbb183](https://github.com/f-eld-ch/sitrep/commit/8dbb183a936afe43e59ad4371efeebcd9aaf71c4))
- *(deps)* Bump the f-eld-ch group in /ui with 4 updates ([#1753](https://github.com/f-eld-ch/sitrep/issues/1753)) - ([b547c3e](https://github.com/f-eld-ch/sitrep/commit/b547c3e56fa90f9fcbbb8f0b274f7a2d2c2310f3))
- *(deps)* Bump uuid from 14.0.1 to 14.0.2 in /ui ([#1751](https://github.com/f-eld-ch/sitrep/issues/1751)) - ([ba74683](https://github.com/f-eld-ch/sitrep/commit/ba7468314d2e65549d057c72dbc185d19ac48a61))
- *(deps)* Bump maplibre-gl from 6.4.0 to 6.4.1 in /ui ([#1750](https://github.com/f-eld-ch/sitrep/issues/1750)) - ([ab3607e](https://github.com/f-eld-ch/sitrep/commit/ab3607e62d74dbba4ce389b9df9eda5d44a2fd5c))
- *(deps)* Bump maplibre-gl from 6.4.0 to 6.4.1 in /ui ([#1742](https://github.com/f-eld-ch/sitrep/issues/1742)) - ([b1d9555](https://github.com/f-eld-ch/sitrep/commit/b1d955549d9f6a739f554a84adec90fc79f97c3c))
- *(deps)* Bump dayjs from 1.11.21 to 1.11.23 in /ui ([#1738](https://github.com/f-eld-ch/sitrep/issues/1738)) - ([526b117](https://github.com/f-eld-ch/sitrep/commit/526b1175da2a68482a0cdbf661655cac2363be91))
- *(deps)* Bump html-react-parser from 6.1.5 to 6.1.7 in /ui ([#1734](https://github.com/f-eld-ch/sitrep/issues/1734)) - ([da6855a](https://github.com/f-eld-ch/sitrep/commit/da6855a6346a1541662a564aa4b8a482b714c025))
- *(deps)* Bump @apollo/client from 4.2.11 to 4.2.12 in /ui ([#1735](https://github.com/f-eld-ch/sitrep/issues/1735)) - ([c1ff12b](https://github.com/f-eld-ch/sitrep/commit/c1ff12b3bd7ab43e87d2c608d9e120312161da12))
- *(deps)* Bump @apollo/client from 4.2.10 to 4.2.11 in /ui ([#1731](https://github.com/f-eld-ch/sitrep/issues/1731)) - ([39f7b77](https://github.com/f-eld-ch/sitrep/commit/39f7b770b7e42ef83f605f387a942820f419b3a6))
- *(deps)* Bump maplibre-gl from 5.24.0 to 6.3.0 in /ui ([#1730](https://github.com/f-eld-ch/sitrep/issues/1730)) - ([96f44d5](https://github.com/f-eld-ch/sitrep/commit/96f44d57a31e510bc58579baa521f55604358e89))
- *(deps)* Bump github.com/zitadel/oidc/v3 from 3.49.1 to 3.49.2 ([#1725](https://github.com/f-eld-ch/sitrep/issues/1725)) - ([1abd3a3](https://github.com/f-eld-ch/sitrep/commit/1abd3a39f7ec0d8083f00c0a65498de7856f45ac))
- *(deps)* Update nanoid to v6 ([#1724](https://github.com/f-eld-ch/sitrep/issues/1724)) - ([bfe73d0](https://github.com/f-eld-ch/sitrep/commit/bfe73d0837a6975e384b6fa0359be197ae489481))
- *(deps)* Bump the otel dependencies to v1.45.0 ([#1715](https://github.com/f-eld-ch/sitrep/issues/1715)) - ([8f2ce8c](https://github.com/f-eld-ch/sitrep/commit/8f2ce8cc21259cc9afbc9dd3d15e0b5e8223ee96))
- *(deps)* Bump github.com/zitadel/oidc/v3 from 3.48.1 to 3.49.1 ([#1711](https://github.com/f-eld-ch/sitrep/issues/1711)) - ([ed14ed0](https://github.com/f-eld-ch/sitrep/commit/ed14ed01fef77df6963888686ab1b38008057856))
- *(deps)* Bump @apollo/client from 4.2.9 to 4.2.10 in /ui ([#1723](https://github.com/f-eld-ch/sitrep/issues/1723)) - ([5f29aff](https://github.com/f-eld-ch/sitrep/commit/5f29aff68a9c6924c233656d6e52188217ecdf33))
- *(deps)* Bump react-i18next from 17.0.10 to 17.0.11 in /ui ([#1722](https://github.com/f-eld-ch/sitrep/issues/1722)) - ([aca203e](https://github.com/f-eld-ch/sitrep/commit/aca203e4e220d856a7bd0d44de62e1162b6dee1f))
- *(deps)* Bump maplibre-gl from 5.24.0 to 6.2.0 in /ui ([#1719](https://github.com/f-eld-ch/sitrep/issues/1719)) - ([bebf9f5](https://github.com/f-eld-ch/sitrep/commit/bebf9f519e8515d06c0e03e5aa30fcb14c17774e))
- *(deps)* Bump the turf group across 1 directory with 7 updates ([#1702](https://github.com/f-eld-ch/sitrep/issues/1702)) - ([2ec477a](https://github.com/f-eld-ch/sitrep/commit/2ec477aaffc098d5829cb2d00cc44cba748a9ca1))
- *(deps)* Bump ol from 10.9.0 to 10.10.0 in /ui ([#1708](https://github.com/f-eld-ch/sitrep/issues/1708)) - ([82ef85a](https://github.com/f-eld-ch/sitrep/commit/82ef85a60da0de1aa3977aa804eea48618c42c4d))
- *(deps)* Bump the openfeature group in /ui with 2 updates ([#1703](https://github.com/f-eld-ch/sitrep/issues/1703)) - ([b81a7f4](https://github.com/f-eld-ch/sitrep/commit/b81a7f4bb8da88fc0983209dae0d121a16bdcd5d))
- *(deps)* Bump @apollo/client from 4.2.7 to 4.2.9 in /ui ([#1705](https://github.com/f-eld-ch/sitrep/issues/1705)) - ([532ad41](https://github.com/f-eld-ch/sitrep/commit/532ad41de59ab4713b64ba348d03a30b87540821))
- *(deps)* Bump proj4 from 2.20.9 to 2.21.0 in /ui ([#1707](https://github.com/f-eld-ch/sitrep/issues/1707)) - ([8889201](https://github.com/f-eld-ch/sitrep/commit/8889201e1917504072f058a95c0b11f3c24dcf81))
- *(deps)* Bump react-map-gl from 8.1.1 to 8.1.2 in /ui ([#1706](https://github.com/f-eld-ch/sitrep/issues/1706)) - ([4754093](https://github.com/f-eld-ch/sitrep/commit/4754093be1f70a9c221f24078c3a5db2aa689e62))


## [26.8.0](https://github.com/f-eld-ch/sitrep/compare/v26.6.0..v26.8.0) - 2026-08-07

### ⛰️  Features

- *(ui)* Improve Navbar accessibility semantics and journal i18n labeling ([#1640](https://github.com/f-eld-ch/sitrep/issues/1640)) - ([c8a3848](https://github.com/f-eld-ch/sitrep/commit/c8a3848909b7d5ff7355bb46d0ff6d82e2a69b6b))

### 🐛 Bug Fixes

- *(backend)* Harden OIDC cookie cryptography and correct refresh-token cookie TTL handling ([#1642](https://github.com/f-eld-ch/sitrep/issues/1642)) - ([751adb0](https://github.com/f-eld-ch/sitrep/commit/751adb038860dde647d7c1bfd135271a1178d6b2))
- *(journal)* Improve sender and receiver detail line breaks in journal table - ([46fc4b9](https://github.com/f-eld-ch/sitrep/commit/46fc4b901308fd13015137973e37d1f633d7b64b))
- *(map)* Display correct curors on Map ([#1698](https://github.com/f-eld-ch/sitrep/issues/1698)) - ([705668f](https://github.com/f-eld-ch/sitrep/commit/705668f2939328a4d455cfbd9d65609dce17caec))
- *(map)* Align proper top-margin for Map view ([#1693](https://github.com/f-eld-ch/sitrep/issues/1693)) - ([8a771a3](https://github.com/f-eld-ch/sitrep/commit/8a771a32759df1d6cd8aa1e174e54669b094b99d))

### 📚 Documentation

- Align OAUTH2_PROXY naming and fix GettingStarted typos ([#1643](https://github.com/f-eld-ch/sitrep/issues/1643)) - ([364a07e](https://github.com/f-eld-ch/sitrep/commit/364a07ebc298a2e58368582daca4fed577f10759))

### ⚙️  Other

- *(deps)* Bump uuid from 14.0.0 to 14.0.1 in /ui ([#1637](https://github.com/f-eld-ch/sitrep/issues/1637)) - ([3028541](https://github.com/f-eld-ch/sitrep/commit/3028541986da1ce31c7704c92d2a9e8d849af517))
- *(deps)* Bump google.golang.org/grpc ([#1692](https://github.com/f-eld-ch/sitrep/issues/1692)) - ([e712139](https://github.com/f-eld-ch/sitrep/commit/e712139ea56193cd06192c0487b5e78b5b4b1840))
- *(deps)* Bump the react group across 1 directory with 2 updates ([#1681](https://github.com/f-eld-ch/sitrep/issues/1681)) - ([72aa997](https://github.com/f-eld-ch/sitrep/commit/72aa997605df022d2ed8014661c59a190ea4c96f))
- *(deps)* Bump the npm_and_yarn group across 1 directory with 7 updates ([#1691](https://github.com/f-eld-ch/sitrep/issues/1691)) - ([060d395](https://github.com/f-eld-ch/sitrep/commit/060d39593ab6102dc6c03892caffffa5e8ef2302))
- *(deps)* Bump maplibre-gl from 5.24.0 to 6.1.0 in /ui ([#1683](https://github.com/f-eld-ch/sitrep/issues/1683)) - ([dde84d6](https://github.com/f-eld-ch/sitrep/commit/dde84d6fa1ce7449e7a906a10ae1610c1ef2ec85))
- *(deps)* Bump html-react-parser from 6.1.3 to 6.1.5 in /ui ([#1679](https://github.com/f-eld-ch/sitrep/issues/1679)) - ([4f2825a](https://github.com/f-eld-ch/sitrep/commit/4f2825a33a1ca8a2c8068540c88454ad7bcae644))
- *(deps)* Bump the fontawesome group across 1 directory with 5 updates ([#1678](https://github.com/f-eld-ch/sitrep/issues/1678)) - ([99111b7](https://github.com/f-eld-ch/sitrep/commit/99111b7c4b654051ecb3dce28fb259df55d593d8))
- *(deps)* Bump github.com/zitadel/oidc/v3 from 3.47.5 to 3.48.1 ([#1688](https://github.com/f-eld-ch/sitrep/issues/1688)) - ([68259aa](https://github.com/f-eld-ch/sitrep/commit/68259aaf1e7adc10836b89c354e0512d3fe3e414))
- *(deps)* Bump react-i18next from 17.0.8 to 17.0.10 in /ui ([#1677](https://github.com/f-eld-ch/sitrep/issues/1677)) - ([472c6d8](https://github.com/f-eld-ch/sitrep/commit/472c6d8d5757fda21bed7c3d182e9d67628b21c8))
- *(deps)* Bump react-router from 8.1.0 to 8.3.0 in /ui ([#1684](https://github.com/f-eld-ch/sitrep/issues/1684)) - ([380838e](https://github.com/f-eld-ch/sitrep/commit/380838eb9181b782cfdcc91e38a3a949c7150a3d))
- *(deps)* Bump i18next from 26.3.4 to 26.3.6 in /ui ([#1667](https://github.com/f-eld-ch/sitrep/issues/1667)) - ([faa4e54](https://github.com/f-eld-ch/sitrep/commit/faa4e5415cf5bf22d5630396531c188d696c53f2))
- *(deps)* Bump @apollo/client from 4.2.5 to 4.2.7 in /ui ([#1675](https://github.com/f-eld-ch/sitrep/issues/1675)) - ([ba8dc59](https://github.com/f-eld-ch/sitrep/commit/ba8dc5918e73b15c74931829a50740e57cd278f6))
- *(deps)* Bump the npm_and_yarn group across 1 directory with 2 updates ([#1687](https://github.com/f-eld-ch/sitrep/issues/1687)) - ([49a6632](https://github.com/f-eld-ch/sitrep/commit/49a66324976dd64257cb350bd21760d40f29cfa0))
- *(deps)* Bump graphql from 17.0.1 to 17.0.2 in /ui ([#1656](https://github.com/f-eld-ch/sitrep/issues/1656)) - ([6b37533](https://github.com/f-eld-ch/sitrep/commit/6b37533bc007b1135f746fa0e69b89996b79361d))
- *(deps)* Bump react-router from 8.0.1 to 8.1.0 in /ui ([#1651](https://github.com/f-eld-ch/sitrep/issues/1651)) - ([62c0d18](https://github.com/f-eld-ch/sitrep/commit/62c0d18d27aca0f156d1dd8a1b06fbc985ffbf99))
- *(deps)* Bump @apollo/client from 4.2.3 to 4.2.5 in /ui ([#1654](https://github.com/f-eld-ch/sitrep/issues/1654)) - ([51b52fa](https://github.com/f-eld-ch/sitrep/commit/51b52fa9f3452ffc2622e7736f4cc313a1d0fd41))
- *(deps)* Bump i18next from 26.3.1 to 26.3.4 in /ui ([#1650](https://github.com/f-eld-ch/sitrep/issues/1650)) - ([55d0f07](https://github.com/f-eld-ch/sitrep/commit/55d0f076fa4451c6bb821c2c8be1101067cffc08))
- *(deps)* Bump the fontawesome group in /ui with 4 updates ([#1645](https://github.com/f-eld-ch/sitrep/issues/1645)) - ([d5f71ba](https://github.com/f-eld-ch/sitrep/commit/d5f71ba0e3b94cd8615bc07a0d29ad2c9efd566e))
- Add TypeScript and Go code coverage reporting via Vitest + Cobertura ([#1690](https://github.com/f-eld-ch/sitrep/issues/1690)) - ([100128e](https://github.com/f-eld-ch/sitrep/commit/100128ebec6612c295b3c2d8b21dbb39cb8a5ee5))

## New Contributors ❤️

* @Copilot made their first contribution in [#1695](https://github.com/f-eld-ch/sitrep/pull/1695)
* @code-coverage-agent[bot] made their first contribution in [#1690](https://github.com/f-eld-ch/sitrep/pull/1690)

## [26.6.0](https://github.com/f-eld-ch/sitrep/compare/v26.4.2..v26.6.0) - 2026-06-22

### ⛰️  Features

- *(otel)* Upgrade to semconv v1.41.0 - ([fc0f142](https://github.com/f-eld-ch/sitrep/commit/fc0f142b8bcfa2d160ab967fff4056ad962c84d6))

### ⚙️  Other

- *(deps)* Bump dompurify from 3.4.10 to 3.4.11 in /ui in the npm_and_yarn group across 1 directory ([#1635](https://github.com/f-eld-ch/sitrep/issues/1635)) - ([8f35dce](https://github.com/f-eld-ch/sitrep/commit/8f35dce67648242943b3cf24bb4907e8229e5ca6))
- *(deps)* Bump @openfeature/react-sdk ([#1631](https://github.com/f-eld-ch/sitrep/issues/1631)) - ([9d4e76a](https://github.com/f-eld-ch/sitrep/commit/9d4e76a6717055a2893ea1a8ed1f914a2380159c))
- *(deps)* Bump react-router from 7.18.0 to 8.0.1 in /ui ([#1632](https://github.com/f-eld-ch/sitrep/issues/1632)) - ([ddaccb0](https://github.com/f-eld-ch/sitrep/commit/ddaccb0e2386f8af1e5fd01fb560da9bbb3fe059))
- *(deps)* Bump @flipt-io/flipt-client-js from 0.4.2 to 0.5.0 in /ui ([#1630](https://github.com/f-eld-ch/sitrep/issues/1630)) - ([4add0f6](https://github.com/f-eld-ch/sitrep/commit/4add0f666729e4fa89008df12697c5e257ceb1f2))
- *(deps)* Bump html-react-parser from 6.1.2 to 6.1.3 in /ui ([#1605](https://github.com/f-eld-ch/sitrep/issues/1605)) - ([a5feb87](https://github.com/f-eld-ch/sitrep/commit/a5feb879dabe34825e37bbe9525913461d157c2f))
- *(deps)* Bump undici ([#1634](https://github.com/f-eld-ch/sitrep/issues/1634)) - ([4718380](https://github.com/f-eld-ch/sitrep/commit/4718380d5455ec0cebc878b42028674c05e4cb53))
- *(deps)* Bump the npm_and_yarn group across 1 directory with 4 updates ([#1627](https://github.com/f-eld-ch/sitrep/issues/1627)) - ([e510b8e](https://github.com/f-eld-ch/sitrep/commit/e510b8e4fc152cc38cd885103bc127247b7e0f56))
- *(deps)* Bump i18next from 26.3.0 to 26.3.1 in /ui ([#1610](https://github.com/f-eld-ch/sitrep/issues/1610)) - ([ed34a0e](https://github.com/f-eld-ch/sitrep/commit/ed34a0e2ab444ecfdd6da628d045b05f23ed2eeb))
- *(deps)* Bump the react group across 1 directory with 2 updates ([#1602](https://github.com/f-eld-ch/sitrep/issues/1602)) - ([f0d28ed](https://github.com/f-eld-ch/sitrep/commit/f0d28edb6e3a89ac6685b8844a9312c8b2c58b7e))
- *(deps)* Bump react-router from 7.16.0 to 7.18.0 in /ui ([#1625](https://github.com/f-eld-ch/sitrep/issues/1625)) - ([43fdb8c](https://github.com/f-eld-ch/sitrep/commit/43fdb8cd97729cbc78b8992a86fdb5e268276367))
- *(deps)* Bump graphql from 16.14.0 to 17.0.1 in /ui ([#1621](https://github.com/f-eld-ch/sitrep/issues/1621)) - ([123e526](https://github.com/f-eld-ch/sitrep/commit/123e5266c86795ca668bad292c5dab523e37cbdf))
- *(deps)* Bump the openfeature group in /ui with 3 updates ([#1618](https://github.com/f-eld-ch/sitrep/issues/1618)) - ([6bbcc3e](https://github.com/f-eld-ch/sitrep/commit/6bbcc3e004f197d855abca739e5d2cf4ccb47641))
- *(deps)* Bump proj4 from 2.20.8 to 2.20.9 in /ui ([#1613](https://github.com/f-eld-ch/sitrep/issues/1613)) - ([bab77cd](https://github.com/f-eld-ch/sitrep/commit/bab77cdf09282a0eb246c9e9b24e64bb2dca5b97))
- *(deps)* Bump github.com/labstack/echo/v4 from 4.15.2 to 4.15.4 ([#1624](https://github.com/f-eld-ch/sitrep/issues/1624)) - ([a977de0](https://github.com/f-eld-ch/sitrep/commit/a977de0cd55fae482b0cfa3769cc428936067d98))
- *(deps)* Bump @apollo/client from 4.2.0 to 4.2.3 in /ui ([#1617](https://github.com/f-eld-ch/sitrep/issues/1617)) - ([9b3a6e6](https://github.com/f-eld-ch/sitrep/commit/9b3a6e65a7a51ceb65f3e849a521131f223174d5))
- *(deps)* Bump react-router from 7.15.1 to 7.16.0 in /ui ([#1600](https://github.com/f-eld-ch/sitrep/issues/1600)) - ([2fd5880](https://github.com/f-eld-ch/sitrep/commit/2fd5880dcd90a0f4358cf2df81f2965f1ccffd7c))
- *(deps)* Bump the otel group across 1 directory with 11 updates ([#1599](https://github.com/f-eld-ch/sitrep/issues/1599)) - ([3423e2a](https://github.com/f-eld-ch/sitrep/commit/3423e2a580762140dd93598aeccf9155099effe7))
- *(deps)* Bump brace-expansion from 5.0.5 to 5.0.6 in /ui in the npm_and_yarn group across 1 directory ([#1576](https://github.com/f-eld-ch/sitrep/issues/1576)) - ([4ac5da3](https://github.com/f-eld-ch/sitrep/commit/4ac5da3c7c6c55a3cf94f9e5c5e04b427ea0b6fb))
- *(deps)* Bump i18next from 26.2.0 to 26.3.0 in /ui ([#1595](https://github.com/f-eld-ch/sitrep/issues/1595)) - ([965187e](https://github.com/f-eld-ch/sitrep/commit/965187ea30dd77b20614bfeef673f806529d8854))
- *(deps)* Bump dayjs from 1.11.20 to 1.11.21 in /ui ([#1596](https://github.com/f-eld-ch/sitrep/issues/1596)) - ([52d433c](https://github.com/f-eld-ch/sitrep/commit/52d433c10fed748525f902b1f871b3985fb9aa1f))
- *(deps)* Bump go.opentelemetry.io/otel from 1.43.0 to 1.44.0 ([#1598](https://github.com/f-eld-ch/sitrep/issues/1598)) - ([193bd66](https://github.com/f-eld-ch/sitrep/commit/193bd664d2d1f96c38573b8ff0d9ccb109f827ff))
- *(deps)* Bump @apollo/client from 4.1.9 to 4.2.0 in /ui ([#1583](https://github.com/f-eld-ch/sitrep/issues/1583)) - ([36b0b7f](https://github.com/f-eld-ch/sitrep/commit/36b0b7f9b4cbc5b334432a07a2954ba003e40ffe))
- *(deps)* Bump @uiw/react-md-editor from 4.1.0 to 4.1.1 in /ui ([#1584](https://github.com/f-eld-ch/sitrep/issues/1584)) - ([14d84c1](https://github.com/f-eld-ch/sitrep/commit/14d84c1750fd1cc0f6f7792990919e46ebf98c0b))
- *(deps)* Bump html-react-parser from 6.1.0 to 6.1.2 in /ui ([#1586](https://github.com/f-eld-ch/sitrep/issues/1586)) - ([f7c8218](https://github.com/f-eld-ch/sitrep/commit/f7c82181a6876753274d18e2ed6bde953c3299b4))
- *(deps)* Bump i18next from 26.1.0 to 26.2.0 in /ui ([#1575](https://github.com/f-eld-ch/sitrep/issues/1575)) - ([4d5218c](https://github.com/f-eld-ch/sitrep/commit/4d5218c9b17a3805f8d40c7d03d46fbcdd999f52))
- *(deps)* Bump react-i18next from 17.0.7 to 17.0.8 in /ui ([#1574](https://github.com/f-eld-ch/sitrep/issues/1574)) - ([ce4874b](https://github.com/f-eld-ch/sitrep/commit/ce4874b739c44f39a65527cc9b4e41753fdfab36))
- *(deps)* Bump react-router from 7.15.0 to 7.15.1 in /ui ([#1572](https://github.com/f-eld-ch/sitrep/issues/1572)) - ([74a303f](https://github.com/f-eld-ch/sitrep/commit/74a303f7843d5fe0a573f353b0d8406214367d4f))
- *(deps)* Bump i18next from 26.0.10 to 26.1.0 in /ui ([#1569](https://github.com/f-eld-ch/sitrep/issues/1569)) - ([821c7b2](https://github.com/f-eld-ch/sitrep/commit/821c7b2f01d698fc2c3feca66d12910747ed556f))
- *(deps)* Bump @babel/plugin-transform-modules-systemjs ([#1567](https://github.com/f-eld-ch/sitrep/issues/1567)) - ([3ff3631](https://github.com/f-eld-ch/sitrep/commit/3ff36316f048b5d14ddb36f3a402c12bf0fcf56e))
- *(deps)* Bump fast-uri ([#1566](https://github.com/f-eld-ch/sitrep/issues/1566)) - ([570d097](https://github.com/f-eld-ch/sitrep/commit/570d0976167e84b8d08d95aafd722ff61a957c65))
- *(deps)* Bump html-react-parser from 6.0.1 to 6.1.0 in /ui ([#1558](https://github.com/f-eld-ch/sitrep/issues/1558)) - ([2a7e87a](https://github.com/f-eld-ch/sitrep/commit/2a7e87a0b2bc224fa95ec0e19fec0d6a7e5b1c85))
- *(deps)* Bump react-i18next from 17.0.6 to 17.0.7 in /ui ([#1562](https://github.com/f-eld-ch/sitrep/issues/1562)) - ([86b068f](https://github.com/f-eld-ch/sitrep/commit/86b068f89c7817cc16cc19fac38f1b76ebb97bae))
- *(deps)* Bump ip-address ([#1561](https://github.com/f-eld-ch/sitrep/issues/1561)) - ([1f23ec3](https://github.com/f-eld-ch/sitrep/commit/1f23ec371aaca7d3d1568ceec3bfbf4f47984b02))
- *(deps)* Bump react-router from 7.14.2 to 7.15.0 in /ui ([#1555](https://github.com/f-eld-ch/sitrep/issues/1555)) - ([0c8ebc1](https://github.com/f-eld-ch/sitrep/commit/0c8ebc1de61bb5ab5f0b03f6fdcf30809a8dd6d3))
- *(deps)* Bump i18next from 26.0.8 to 26.0.10 in /ui ([#1563](https://github.com/f-eld-ch/sitrep/issues/1563)) - ([e06c517](https://github.com/f-eld-ch/sitrep/commit/e06c51719d03cb6f5156034c1c66d368a1437903))
- *(deps)* Bump the react group in /ui with 2 updates ([#1557](https://github.com/f-eld-ch/sitrep/issues/1557)) - ([daca928](https://github.com/f-eld-ch/sitrep/commit/daca92801e28ff40395a269725ec545c1ad0df38))
- *(deps)* Bump graphql from 16.13.2 to 16.14.0 in /ui ([#1560](https://github.com/f-eld-ch/sitrep/issues/1560)) - ([1352e95](https://github.com/f-eld-ch/sitrep/commit/1352e95c53fb477ee5916d5a3c5f5c1361db7331))
- *(deps)* Bump github.com/labstack/echo/v4 from 4.15.1 to 4.15.2 ([#1552](https://github.com/f-eld-ch/sitrep/issues/1552)) - ([1b803b2](https://github.com/f-eld-ch/sitrep/commit/1b803b240b3b99d2b9548a319da1dd8b004b816e))


## [26.4.2](https://github.com/f-eld-ch/sitrep/compare/v26.4.1..v26.4.2) - 2026-04-28

### ⛰️  Features

- *(journal)* Add easy Markdown Editor to Journal Editor ([#1541](https://github.com/f-eld-ch/sitrep/issues/1541)) - ([2c64353](https://github.com/f-eld-ch/sitrep/commit/2c643534320cb8abfa8354ee243d56974a81f794))

### 🐛 Bug Fixes

- *(ui)* Make default orange link color lighter ([#1542](https://github.com/f-eld-ch/sitrep/issues/1542)) - ([f35150a](https://github.com/f-eld-ch/sitrep/commit/f35150a12c8d6a3a7628d96139b5dc4fdbf0305f))

### 📚 Documentation

- Update Readme and Developer guides ([#1543](https://github.com/f-eld-ch/sitrep/issues/1543)) - ([5355193](https://github.com/f-eld-ch/sitrep/commit/5355193084e8634c278fdc9d66ee30767dfaa749))

### ⚙️  Other

- *(deps)* Bump react-i18next from 17.0.4 to 17.0.6 in /ui ([#1545](https://github.com/f-eld-ch/sitrep/issues/1545)) - ([8cdc6f4](https://github.com/f-eld-ch/sitrep/commit/8cdc6f4ed1249bbc68d0c065f78cab48ba5b8b5a))
- *(deps)* Bump maplibre-gl from 5.23.0 to 5.24.0 in /ui ([#1546](https://github.com/f-eld-ch/sitrep/issues/1546)) - ([805f0e5](https://github.com/f-eld-ch/sitrep/commit/805f0e5595f8aa57a8a60d2326486fbbec519237))
- *(deps)* Bump @flipt-io/flipt-client-js from 0.4.1 to 0.4.2 in /ui ([#1537](https://github.com/f-eld-ch/sitrep/issues/1537)) - ([a731ebc](https://github.com/f-eld-ch/sitrep/commit/a731ebc7a8ae3ccff6e99c0e5259c070cb813334))
- *(deps)* Bump i18next from 26.0.6 to 26.0.8 in /ui ([#1535](https://github.com/f-eld-ch/sitrep/issues/1535)) - ([b9f5815](https://github.com/f-eld-ch/sitrep/commit/b9f5815c8ba40e75526fdad0adb37502ddcb2f69))
- *(deps)* Bump react-router from 7.14.1 to 7.14.2 in /ui ([#1532](https://github.com/f-eld-ch/sitrep/issues/1532)) - ([b5f39f3](https://github.com/f-eld-ch/sitrep/commit/b5f39f38e54d382786b21515ba2ba1268f25bcba))
- *(deps)* Bump @apollo/client from 4.1.7 to 4.1.9 in /ui ([#1539](https://github.com/f-eld-ch/sitrep/issues/1539)) - ([af54950](https://github.com/f-eld-ch/sitrep/commit/af5495038e6586f16764729a0908d4fa36079403))
- *(deps)* Bump maplibre-gl from 5.23.0 to 5.24.0 in /ui ([#1536](https://github.com/f-eld-ch/sitrep/issues/1536)) - ([e94cfdd](https://github.com/f-eld-ch/sitrep/commit/e94cfddf39126e0f94556d1c6df4f7b2f0f08b1a))
- *(deps)* Bump the openfeature group in /ui with 3 updates ([#1533](https://github.com/f-eld-ch/sitrep/issues/1533)) - ([b996bf0](https://github.com/f-eld-ch/sitrep/commit/b996bf001405fde2f771e97f979766d7490a724e))
- *(deps)* Bump uuid from 13.0.0 to 14.0.0 in /ui ([#1528](https://github.com/f-eld-ch/sitrep/issues/1528)) - ([515a672](https://github.com/f-eld-ch/sitrep/commit/515a672da51d3f2c81820e92c3f4288bbd74d573))
- *(deps)* Bump @fortawesome/react-fontawesome ([#1525](https://github.com/f-eld-ch/sitrep/issues/1525)) - ([a28580d](https://github.com/f-eld-ch/sitrep/commit/a28580d5cb4884586f6cf17637096ebe52477f3a))
- *(deps)* Bump i18next from 26.0.5 to 26.0.6 in /ui ([#1527](https://github.com/f-eld-ch/sitrep/issues/1527)) - ([aefe192](https://github.com/f-eld-ch/sitrep/commit/aefe192b851a2df857fe48dd60e46fe2988cde7f))
- *(deps)* Bump the turf group in /ui with 7 updates ([#1526](https://github.com/f-eld-ch/sitrep/issues/1526)) - ([8cbe67b](https://github.com/f-eld-ch/sitrep/commit/8cbe67b3274b088e9a5a0550e441ea026615f9a7))
- *(deps)* Bump github.com/zitadel/oidc/v3 from 3.47.4 to 3.47.5 ([#1523](https://github.com/f-eld-ch/sitrep/issues/1523)) - ([ba9a2de](https://github.com/f-eld-ch/sitrep/commit/ba9a2de49ab9e91a746546e14b55460e7532145f))


## [26.4.1](https://github.com/f-eld-ch/sitrep/compare/v26.4.0..v26.4.1) - 2026-04-20

### ⚙️  Other

- *(backend)* Improve linter and formater settings for backend - ([db1bfeb](https://github.com/f-eld-ch/sitrep/commit/db1bfeba273feabceb26ab7faec54e935defcca6))
- *(deps)* Bump github.com/zitadel/oidc/v3 from 3.47.3 to 3.47.4 ([#1520](https://github.com/f-eld-ch/sitrep/issues/1520)) - ([c5a28f8](https://github.com/f-eld-ch/sitrep/commit/c5a28f817151b6dec9ade3e498f46f44e69cccc9))
- *(deps)* Bump react-i18next from 17.0.3 to 17.0.4 in /ui ([#1522](https://github.com/f-eld-ch/sitrep/issues/1522)) - ([ad79d31](https://github.com/f-eld-ch/sitrep/commit/ad79d31f663a6292109750212ab3e0d5ddb949f0))
- *(deps)* Bump protocol-buffers-schema ([#1519](https://github.com/f-eld-ch/sitrep/issues/1519)) - ([b510c24](https://github.com/f-eld-ch/sitrep/commit/b510c24acedf3a16a0def3606f0966445afa6826))
- *(deps)* Upgrade all npm and go dependencies ([#1517](https://github.com/f-eld-ch/sitrep/issues/1517)) - ([437b6e3](https://github.com/f-eld-ch/sitrep/commit/437b6e3ef4588627ddc5ec7623719d41d665388d))
- *(deps)* Bump ol from 10.8.0 to 10.9.0 in /ui ([#1516](https://github.com/f-eld-ch/sitrep/issues/1516)) - ([8ccc4d8](https://github.com/f-eld-ch/sitrep/commit/8ccc4d85aa5522dd1e378fbef72d16049a50c58c))
- *(deps)* Bump github.com/zitadel/oidc/v3 from 3.47.2 to 3.47.3 ([#1514](https://github.com/f-eld-ch/sitrep/issues/1514)) - ([8a706e4](https://github.com/f-eld-ch/sitrep/commit/8a706e488f463f49af79e08d1a7dd7ad1544a48a))
- *(deps)* Bump i18next from 26.0.4 to 26.0.5 in /ui ([#1515](https://github.com/f-eld-ch/sitrep/issues/1515)) - ([5724536](https://github.com/f-eld-ch/sitrep/commit/5724536f45b51d2948ae237f6ddb63479756fffb))
- *(deps)* Bump react-i18next from 17.0.2 to 17.0.3 in /ui ([#1512](https://github.com/f-eld-ch/sitrep/issues/1512)) - ([38b85a1](https://github.com/f-eld-ch/sitrep/commit/38b85a1ad907b69894ba0b99c0c54ec21440612e))
- *(deps)* Bump react-router from 7.14.0 to 7.14.1 in /ui ([#1511](https://github.com/f-eld-ch/sitrep/issues/1511)) - ([e46d7cd](https://github.com/f-eld-ch/sitrep/commit/e46d7cdd82fada4b92997380ebfb1c945d5195ea))
- *(deps)* Bump maplibre-gl from 5.22.0 to 5.23.0 in /ui ([#1507](https://github.com/f-eld-ch/sitrep/issues/1507)) - ([925a413](https://github.com/f-eld-ch/sitrep/commit/925a413639553c44d0ef2bcf1fc8b7d34b7495eb))
- *(deps)* Bump react-map-gl from 8.1.0 to 8.1.1 in /ui ([#1506](https://github.com/f-eld-ch/sitrep/issues/1506)) - ([8eab23e](https://github.com/f-eld-ch/sitrep/commit/8eab23ec23c03cda41b252ba267ddbda3b24860a))


## [26.4.0](https://github.com/f-eld-ch/sitrep/compare/v26.3.1..v26.4.0) - 2026-04-13

### 🐛 Bug Fixes

- *(ui)* Remove unnecessary console.log entries ([#1452](https://github.com/f-eld-ch/sitrep/issues/1452)) - ([84051d2](https://github.com/f-eld-ch/sitrep/commit/84051d282f80b11198d3016cc2a25f1d2c728274))

### ⚙️  Other

- *(deps)* Bump github.com/zitadel/oidc/v3 from 3.47.1 to 3.47.2 ([#1504](https://github.com/f-eld-ch/sitrep/issues/1504)) - ([b6c6ffd](https://github.com/f-eld-ch/sitrep/commit/b6c6ffddb35eb088ca757fe1dcdd6d90cbed964f))
- *(deps)* Bump @flipt-io/flipt-client-js from 0.2.0 to 0.4.1 in /ui ([#1461](https://github.com/f-eld-ch/sitrep/issues/1461)) - ([a026504](https://github.com/f-eld-ch/sitrep/commit/a0265045e28db9373ddf8d1f46068d5dc3e717c4))
- *(deps)* Bump i18next from 26.0.3 to 26.0.4 in /ui ([#1497](https://github.com/f-eld-ch/sitrep/issues/1497)) - ([0efb436](https://github.com/f-eld-ch/sitrep/commit/0efb436851eac13e5d43d72edcdd1e473c91c201))
- *(deps)* Bump the react group in /ui with 2 updates ([#1503](https://github.com/f-eld-ch/sitrep/issues/1503)) - ([09803b7](https://github.com/f-eld-ch/sitrep/commit/09803b730e9d4bd5b4482fbd4a474bf53bc7af3f))
- *(deps)* Bump @apollo/client from 4.1.6 to 4.1.7 in /ui ([#1495](https://github.com/f-eld-ch/sitrep/issues/1495)) - ([30ebda1](https://github.com/f-eld-ch/sitrep/commit/30ebda1b971af0bd5fbcc36503f4db079fb7841b))
- *(deps)* Bump html-react-parser from 6.0.0 to 6.0.1 in /ui ([#1496](https://github.com/f-eld-ch/sitrep/issues/1496)) - ([75c2d26](https://github.com/f-eld-ch/sitrep/commit/75c2d2649257d817236e5e37730d6a39d03351ec))
- *(deps)* Bump github.com/zitadel/oidc/v3 from 3.46.0 to 3.47.1 ([#1498](https://github.com/f-eld-ch/sitrep/issues/1498)) - ([bc845b8](https://github.com/f-eld-ch/sitrep/commit/bc845b8e6dd67242da7e996273e240d00b89a82c))
- *(deps)* Bump maplibre-gl from 5.21.1 to 5.22.0 in /ui ([#1493](https://github.com/f-eld-ch/sitrep/issues/1493)) - ([cd76374](https://github.com/f-eld-ch/sitrep/commit/cd76374d7a8e93dde594c3757221977f0a0ae846))
- *(deps)* Bump the otel group with 4 updates ([#1491](https://github.com/f-eld-ch/sitrep/issues/1491)) - ([509ef5c](https://github.com/f-eld-ch/sitrep/commit/509ef5c4d85d580f881204b0f715687c17572885))
- *(deps)* Bump proj4 from 2.20.4 to 2.20.8 in /ui ([#1485](https://github.com/f-eld-ch/sitrep/issues/1485)) - ([88cb749](https://github.com/f-eld-ch/sitrep/commit/88cb74960656ca23c0c7d5776828f67ca1a1d661))
- *(deps)* Bump react-router from 7.13.2 to 7.14.0 in /ui ([#1478](https://github.com/f-eld-ch/sitrep/issues/1478)) - ([6b39286](https://github.com/f-eld-ch/sitrep/commit/6b3928674bd4d5a8ea195c20139c4c0b607a54ca))
- *(deps)* Bump github.com/go-jose/go-jose/v4 ([#1476](https://github.com/f-eld-ch/sitrep/issues/1476)) - ([a05a8c7](https://github.com/f-eld-ch/sitrep/commit/a05a8c78eb13205b1b2c51887ced25ffba3ec1be))
- *(deps)* Bump lodash from 4.17.23 to 4.18.1 in /ui ([#1473](https://github.com/f-eld-ch/sitrep/issues/1473)) - ([5c50723](https://github.com/f-eld-ch/sitrep/commit/5c50723ea7fce8019a375c1c256091b7f86055e8))
- *(deps)* Bump maplibre-gl from 5.21.1 to 5.22.0 in /ui ([#1481](https://github.com/f-eld-ch/sitrep/issues/1481)) - ([13457c2](https://github.com/f-eld-ch/sitrep/commit/13457c26017917569b79ed48c2290958972645a0))
- *(deps)* Bump github.com/zitadel/oidc/v3 from 3.45.6 to 3.46.0 ([#1474](https://github.com/f-eld-ch/sitrep/issues/1474)) - ([1655b0a](https://github.com/f-eld-ch/sitrep/commit/1655b0ae76d263bb558a0920fc556f0eb2ad7cb6))
- *(deps)* Bump html-react-parser from 5.2.17 to 6.0.0 in /ui ([#1482](https://github.com/f-eld-ch/sitrep/issues/1482)) - ([f656303](https://github.com/f-eld-ch/sitrep/commit/f656303314cde3c60033d797be19d9b564f0bcc5))
- *(deps)* Bump the otel group with 8 updates ([#1479](https://github.com/f-eld-ch/sitrep/issues/1479)) - ([55f3f6a](https://github.com/f-eld-ch/sitrep/commit/55f3f6a1b7f93fc565b6fbd1337878fc03f69a92))
- *(deps)* Bump react-i18next from 17.0.1 to 17.0.2 in /ui ([#1470](https://github.com/f-eld-ch/sitrep/issues/1470)) - ([c209337](https://github.com/f-eld-ch/sitrep/commit/c2093370232791731fbf64d186b0bdb245526efa))
- *(deps)* Bump i18next from 26.0.2 to 26.0.3 in /ui ([#1471](https://github.com/f-eld-ch/sitrep/issues/1471)) - ([7d31359](https://github.com/f-eld-ch/sitrep/commit/7d31359345d0bf2f4c9507ec28a9c0e30824d299))
- *(deps)* Bump github.com/zitadel/oidc/v3 from 3.45.5 to 3.45.6 ([#1468](https://github.com/f-eld-ch/sitrep/issues/1468)) - ([b8b5d81](https://github.com/f-eld-ch/sitrep/commit/b8b5d810201f299d443864208aa98d8c3fcfe209))
- *(deps)* Bump react-i18next from 16.6.6 to 17.0.1 in /ui ([#1464](https://github.com/f-eld-ch/sitrep/issues/1464)) - ([690c6b5](https://github.com/f-eld-ch/sitrep/commit/690c6b59b79d0f64436aeab2a2f3f3e92745acb5))
- *(deps)* Bump i18next from 25.10.10 to 26.0.2 in /ui ([#1462](https://github.com/f-eld-ch/sitrep/issues/1462)) - ([7fe2a99](https://github.com/f-eld-ch/sitrep/commit/7fe2a992f49471390ffbb272e434f9016d1de157))
- *(deps)* Bump maplibre-gl from 5.21.0 to 5.21.1 in /ui ([#1465](https://github.com/f-eld-ch/sitrep/issues/1465)) - ([ac83b47](https://github.com/f-eld-ch/sitrep/commit/ac83b47a036bc60d28c6c72a65a3fb2d317e5abd))
- *(deps)* Bump @watergis/maplibre-gl-export in /ui ([#1460](https://github.com/f-eld-ch/sitrep/issues/1460)) - ([3e59037](https://github.com/f-eld-ch/sitrep/commit/3e590377e0e33fe5e00c00526e27e5db950987c5))
- *(deps)* Bump maplibre-gl from 5.21.0 to 5.21.1 in /ui ([#1455](https://github.com/f-eld-ch/sitrep/issues/1455)) - ([47caa71](https://github.com/f-eld-ch/sitrep/commit/47caa71eb5e8af6e6cbc24eabe79205d6bb9f043))
- *(deps)* Bump picomatch ([#1456](https://github.com/f-eld-ch/sitrep/issues/1456)) - ([a167c07](https://github.com/f-eld-ch/sitrep/commit/a167c07a1e8e4501ae8080fc0779088f68f742a9))
- *(deps)* Bump i18next from 25.10.9 to 25.10.10 in /ui ([#1457](https://github.com/f-eld-ch/sitrep/issues/1457)) - ([1a05245](https://github.com/f-eld-ch/sitrep/commit/1a052454a80b04c1df8c5fa459736b84d4f836a3))
- *(deps)* Bump github.com/samber/slog-multi from 1.7.1 to 1.8.0 ([#1453](https://github.com/f-eld-ch/sitrep/issues/1453)) - ([48acce5](https://github.com/f-eld-ch/sitrep/commit/48acce5c9b296b979441e62dd4138949b9b59f9e))
- *(deps)* Bump react-i18next from 16.6.2 to 16.6.6 in /ui ([#1450](https://github.com/f-eld-ch/sitrep/issues/1450)) - ([6a52259](https://github.com/f-eld-ch/sitrep/commit/6a52259ffadb36cc8a329a6257f5204285112c16))
- *(deps)* Bump i18next from 25.10.5 to 25.10.9 in /ui ([#1451](https://github.com/f-eld-ch/sitrep/issues/1451)) - ([6a58735](https://github.com/f-eld-ch/sitrep/commit/6a58735e51de2acd01874dba7cde8ec82805470b))
- *(deps)* Bump graphql from 16.13.1 to 16.13.2 in /ui ([#1449](https://github.com/f-eld-ch/sitrep/issues/1449)) - ([fb3c0bc](https://github.com/f-eld-ch/sitrep/commit/fb3c0bc2a9eb3e6d915d98e8cc025071074fb5e8))

### 🛡️ Security

- *(ui)* Fixes several CVEs ([#1472](https://github.com/f-eld-ch/sitrep/issues/1472)) - ([bd60375](https://github.com/f-eld-ch/sitrep/commit/bd60375e371a7d61a45039486103f94ba20da262))


## [26.3.1](https://github.com/f-eld-ch/sitrep/compare/v26.3.0..v26.3.1) - 2026-03-24

### ⛰️  Features

- *(lang)* Translate translations.json in it [Manual Sync] ([#1431](https://github.com/f-eld-ch/sitrep/issues/1431)) - ([9918923](https://github.com/f-eld-ch/sitrep/commit/9918923ec2fc0c41ff96c030eeade0a5422b68ae))
- *(lang)* Translate translations.json in en ([#1429](https://github.com/f-eld-ch/sitrep/issues/1429)) - ([79589d5](https://github.com/f-eld-ch/sitrep/commit/79589d5d4015741d302bbd5e21e027a05dfc609c))
- *(lang)* Translate translations.json in fr ([#1430](https://github.com/f-eld-ch/sitrep/issues/1430)) - ([4712535](https://github.com/f-eld-ch/sitrep/commit/471253513e16c25c6f0e1dc9f453a50ddac41c0c))

### 🐛 Bug Fixes

- *(editor)* Properly set time to now if not specified otherwise ([#1447](https://github.com/f-eld-ch/sitrep/issues/1447)) - ([737a6a6](https://github.com/f-eld-ch/sitrep/commit/737a6a634d58e25e0a7512537dd86eb0126aea36))
- *(ui)* Upgrade jspdf to v4.2.1 ([#1446](https://github.com/f-eld-ch/sitrep/issues/1446)) - ([a8f971e](https://github.com/f-eld-ch/sitrep/commit/a8f971e439acadbe2de9139fe257aa29d7ea84ec))
- *(ui)* Prevent errors from graphql unset variables ([#1445](https://github.com/f-eld-ch/sitrep/issues/1445)) - ([8c0174b](https://github.com/f-eld-ch/sitrep/commit/8c0174b8ad61d8756fe1ea609fad65fe0e9ff459))

### ⚙️  Other

- *(deps)* Bump i18next from 25.9.0 to 25.10.5 in /ui ([#1441](https://github.com/f-eld-ch/sitrep/issues/1441)) - ([64a2f50](https://github.com/f-eld-ch/sitrep/commit/64a2f50c9995733c062321efadeeef22e7a86ac2))
- *(deps)* Bump react-router from 7.13.1 to 7.13.2 in /ui ([#1438](https://github.com/f-eld-ch/sitrep/issues/1438)) - ([ed4ce64](https://github.com/f-eld-ch/sitrep/commit/ed4ce64ea320964333077c03f47b02ed28b71895))
- *(deps)* Bump maplibre-gl from 5.20.2 to 5.21.0 in /ui ([#1440](https://github.com/f-eld-ch/sitrep/issues/1440)) - ([911cff2](https://github.com/f-eld-ch/sitrep/commit/911cff264645e9bb69e61a56e816d01466d509c6))
- *(deps)* Bump react-i18next from 16.5.8 to 16.6.2 in /ui ([#1439](https://github.com/f-eld-ch/sitrep/issues/1439)) - ([393fd26](https://github.com/f-eld-ch/sitrep/commit/393fd26b54a85eae12db93444e87f91bcbe2cde2))
- *(deps)* Bump maplibre-gl from 5.20.2 to 5.21.0 in /ui ([#1435](https://github.com/f-eld-ch/sitrep/issues/1435)) - ([f836e4d](https://github.com/f-eld-ch/sitrep/commit/f836e4d65fa5cb0a2d2f74e1927810a2337c3e72))
- *(deps)* Bump i18next from 25.8.18 to 25.8.20 in /ui ([#1433](https://github.com/f-eld-ch/sitrep/issues/1433)) - ([af5c0c3](https://github.com/f-eld-ch/sitrep/commit/af5c0c30a57e246dc5d1d0037d5aec5eb40990c2))
- *(deps)* Bump @fortawesome/react-fontawesome ([#1434](https://github.com/f-eld-ch/sitrep/issues/1434)) - ([fa27f75](https://github.com/f-eld-ch/sitrep/commit/fa27f753a5fd3903f8d6fa7c8c8db9793373e582))
- *(deps)* Bump google.golang.org/grpc ([#1428](https://github.com/f-eld-ch/sitrep/issues/1428)) - ([08c5246](https://github.com/f-eld-ch/sitrep/commit/08c5246d42fee2f74c946a1864c6f2e4deb51337))
- *(deps)* Bump maplibre-gl from 5.20.0 to 5.20.2 in /ui ([#1427](https://github.com/f-eld-ch/sitrep/issues/1427)) - ([5795ce1](https://github.com/f-eld-ch/sitrep/commit/5795ce104069873387d455cd979995a98521d12e))
- *(deps)* Bump maplibre-gl from 5.20.0 to 5.20.2 in /ui ([#1426](https://github.com/f-eld-ch/sitrep/issues/1426)) - ([eb6027d](https://github.com/f-eld-ch/sitrep/commit/eb6027dfe76e2d42d7e58b102a759fbefb375ee5))


## [26.3.0](https://github.com/f-eld-ch/sitrep/compare/v26.2.2..v26.3.0) - 2026-03-16

### ⛰️  Features

- *(journal)* Add human readable message number ([#1411](https://github.com/f-eld-ch/sitrep/issues/1411)) - ([e0d2a7c](https://github.com/f-eld-ch/sitrep/commit/e0d2a7c231af63620dfa41d1fdf3cae89edae821))
- *(ui)* Improve service worker app update prompt ([#1417](https://github.com/f-eld-ch/sitrep/issues/1417)) - ([33c4436](https://github.com/f-eld-ch/sitrep/commit/33c44369382c4ac2af0c00281f1979e6a902d8c4))

### 🐛 Bug Fixes

- *(journal)* Properly apply message list filtering wrt to message numbers ([#1413](https://github.com/f-eld-ch/sitrep/issues/1413)) - ([32d519f](https://github.com/f-eld-ch/sitrep/commit/32d519f2b92ca5f9b140ea36a1c962235df38b6a))
- *(journal)* Ensure proper sorting of messages by message time ([#1412](https://github.com/f-eld-ch/sitrep/issues/1412)) - ([5ea552c](https://github.com/f-eld-ch/sitrep/commit/5ea552c5663e1d3c193e2e384e1ed5a4042f7a67))
- *(ui)* Improve apollo queries type safety ([#1416](https://github.com/f-eld-ch/sitrep/issues/1416)) - ([0075024](https://github.com/f-eld-ch/sitrep/commit/007502454311ad4f79ed71899c183dc07b08c90a))
- Iupdate some deps ([#1400](https://github.com/f-eld-ch/sitrep/issues/1400)) - ([1237de5](https://github.com/f-eld-ch/sitrep/commit/1237de5457eead4382ad7fbfbcf7333b5c9e0cf0))

### ⚙️  Other

- *(deps)* Bump maplibre-gl from 5.20.0 to 5.20.1 in /ui ([#1415](https://github.com/f-eld-ch/sitrep/issues/1415)) - ([860e2c9](https://github.com/f-eld-ch/sitrep/commit/860e2c9b3e89a8a0b1178924a72416722cc7ae2d))
- *(deps)* Bump maplibre-gl from 5.19.0 to 5.20.0 in /ui ([#1410](https://github.com/f-eld-ch/sitrep/issues/1410)) - ([b52d0ef](https://github.com/f-eld-ch/sitrep/commit/b52d0ef1602dbdab271d72d36229aa1add62f3b3))
- *(deps)* Bump dayjs from 1.11.19 to 1.11.20 in /ui ([#1409](https://github.com/f-eld-ch/sitrep/issues/1409)) - ([930a9db](https://github.com/f-eld-ch/sitrep/commit/930a9db7d2c8d5a3a1dcdf9e619abc5cf2a508b2))
- *(deps)* Bump maplibre-gl from 5.19.0 to 5.20.0 in /ui ([#1404](https://github.com/f-eld-ch/sitrep/issues/1404)) - ([af1327f](https://github.com/f-eld-ch/sitrep/commit/af1327f619b479434af99110cdc23705a7b3d6d8))
- *(deps)* Bump i18next from 25.8.17 to 25.8.18 in /ui ([#1403](https://github.com/f-eld-ch/sitrep/issues/1403)) - ([c811b33](https://github.com/f-eld-ch/sitrep/commit/c811b33634aa7121d811b9e8393075478458a8d7))
- *(deps)* Bump react-i18next from 16.5.6 to 16.5.8 in /ui ([#1405](https://github.com/f-eld-ch/sitrep/issues/1405)) - ([70cc2ed](https://github.com/f-eld-ch/sitrep/commit/70cc2eda970123229cf2b3357fdad97f4cd2cff4))
- *(deps)* Bump go.opentelemetry.io/otel from 1.41.0 to 1.42.0 ([#1393](https://github.com/f-eld-ch/sitrep/issues/1393)) - ([2bf0df1](https://github.com/f-eld-ch/sitrep/commit/2bf0df15d57d15cd82859a07cc43502b78fabae1))
- *(deps)* Bump i18next from 25.8.14 to 25.8.17 in /ui ([#1391](https://github.com/f-eld-ch/sitrep/issues/1391)) - ([f587180](https://github.com/f-eld-ch/sitrep/commit/f587180dfeb646c2afab6e99383f61742f8b39c4))
- *(deps)* Bump proj4 from 2.20.3 to 2.20.4 in /ui ([#1390](https://github.com/f-eld-ch/sitrep/issues/1390)) - ([7332fd6](https://github.com/f-eld-ch/sitrep/commit/7332fd69d64ce3debedb441f1cfa1b2c449d377b))
- *(deps)* Bump react-i18next from 16.5.4 to 16.5.6 in /ui ([#1388](https://github.com/f-eld-ch/sitrep/issues/1388)) - ([3aa838e](https://github.com/f-eld-ch/sitrep/commit/3aa838e683542f551f5e213784d7ee6aae9b7a8f))
- *(deps)* Bump the otel group with 12 updates ([#1392](https://github.com/f-eld-ch/sitrep/issues/1392)) - ([47ac91f](https://github.com/f-eld-ch/sitrep/commit/47ac91ff060aaa1fafbd2f378f2e65886d4767d8))
- *(deps)* Bump i18next from 25.8.13 to 25.8.14 in /ui ([#1384](https://github.com/f-eld-ch/sitrep/issues/1384)) - ([aeccb60](https://github.com/f-eld-ch/sitrep/commit/aeccb60eeed853b8407faeba34a7068af44a1e0d))
- *(deps)* Bump graphql from 16.13.0 to 16.13.1 in /ui ([#1385](https://github.com/f-eld-ch/sitrep/issues/1385)) - ([41532d0](https://github.com/f-eld-ch/sitrep/commit/41532d0b13054c155488473b1dea6c468afc5d8c))
- *(deps)* Bump immutable ([#1386](https://github.com/f-eld-ch/sitrep/issues/1386)) - ([cd1c8e8](https://github.com/f-eld-ch/sitrep/commit/cd1c8e84ec4fb041deda67ed719addda6c4b20c0))
- *(deps)* Bump github.com/zitadel/oidc/v3 from 3.45.4 to 3.45.5 ([#1377](https://github.com/f-eld-ch/sitrep/issues/1377)) - ([f5fa00a](https://github.com/f-eld-ch/sitrep/commit/f5fa00ad753047cf2f1e71e127bc2eee4625a6b7))
- *(deps)* Bump proj4 from 2.20.2 to 2.20.3 in /ui ([#1374](https://github.com/f-eld-ch/sitrep/issues/1374)) - ([8e03b6c](https://github.com/f-eld-ch/sitrep/commit/8e03b6c945771d11e37e43a9332be06831c3a85d))
- *(deps)* Bump the otel group across 1 directory with 12 updates ([#1383](https://github.com/f-eld-ch/sitrep/issues/1383)) - ([581116b](https://github.com/f-eld-ch/sitrep/commit/581116bceb62fb8266522a346115030cafbea183))
- *(deps)* Bump rollup ([#1371](https://github.com/f-eld-ch/sitrep/issues/1371)) - ([58ef9af](https://github.com/f-eld-ch/sitrep/commit/58ef9af088cc04f0b1fa1c61da3294e306fb82e7))


## [26.2.2](https://github.com/f-eld-ch/sitrep/compare/v26.2.1..v26.2.2) - 2026-02-26

### ⚙️  Other

- *(deps)* Bump maplibre-gl from 5.18.0 to 5.19.0 in /ui ([#1369](https://github.com/f-eld-ch/sitrep/issues/1369)) - ([2414ee8](https://github.com/f-eld-ch/sitrep/commit/2414ee80f32b10e19e03a7896a5e87a50858f41c))
- *(deps)* Bump graphql from 16.12.0 to 16.13.0 in /ui ([#1370](https://github.com/f-eld-ch/sitrep/issues/1370)) - ([fd5edb6](https://github.com/f-eld-ch/sitrep/commit/fd5edb6dbe29d69affde89a977ba153d6864f61b))
- *(deps)* Bump maplibre-gl from 5.18.0 to 5.19.0 in /ui ([#1363](https://github.com/f-eld-ch/sitrep/issues/1363)) - ([2785ae3](https://github.com/f-eld-ch/sitrep/commit/2785ae3fea761cdcbb5f3c968f1729ed67fa1b66))
- *(deps)* Bump github.com/labstack/echo/v4 from 4.15.0 to 4.15.1 ([#1361](https://github.com/f-eld-ch/sitrep/issues/1361)) - ([b75f882](https://github.com/f-eld-ch/sitrep/commit/b75f8827aeed39c46f49673a40c172cd2bb4591e))
- *(deps)* Bump react-router from 7.13.0 to 7.13.1 in /ui ([#1364](https://github.com/f-eld-ch/sitrep/issues/1364)) - ([5efd1ae](https://github.com/f-eld-ch/sitrep/commit/5efd1aec83a002e338198d6ee5d45a4e8b21ee86))
- *(deps)* Bump @apollo/client from 4.1.5 to 4.1.6 in /ui ([#1365](https://github.com/f-eld-ch/sitrep/issues/1365)) - ([c5fe5b9](https://github.com/f-eld-ch/sitrep/commit/c5fe5b9bdf33a53e3465748b8674cc6fdbc27886))
- *(deps)* Bump i18next from 25.8.11 to 25.8.13 in /ui ([#1358](https://github.com/f-eld-ch/sitrep/issues/1358)) - ([50cdf62](https://github.com/f-eld-ch/sitrep/commit/50cdf626a17aa3bfce8289f0c13199a998535e31))
- *(deps)* Bump the openfeature group in /ui with 3 updates ([#1353](https://github.com/f-eld-ch/sitrep/issues/1353)) - ([020d009](https://github.com/f-eld-ch/sitrep/commit/020d009a25ee7058d9ec024ccffd1242c72d48cb))
- *(deps)* Bump i18next from 25.8.10 to 25.8.11 in /ui ([#1354](https://github.com/f-eld-ch/sitrep/issues/1354)) - ([0871218](https://github.com/f-eld-ch/sitrep/commit/0871218c4d7ac0ae1357ac30608b7ea52c8893bf))
- *(deps)* Bump @apollo/client from 4.1.4 to 4.1.5 in /ui ([#1356](https://github.com/f-eld-ch/sitrep/issues/1356)) - ([b9ed2a9](https://github.com/f-eld-ch/sitrep/commit/b9ed2a99e7a561548e1aa0041eb97d4c66edcd2f))


## [26.2.1](https://github.com/f-eld-ch/sitrep/compare/v26.2.0..v26.2.1) - 2026-02-18

### ⚙️  Other

- *(deps)* Bump i18next from 25.8.6 to 25.8.10 in /ui ([#1348](https://github.com/f-eld-ch/sitrep/issues/1348)) - ([e96e48b](https://github.com/f-eld-ch/sitrep/commit/e96e48b83a9ac89f3ddaa83c67c5f6be3fb0ffe1))
- *(deps)* Bump ajv ([#1351](https://github.com/f-eld-ch/sitrep/issues/1351)) - ([6ed2fe6](https://github.com/f-eld-ch/sitrep/commit/6ed2fe6a04404c7c033bb43135ff794e83c87b9b))
- *(deps)* Bump i18next-browser-languagedetector in /ui ([#1345](https://github.com/f-eld-ch/sitrep/issues/1345)) - ([3b1e02e](https://github.com/f-eld-ch/sitrep/commit/3b1e02e1339ea3ff3c9de8b60318b6fa952db1c1))
- *(deps)* Bump undici from 7.21.0 to 7.22.0 in /ui ([#1347](https://github.com/f-eld-ch/sitrep/issues/1347)) - ([aebd7f6](https://github.com/f-eld-ch/sitrep/commit/aebd7f6715fa03ae6884ec4d3e635a971a31c041))
- *(deps)* Bump ol from 10.7.0 to 10.8.0 in /ui ([#1340](https://github.com/f-eld-ch/sitrep/issues/1340)) - ([6a157c2](https://github.com/f-eld-ch/sitrep/commit/6a157c2023ba0bb45ee7ef451f66de6a76f6ce00))
- *(deps)* Bump i18next from 25.8.4 to 25.8.6 in /ui ([#1342](https://github.com/f-eld-ch/sitrep/issues/1342)) - ([61ba65b](https://github.com/f-eld-ch/sitrep/commit/61ba65be36b88f83653415b3d896e4c4e5b09b66))
- *(deps)* Bump the fontawesome group in /ui with 4 updates ([#1338](https://github.com/f-eld-ch/sitrep/issues/1338)) - ([7f23c14](https://github.com/f-eld-ch/sitrep/commit/7f23c1491f8314ad95bdb0d93f7a37d38cb6e39a))
- *(deps)* Bump maplibre-gl from 5.17.0 to 5.18.0 in /ui ([#1337](https://github.com/f-eld-ch/sitrep/issues/1337)) - ([4e25e20](https://github.com/f-eld-ch/sitrep/commit/4e25e207f002d964271713615845b49eef868a43))
- *(deps)* Bump github.com/zitadel/oidc/v3 from 3.45.3 to 3.45.4 ([#1331](https://github.com/f-eld-ch/sitrep/issues/1331)) - ([8098d28](https://github.com/f-eld-ch/sitrep/commit/8098d28b224b7626f167b9376100ab0e6ff8c503))
- *(deps)* Bump @fortawesome/react-fontawesome ([#1328](https://github.com/f-eld-ch/sitrep/issues/1328)) - ([ad249a3](https://github.com/f-eld-ch/sitrep/commit/ad249a3a181463361a319fea8c1507b78cd72ae3))
- *(deps)* Bump undici from 7.20.0 to 7.21.0 in /ui ([#1329](https://github.com/f-eld-ch/sitrep/issues/1329)) - ([076cf4b](https://github.com/f-eld-ch/sitrep/commit/076cf4b9d0b0485fe3198c6a7e6e31c044c72997))
- *(deps)* Bump the turf group in /ui with 7 updates ([#1333](https://github.com/f-eld-ch/sitrep/issues/1333)) - ([9803c61](https://github.com/f-eld-ch/sitrep/commit/9803c61a2b19b3c3da7c3e66d443a74df9fe77e9))
- *(deps)* Bump html-react-parser from 5.2.16 to 5.2.17 in /ui ([#1334](https://github.com/f-eld-ch/sitrep/issues/1334)) - ([d1022d3](https://github.com/f-eld-ch/sitrep/commit/d1022d32253b5c17cb3daa6b36323aa15d9b5875))
- *(security)* Update tar to 7.5.9 ([#1352](https://github.com/f-eld-ch/sitrep/issues/1352)) - ([94f98c7](https://github.com/f-eld-ch/sitrep/commit/94f98c74fa8921a321f1fb567097cae36917314d))


## [26.2.0](https://github.com/f-eld-ch/sitrep/compare/v26.1.0..v26.2.0) - 2026-02-06

### 🐛 Bug Fixes

- *(telemetry)* Update otel semconv to 1.39.0 - ([0d9ee7c](https://github.com/f-eld-ch/sitrep/commit/0d9ee7c9ef7677c2c3fd5cb122ce4a275b6bd9d2))
- *(ui)* Use proper targetingKey for featureflag evaluation - ([b76338a](https://github.com/f-eld-ch/sitrep/commit/b76338aec6d51fd223f651125f9dfd6de2e080cd))

### ⚙️  Other

- *(deps)* Bump the turf group in /ui with 7 updates ([#1307](https://github.com/f-eld-ch/sitrep/issues/1307)) - ([34805ca](https://github.com/f-eld-ch/sitrep/commit/34805ca92199eea0e1f9c38d310a011e8bb9d524))
- *(deps)* Bump undici from 7.19.1 to 7.20.0 in /ui ([#1311](https://github.com/f-eld-ch/sitrep/issues/1311)) - ([2d0d1ab](https://github.com/f-eld-ch/sitrep/commit/2d0d1ab291c8a5c571ba269b6c9444394bb7bee5))
- *(deps)* Bump github.com/samber/slog-multi from 1.7.0 to 1.7.1 ([#1315](https://github.com/f-eld-ch/sitrep/issues/1315)) - ([a2032ec](https://github.com/f-eld-ch/sitrep/commit/a2032ec1ac019ec8594499bb118eeb6212bbf561))
- *(deps)* Bump @apollo/client from 4.1.2 to 4.1.3 in /ui ([#1310](https://github.com/f-eld-ch/sitrep/issues/1310)) - ([24a10f0](https://github.com/f-eld-ch/sitrep/commit/24a10f0762fc8de07713433de4f25bda66386930))
- *(deps)* Bump maplibre-gl from 5.16.0 to 5.17.0 in /ui ([#1303](https://github.com/f-eld-ch/sitrep/issues/1303)) - ([fa66e31](https://github.com/f-eld-ch/sitrep/commit/fa66e3149aa7d49357727771be9cdeac0a77808d))
- *(deps)* Bump react-i18next from 16.5.3 to 16.5.4 in /ui ([#1305](https://github.com/f-eld-ch/sitrep/issues/1305)) - ([e1a7559](https://github.com/f-eld-ch/sitrep/commit/e1a7559cbd1e0073f6c29373146e908db61b663d))
- *(deps)* Bump the otel group with 12 updates ([#1313](https://github.com/f-eld-ch/sitrep/issues/1313)) - ([f914fb4](https://github.com/f-eld-ch/sitrep/commit/f914fb43165e0b34c2ff2ffa92d347b2a85192cb))
- *(deps)* Bump html-react-parser from 5.2.12 to 5.2.16 in /ui ([#1320](https://github.com/f-eld-ch/sitrep/issues/1320)) - ([9d994f2](https://github.com/f-eld-ch/sitrep/commit/9d994f20afcbc557232835668063a09e4b731247))
- *(deps)* Bump @isaacs/brace-expansion ([#1322](https://github.com/f-eld-ch/sitrep/issues/1322)) - ([4b329aa](https://github.com/f-eld-ch/sitrep/commit/4b329aad84de4137e2bc1fb2204dba79e424bef4))
- *(deps)* Bump i18next from 25.8.0 to 25.8.4 in /ui ([#1324](https://github.com/f-eld-ch/sitrep/issues/1324)) - ([d2811ea](https://github.com/f-eld-ch/sitrep/commit/d2811eab4abecba155c9cd41d8a884bc5ec7f68c))
- *(deps)* Bump react-router from 7.12.0 to 7.13.0 in /ui ([#1299](https://github.com/f-eld-ch/sitrep/issues/1299)) - ([35cd6b1](https://github.com/f-eld-ch/sitrep/commit/35cd6b1148ede980d5d2063800efb601e26663f6))
- *(deps)* Bump undici from 7.19.0 to 7.19.1 in /ui ([#1295](https://github.com/f-eld-ch/sitrep/issues/1295)) - ([9904e4d](https://github.com/f-eld-ch/sitrep/commit/9904e4df4f6adc0fdacd0bbae64d1756ca0ce0dc))
- *(deps)* Bump html-react-parser from 5.2.11 to 5.2.12 in /ui ([#1294](https://github.com/f-eld-ch/sitrep/issues/1294)) - ([e76216f](https://github.com/f-eld-ch/sitrep/commit/e76216fad0cf3090cbb41c6ac6dea9b9fe73b1d8))
- *(deps)* Bump react from 19.2.3 to 19.2.4 in /ui ([#1296](https://github.com/f-eld-ch/sitrep/issues/1296)) - ([3308b10](https://github.com/f-eld-ch/sitrep/commit/3308b10838424958a637308c8be118690654f3eb))
- *(deps)* Bump lodash ([#1291](https://github.com/f-eld-ch/sitrep/issues/1291)) - ([bf79d59](https://github.com/f-eld-ch/sitrep/commit/bf79d590f74502beb93fb169d0dbef4f327d119e))
- *(deps)* Bump lodash-es ([#1289](https://github.com/f-eld-ch/sitrep/issues/1289)) - ([020e433](https://github.com/f-eld-ch/sitrep/commit/020e4336c7d6a091f7c5a6a54870bbda00608e3e))
- *(deps)* Bump undici from 7.18.2 to 7.19.0 in /ui ([#1288](https://github.com/f-eld-ch/sitrep/issues/1288)) - ([b19ad8f](https://github.com/f-eld-ch/sitrep/commit/b19ad8f08220321c1aaeebe4d06919ae1869faf5))
- *(deps)* Bump @apollo/client from 4.1.1 to 4.1.2 in /ui ([#1286](https://github.com/f-eld-ch/sitrep/issues/1286)) - ([a1c81be](https://github.com/f-eld-ch/sitrep/commit/a1c81be6f5e5f6058d52515e8254440c4d79d57e))
- *(deps)* Bump @apollo/client from 4.1.0 to 4.1.1 in /ui ([#1284](https://github.com/f-eld-ch/sitrep/issues/1284)) - ([9d76a06](https://github.com/f-eld-ch/sitrep/commit/9d76a06e808e09784ab8722261a92318a9e96a10))
- *(deps)* Bump i18next from 25.7.4 to 25.8.0 in /ui ([#1285](https://github.com/f-eld-ch/sitrep/issues/1285)) - ([cadafd4](https://github.com/f-eld-ch/sitrep/commit/cadafd4a53c12ba97eb2bd39a34181476820b627))
- *(deps)* Bump @openfeature/react-sdk in /ui in the openfeature group ([#1279](https://github.com/f-eld-ch/sitrep/issues/1279)) - ([83e84fb](https://github.com/f-eld-ch/sitrep/commit/83e84fb0b3770ee510a6c1532777f878e4f1a84e))
- *(deps)* Bump @watergis/maplibre-gl-export in /ui ([#1280](https://github.com/f-eld-ch/sitrep/issues/1280)) - ([1e7efd3](https://github.com/f-eld-ch/sitrep/commit/1e7efd300d34c39f10572be11c0e67cfb454ac28))
- *(deps)* Bump react-i18next from 16.5.2 to 16.5.3 in /ui ([#1273](https://github.com/f-eld-ch/sitrep/issues/1273)) - ([4e3d506](https://github.com/f-eld-ch/sitrep/commit/4e3d5068d69949eb625ab48feab3ae79c547b4d7))
- *(deps)* Bump @apollo/client from 4.0.12 to 4.1.0 in /ui ([#1277](https://github.com/f-eld-ch/sitrep/issues/1277)) - ([ab49209](https://github.com/f-eld-ch/sitrep/commit/ab49209f38184063b84df76bdc3ffd6d5924cadd))
- *(deps)* Bump the turf group in /ui with 7 updates ([#1272](https://github.com/f-eld-ch/sitrep/issues/1272)) - ([e81f649](https://github.com/f-eld-ch/sitrep/commit/e81f64906153c5c66e1c5fd0147891a637873475))
- *(deps)* Downgrade to @flipt-io/flipt-client-js 0.2.0 - ([37a47e1](https://github.com/f-eld-ch/sitrep/commit/37a47e1c55ab6f1e1bb4378e4d59fcadd10899b9))
- *(deps)* Bump react-i18next from 16.5.1 to 16.5.2 in /ui ([#1268](https://github.com/f-eld-ch/sitrep/issues/1268)) - ([eafa3ad](https://github.com/f-eld-ch/sitrep/commit/eafa3ad8a4ac7429df6888bf1f4a581c546d9257))
- *(deps)* Bump @apollo/client from 4.0.11 to 4.0.12 in /ui ([#1269](https://github.com/f-eld-ch/sitrep/issues/1269)) - ([951785f](https://github.com/f-eld-ch/sitrep/commit/951785f01ce675c4d078e532b3f70c4824d58c83))
- *(deps)* Bump github.com/zitadel/oidc/v3 from 3.45.1 to 3.45.3 ([#1265](https://github.com/f-eld-ch/sitrep/issues/1265)) - ([939126b](https://github.com/f-eld-ch/sitrep/commit/939126b2c4b0bebf8f29cacb5da9cc79380d5332))
- *(deps)* Bump maplibre-gl from 5.15.0 to 5.16.0 in /ui ([#1267](https://github.com/f-eld-ch/sitrep/issues/1267)) - ([f2759ec](https://github.com/f-eld-ch/sitrep/commit/f2759ece8137afd0d217d43ce0ca3e85d52612b7))
- *(deps)* Bump @openfeature/flipt-web-provider from 0.1.2 to 0.1.6 in /ui in the openfeature group ([#1259](https://github.com/f-eld-ch/sitrep/issues/1259)) - ([9000a1e](https://github.com/f-eld-ch/sitrep/commit/9000a1ecc15aeb9284333ea08423268e6ce44591))
- *(deps)* Bump i18next from 25.7.3 to 25.7.4 in /ui ([#1262](https://github.com/f-eld-ch/sitrep/issues/1262)) - ([4823f56](https://github.com/f-eld-ch/sitrep/commit/4823f56e35e5bbb378346c519ca5e9f6ef6e5a8b))
- *(deps)* Bump react-router ([#1263](https://github.com/f-eld-ch/sitrep/issues/1263)) - ([12b7559](https://github.com/f-eld-ch/sitrep/commit/12b7559867bb689bd4159e13ddef4c963914406d))
- *(deps)* Bump react-router from 7.11.0 to 7.12.0 in /ui ([#1260](https://github.com/f-eld-ch/sitrep/issues/1260)) - ([f36816b](https://github.com/f-eld-ch/sitrep/commit/f36816ba417eda7d9c714938c0bb82c4ed02c5fc))
- *(deps)* Bump github.com/samber/slog-multi from 1.6.0 to 1.7.0 ([#1258](https://github.com/f-eld-ch/sitrep/issues/1258)) - ([5439596](https://github.com/f-eld-ch/sitrep/commit/54395964693f3a4ef78fbd603753e4352fb9abf5))
- *(deps)* Bump undici from 7.18.0 to 7.18.2 in /ui ([#1257](https://github.com/f-eld-ch/sitrep/issues/1257)) - ([b67844c](https://github.com/f-eld-ch/sitrep/commit/b67844c31b7d69ab332c9544dfe2b41bd36151fa))
- *(security)* Address 4 CVEs in jsPDF with upgrade from 4.0.0 to 4.1.0 ([#1326](https://github.com/f-eld-ch/sitrep/issues/1326)) - ([2a0fabc](https://github.com/f-eld-ch/sitrep/commit/2a0fabcbfe6169d5361be54d212216cbdeae9dc1))


## [26.1.0](https://github.com/f-eld-ch/sitrep/compare/v25.12.1..v26.1.0) - 2026-01-05

### ⛰️  Features

- *(map)* Enable coordinate search ([#1233](https://github.com/f-eld-ch/sitrep/issues/1233)) - ([627b249](https://github.com/f-eld-ch/sitrep/commit/627b249c42d986d5926904df693fdc984a1b650b))

### ⚙️  Other

- *(deps)* Bump undici from 7.16.0 to 7.18.0 in /ui ([#1254](https://github.com/f-eld-ch/sitrep/issues/1254)) - ([85404fa](https://github.com/f-eld-ch/sitrep/commit/85404fa80f51205c88abd1cd4b61de9a6095ad7d))
- *(deps)* Bump react from 19.2.1 to 19.2.3 in /ui ([#1247](https://github.com/f-eld-ch/sitrep/issues/1247)) - ([86154ac](https://github.com/f-eld-ch/sitrep/commit/86154ac44a64c51b1a0e2bea368280c549ba7387))
- *(deps)* Bump github.com/labstack/echo/v4 from 4.14.0 to 4.15.0 ([#1250](https://github.com/f-eld-ch/sitrep/issues/1250)) - ([bf8f58b](https://github.com/f-eld-ch/sitrep/commit/bf8f58b0739d1b1b8d7a666cb5f02e65add02e5d))
- *(deps)* Bump maplibre-gl from 5.14.0 to 5.15.0 in /ui ([#1239](https://github.com/f-eld-ch/sitrep/issues/1239)) - ([3d67724](https://github.com/f-eld-ch/sitrep/commit/3d6772409eb3146064d51d45aaaaf441d07c66dd))
- *(deps)* Bump react-i18next from 16.5.0 to 16.5.1 in /ui ([#1249](https://github.com/f-eld-ch/sitrep/issues/1249)) - ([376167f](https://github.com/f-eld-ch/sitrep/commit/376167fa8ddea3afb182864d0f4a6c621618bc77))
- *(deps)* Bump html-react-parser from 5.2.10 to 5.2.11 in /ui ([#1246](https://github.com/f-eld-ch/sitrep/issues/1246)) - ([8e046a3](https://github.com/f-eld-ch/sitrep/commit/8e046a3bb5223880400b78b94a49fb29e28d50eb))
- *(deps)* Bump react-router from 7.10.1 to 7.11.0 in /ui ([#1240](https://github.com/f-eld-ch/sitrep/issues/1240)) - ([f4c4575](https://github.com/f-eld-ch/sitrep/commit/f4c4575f5db0744457b741ae5aefc5ae0507fbbc))
- *(deps)* Bump @apollo/client from 4.0.10 to 4.0.11 in /ui ([#1236](https://github.com/f-eld-ch/sitrep/issues/1236)) - ([1864308](https://github.com/f-eld-ch/sitrep/commit/18643080d4679232ba14b40645af38c075307fb7))
- *(deps)* Bump the openfeature group across 1 directory with 2 updates ([#1229](https://github.com/f-eld-ch/sitrep/issues/1229)) - ([853d4a1](https://github.com/f-eld-ch/sitrep/commit/853d4a194d123c97cd0b9b0e3fb6368f7ab7da6a))
- *(deps)* Bump i18next from 25.7.2 to 25.7.3 in /ui ([#1228](https://github.com/f-eld-ch/sitrep/issues/1228)) - ([89934f3](https://github.com/f-eld-ch/sitrep/commit/89934f38a16297654f986db52aebde7d16925f34))
- *(deps)* Bump react-i18next from 16.4.1 to 16.5.0 in /ui ([#1220](https://github.com/f-eld-ch/sitrep/issues/1220)) - ([7af99fe](https://github.com/f-eld-ch/sitrep/commit/7af99fe28c48a1e895964f4a7eed0f50b657d987))
- *(deps)* Bump github.com/labstack/echo/v4 from 4.13.4 to 4.14.0 ([#1217](https://github.com/f-eld-ch/sitrep/issues/1217)) - ([563214b](https://github.com/f-eld-ch/sitrep/commit/563214bb437e6dab9add10c66509e5d607bd58c3))
- *(deps)* Bump @apollo/client from 4.0.9 to 4.0.10 in /ui ([#1212](https://github.com/f-eld-ch/sitrep/issues/1212)) - ([956d400](https://github.com/f-eld-ch/sitrep/commit/956d400e7fa50051b51737537fb99a3fc2fc04b0))
- *(deps)* Bump react-i18next from 16.4.0 to 16.4.1 in /ui ([#1214](https://github.com/f-eld-ch/sitrep/issues/1214)) - ([d66b627](https://github.com/f-eld-ch/sitrep/commit/d66b62725642e4a29429f03f6e87ad18471c0304))
- *(deps)* Bump the otel group across 1 directory with 12 updates ([#1209](https://github.com/f-eld-ch/sitrep/issues/1209)) - ([8bc19d6](https://github.com/f-eld-ch/sitrep/commit/8bc19d6b022f72450096ad6ca17aa2b31700563d))
- *(deps)* Bump i18next from 25.7.1 to 25.7.2 in /ui ([#1198](https://github.com/f-eld-ch/sitrep/issues/1198)) - ([e1cbfe9](https://github.com/f-eld-ch/sitrep/commit/e1cbfe921d5380060c364d0debe8d973fbb386b6))
- *(security)* Update jspdf to v4.0.0 ([#1255](https://github.com/f-eld-ch/sitrep/issues/1255)) - ([5e6dff0](https://github.com/f-eld-ch/sitrep/commit/5e6dff01ad4872e599917ee7b1bf387910a43dbb))


## [25.12.1](https://github.com/f-eld-ch/sitrep/compare/v25.12.0..v25.12.1) - 2025-12-08

### ⛰️  Features

- *(ui)* Upgrade to react 19 ([#1196](https://github.com/f-eld-ch/sitrep/issues/1196)) - ([a99a1e5](https://github.com/f-eld-ch/sitrep/commit/a99a1e57eee7c4d7233e7d985f0aea1d3d521454))

### ⚙️  Other

- *(deps)* Bump react-i18next from 16.3.5 to 16.4.0 in /ui ([#1194](https://github.com/f-eld-ch/sitrep/issues/1194)) - ([9eaabec](https://github.com/f-eld-ch/sitrep/commit/9eaabeca03dbe6c33be8363a583d73c95cf22122))


## [25.12.0](https://github.com/f-eld-ch/sitrep/compare/v25.11.3..v25.12.0) - 2025-12-05

### ⛰️  Features

- *(lang)* Translate translations.json in fr ([#1177](https://github.com/f-eld-ch/sitrep/issues/1177)) - ([6180be4](https://github.com/f-eld-ch/sitrep/commit/6180be4581c23f45bb62b7f7f92bfac04e7a62fd))
- *(lang)* Updates for project Sitrep and language it ([#1176](https://github.com/f-eld-ch/sitrep/issues/1176)) - ([6083054](https://github.com/f-eld-ch/sitrep/commit/6083054ebdc5cc3ad06bfd9942548fecfcaf6f9e))
- *(lang)* Translate translations.json in en ([#1175](https://github.com/f-eld-ch/sitrep/issues/1175)) - ([8067566](https://github.com/f-eld-ch/sitrep/commit/8067566d7f39ad147aa707c4e5aed3ee58aeccc1))
- *(lang)* Translate translations.json in fr ([#1174](https://github.com/f-eld-ch/sitrep/issues/1174)) - ([1fc7542](https://github.com/f-eld-ch/sitrep/commit/1fc75425806513dd03af4737c44809e99aa639f4))
- *(lang)* Updates for project Sitrep and language fr ([#1172](https://github.com/f-eld-ch/sitrep/issues/1172)) - ([5113345](https://github.com/f-eld-ch/sitrep/commit/5113345b187d476b15081bfb32763f1b6cb33ce8))
- *(lang)* Updates for project Sitrep and language en ([#1171](https://github.com/f-eld-ch/sitrep/issues/1171)) - ([4f6a246](https://github.com/f-eld-ch/sitrep/commit/4f6a246d858db0d25d6b64149a07a8ce70e9fe67))
- *(ui)* Improve stylecontroller translations ([#1178](https://github.com/f-eld-ch/sitrep/issues/1178)) - ([b0b9744](https://github.com/f-eld-ch/sitrep/commit/b0b97442815961585e757742f1dcf4e26139fcd1))
- *(ui)* Add missing translations ([#1173](https://github.com/f-eld-ch/sitrep/issues/1173)) - ([c8c2b2e](https://github.com/f-eld-ch/sitrep/commit/c8c2b2e4f3e7e72eb3f917b70191463e69f56dfe))

### ⚙️  Other

- *(deps)* Bump maplibre-gl from 5.13.0 to 5.14.0 in /ui ([#1189](https://github.com/f-eld-ch/sitrep/issues/1189)) - ([de7715a](https://github.com/f-eld-ch/sitrep/commit/de7715a79eb75230d26a2a6a490ae45e3c65113a))
- *(deps)* Bump github.com/zitadel/oidc/v3 from 3.45.0 to 3.45.1 ([#1191](https://github.com/f-eld-ch/sitrep/issues/1191)) - ([92968ed](https://github.com/f-eld-ch/sitrep/commit/92968ed5f13fd4ec90738124c30e942bf13026de))
- *(deps)* Bump react-router from 7.10.0 to 7.10.1 in /ui ([#1192](https://github.com/f-eld-ch/sitrep/issues/1192)) - ([bc9daa3](https://github.com/f-eld-ch/sitrep/commit/bc9daa356d21451a66229291a546d440d5df6ff5))
- *(deps)* Bump i18next from 25.6.3 to 25.7.1 in /ui ([#1181](https://github.com/f-eld-ch/sitrep/issues/1181)) - ([3a5baf5](https://github.com/f-eld-ch/sitrep/commit/3a5baf59f7243334643073a87967e34ba1a89d21))
- *(deps)* Bump github/codeql-action from 4.31.5 to 4.31.6 ([#1179](https://github.com/f-eld-ch/sitrep/issues/1179)) - ([1eee05a](https://github.com/f-eld-ch/sitrep/commit/1eee05a5a70163aedd7668dd27caf253029f7ce0))
- *(deps)* Bump mdast-util-to-hast ([#1182](https://github.com/f-eld-ch/sitrep/issues/1182)) - ([4b68800](https://github.com/f-eld-ch/sitrep/commit/4b6880021a0619e537a5cf46c25daffcf11644eb))
- *(deps)* Bump react-router from 7.9.6 to 7.10.0 in /ui ([#1183](https://github.com/f-eld-ch/sitrep/issues/1183)) - ([8080b8f](https://github.com/f-eld-ch/sitrep/commit/8080b8f605fe384d0a9fa8f4946d26680173776c))
- *(deps)* Bump actions/checkout from 6.0.0 to 6.0.1 ([#1185](https://github.com/f-eld-ch/sitrep/issues/1185)) - ([25347c2](https://github.com/f-eld-ch/sitrep/commit/25347c2214588eeb00f5531b529349ca617ce409))
- *(deps)* Bump docker/metadata-action from 5.9.0 to 5.10.0 ([#1165](https://github.com/f-eld-ch/sitrep/issues/1165)) - ([f3f51fe](https://github.com/f-eld-ch/sitrep/commit/f3f51fe488138b28e67a7d9c72b1ed80c176cc82))
- *(deps)* Bump @fortawesome/react-fontawesome ([#1168](https://github.com/f-eld-ch/sitrep/issues/1168)) - ([9339abf](https://github.com/f-eld-ch/sitrep/commit/9339abf009381bb9334e36f6069584151de3a277))
- *(deps)* Bump the turf group in /ui with 3 updates ([#1170](https://github.com/f-eld-ch/sitrep/issues/1170)) - ([34df4ab](https://github.com/f-eld-ch/sitrep/commit/34df4abad3fecf60e17ca80fe88b77099cd16ce3))


## [25.11.3](https://github.com/f-eld-ch/sitrep/compare/v25.11.2..v25.11.3) - 2025-11-26

### ⛰️  Features

- *(ui)* Provide incident contextual navigation ([#1162](https://github.com/f-eld-ch/sitrep/issues/1162)) - ([6c882f9](https://github.com/f-eld-ch/sitrep/commit/6c882f962465f82d470978fc7722ea557e3a8fac))


## [25.11.2](https://github.com/f-eld-ch/sitrep/compare/v25.11.1..v25.11.2) - 2025-11-24

### ⛰️  Features

- *(ui)* Allow incidents to be deleted when closed ([#1156](https://github.com/f-eld-ch/sitrep/issues/1156)) - ([e6cbb92](https://github.com/f-eld-ch/sitrep/commit/e6cbb9287f67f8e217c558a1e82be597b6c3b278))

### ⚙️  Other

- *(deps)* Bump i18next from 25.6.2 to 25.6.3 in /ui ([#1148](https://github.com/f-eld-ch/sitrep/issues/1148)) - ([2a2b2af](https://github.com/f-eld-ch/sitrep/commit/2a2b2af8dae637756804086431d4d7faa946f83e))
- *(deps)* Bump react-i18next from 16.3.3 to 16.3.5 in /ui ([#1151](https://github.com/f-eld-ch/sitrep/issues/1151)) - ([42bfb54](https://github.com/f-eld-ch/sitrep/commit/42bfb54afb221cf07cca83bf3a983c60448007bb))
- *(deps)* Bump golang.org/x/crypto ([#1150](https://github.com/f-eld-ch/sitrep/issues/1150)) - ([ae70680](https://github.com/f-eld-ch/sitrep/commit/ae7068093ad7c4ac4424589e20a897784fbcc08e))
- *(deps)* Bump @turf/helpers from 7.2.0 to 7.3.0 in /ui ([#1142](https://github.com/f-eld-ch/sitrep/issues/1142)) - ([5ac8fe3](https://github.com/f-eld-ch/sitrep/commit/5ac8fe3b946d0023f3f1d4a280c021d7e1efc8fa))
- *(deps)* Bump @turf/bearing from 7.2.0 to 7.3.0 in /ui ([#1140](https://github.com/f-eld-ch/sitrep/issues/1140)) - ([996a7ab](https://github.com/f-eld-ch/sitrep/commit/996a7ab0714a9a39aa3212f3ef6991633d6491fa))
- *(deps)* Bump @turf/center from 7.2.0 to 7.3.0 in /ui ([#1143](https://github.com/f-eld-ch/sitrep/issues/1143)) - ([3282001](https://github.com/f-eld-ch/sitrep/commit/32820010d153030c4077c69c872b6d1f92cb0429))
- *(deps)* Bump github.com/samber/slog-multi from 1.5.0 to 1.6.0 ([#1144](https://github.com/f-eld-ch/sitrep/issues/1144)) - ([ec8c1e7](https://github.com/f-eld-ch/sitrep/commit/ec8c1e7f66ec614c74ac4202ebde645d0f302d2d))


## [25.11.1](https://github.com/f-eld-ch/sitrep/compare/v25.11.0..v25.11.1) - 2025-11-17

### 🐛 Bug Fixes

- *(hasura)* Make sure users work on triage ([#1138](https://github.com/f-eld-ch/sitrep/issues/1138)) - ([505b508](https://github.com/f-eld-ch/sitrep/commit/505b508c04e701958fdf8b7096889b711acfdc12))


## [25.11.0](https://github.com/f-eld-ch/sitrep/compare/v25.10.0..v25.11.0) - 2025-11-17

### 🐛 Bug Fixes

- *(journal)* Use proper medium in messagesheets ([#1136](https://github.com/f-eld-ch/sitrep/issues/1136)) - ([49eca70](https://github.com/f-eld-ch/sitrep/commit/49eca70060f41da9687271f10971717b3fedf90f))

### ⚙️  Other

- *(deps)* Bump github/codeql-action from 4.31.2 to 4.31.3 ([#1133](https://github.com/f-eld-ch/sitrep/issues/1133)) - ([c117b00](https://github.com/f-eld-ch/sitrep/commit/c117b001c1fe6f3c82d192b01b2efa3c1cd96912))
- *(deps)* Bump react-i18next from 16.3.2 to 16.3.3 in /ui ([#1134](https://github.com/f-eld-ch/sitrep/issues/1134)) - ([ee10111](https://github.com/f-eld-ch/sitrep/commit/ee101118d3932ea5217583a8a6448416ad0178cd))
- *(deps)* Bump ol from 10.6.1 to 10.7.0 in /ui ([#1130](https://github.com/f-eld-ch/sitrep/issues/1130)) - ([7c6033e](https://github.com/f-eld-ch/sitrep/commit/7c6033e059639d5957b3f82209c66b2adc4da222))
- *(deps)* Bump i18next from 25.6.0 to 25.6.2 in /ui ([#1129](https://github.com/f-eld-ch/sitrep/issues/1129)) - ([4d364e5](https://github.com/f-eld-ch/sitrep/commit/4d364e51b3779b72352bad2bf16647dbe47d6c45))
- *(deps)* Bump react-router from 7.9.5 to 7.9.6 in /ui ([#1128](https://github.com/f-eld-ch/sitrep/issues/1128)) - ([ddacd20](https://github.com/f-eld-ch/sitrep/commit/ddacd20dc13f857ad79977abac966f0ad93cd480))
- *(deps)* Bump maplibre-gl from 5.9.0 to 5.12.0 in /ui ([#1131](https://github.com/f-eld-ch/sitrep/issues/1131)) - ([af7d554](https://github.com/f-eld-ch/sitrep/commit/af7d5547d981bf5d70453c6b62931291eda131db))
- *(deps)* Bump react-i18next from 16.2.4 to 16.3.2 in /ui ([#1127](https://github.com/f-eld-ch/sitrep/issues/1127)) - ([6d995e3](https://github.com/f-eld-ch/sitrep/commit/6d995e39966fa5d54896714bb72592c2c7d7b224))
- *(deps)* Bump html-react-parser from 5.2.7 to 5.2.8 in /ui ([#1123](https://github.com/f-eld-ch/sitrep/issues/1123)) - ([ca3645d](https://github.com/f-eld-ch/sitrep/commit/ca3645d3bc8b9472970479743a4ccc340ed7f764))
- *(deps)* Bump @openfeature/react-sdk from 1.0.1 to 1.0.2 in /ui ([#1118](https://github.com/f-eld-ch/sitrep/issues/1118)) - ([71940e8](https://github.com/f-eld-ch/sitrep/commit/71940e8edff68bdcdae10b358806b41a0b1489ea))
- *(deps)* Bump react-router from 7.9.4 to 7.9.5 in /ui ([#1119](https://github.com/f-eld-ch/sitrep/issues/1119)) - ([5ccb831](https://github.com/f-eld-ch/sitrep/commit/5ccb831b34ba4ef6eef9e75196f1986980da0c7c))
- *(deps)* Bump graphql from 16.11.0 to 16.12.0 in /ui ([#1120](https://github.com/f-eld-ch/sitrep/issues/1120)) - ([48dd5d0](https://github.com/f-eld-ch/sitrep/commit/48dd5d0079b29ed3f048e7c93668db9197505682))
- *(deps)* Bump docker/metadata-action from 5.8.0 to 5.9.0 ([#1112](https://github.com/f-eld-ch/sitrep/issues/1112)) - ([91a5527](https://github.com/f-eld-ch/sitrep/commit/91a552738a094a4ffb2ab094dc4c2d04587073b7))
- *(deps)* Bump github/codeql-action from 4.31.0 to 4.31.2 ([#1111](https://github.com/f-eld-ch/sitrep/issues/1111)) - ([672a2ff](https://github.com/f-eld-ch/sitrep/commit/672a2ff11b954289443f14263fd90e70220ec041))
- *(deps)* Bump @mapbox/mapbox-gl-draw from 1.5.0 to 1.5.1 in /ui ([#1122](https://github.com/f-eld-ch/sitrep/issues/1122)) - ([f1316cc](https://github.com/f-eld-ch/sitrep/commit/f1316cc1fc3b45e5dd9e30b8bb9bc2c8c1aebdbe))
- *(deps)* Bump dayjs from 1.11.18 to 1.11.19 in /ui ([#1116](https://github.com/f-eld-ch/sitrep/issues/1116)) - ([69dbc34](https://github.com/f-eld-ch/sitrep/commit/69dbc34f6a67591c1d452e245c881982158d2ce3))
- *(deps)* Bump actions/dependency-review-action from 4.8.1 to 4.8.2 ([#1125](https://github.com/f-eld-ch/sitrep/issues/1125)) - ([55d1ed8](https://github.com/f-eld-ch/sitrep/commit/55d1ed888258d8689fac1454d71419c844734551))
- *(deps)* Bump react-i18next from 16.2.0 to 16.2.4 in /ui ([#1117](https://github.com/f-eld-ch/sitrep/issues/1117)) - ([bc2b60a](https://github.com/f-eld-ch/sitrep/commit/bc2b60aaeeb029a07e534518b51468abaa1f4ff5))
- *(deps)* Bump @apollo/client from 4.0.7 to 4.0.9 in /ui ([#1115](https://github.com/f-eld-ch/sitrep/issues/1115)) - ([841e8af](https://github.com/f-eld-ch/sitrep/commit/841e8afcbdf19c6712e897e572c7106705a5a8ac))
- *(deps)* Bump docker/setup-qemu-action from 3.6.0 to 3.7.0 ([#1113](https://github.com/f-eld-ch/sitrep/issues/1113)) - ([4945634](https://github.com/f-eld-ch/sitrep/commit/4945634ae268bfe1ed2fd6309b2a3eed96055c85))
- *(deps)* Bump @openfeature/web-sdk from 1.7.0 to 1.7.1 in /ui ([#1121](https://github.com/f-eld-ch/sitrep/issues/1121)) - ([e2a7803](https://github.com/f-eld-ch/sitrep/commit/e2a780367bc00f90a5d08a2c743ba0b51edc1ea3))
- *(deps)* Bump react-i18next from 16.1.6 to 16.2.0 in /ui ([#1110](https://github.com/f-eld-ch/sitrep/issues/1110)) - ([f9ad233](https://github.com/f-eld-ch/sitrep/commit/f9ad233d235f9cf5b1dab0f50e4d6c0003c80945))
- *(deps)* Bump @openfeature/web-sdk from 1.6.2 to 1.7.0 in /ui ([#1100](https://github.com/f-eld-ch/sitrep/issues/1100)) - ([f04be05](https://github.com/f-eld-ch/sitrep/commit/f04be057250dec82c2f6a83248a01ce870dd695f))
- *(deps)* Bump react-i18next from 16.1.5 to 16.1.6 in /ui ([#1102](https://github.com/f-eld-ch/sitrep/issues/1102)) - ([bb41f08](https://github.com/f-eld-ch/sitrep/commit/bb41f08806d10ed666694a1bcb4c999591fbc57f))
- *(deps)* Bump react-i18next from 16.1.4 to 16.1.5 in /ui ([#1099](https://github.com/f-eld-ch/sitrep/issues/1099)) - ([106154b](https://github.com/f-eld-ch/sitrep/commit/106154bd356b64c70f9274fb044ce7fbdbbe825f))
- *(deps)* Bump react-i18next from 16.1.2 to 16.1.4 in /ui ([#1097](https://github.com/f-eld-ch/sitrep/issues/1097)) - ([c08e664](https://github.com/f-eld-ch/sitrep/commit/c08e6645374955c7557bcfc615d00139c11ecbe5))
- *(deps)* Bump react-i18next from 16.1.0 to 16.1.2 in /ui ([#1094](https://github.com/f-eld-ch/sitrep/issues/1094)) - ([8ad9937](https://github.com/f-eld-ch/sitrep/commit/8ad99371fe4a38d30b489c1c83e6cf74325c0e95))
- *(deps)* Bump react-i18next from 16.0.1 to 16.1.0 in /ui ([#1091](https://github.com/f-eld-ch/sitrep/issues/1091)) - ([02f7aaa](https://github.com/f-eld-ch/sitrep/commit/02f7aaa7e24933d99ec07959ee8fc07a3b5ef1a2))
- *(deps)* Bump actions/setup-node from 5.0.0 to 6.0.0 ([#1088](https://github.com/f-eld-ch/sitrep/issues/1088)) - ([94a7455](https://github.com/f-eld-ch/sitrep/commit/94a74556ef6b3db9b19fbb32b999c4c9140d3869))
- *(deps)* Bump react-to-print from 3.1.1 to 3.2.0 in /ui ([#1086](https://github.com/f-eld-ch/sitrep/issues/1086)) - ([21ddf02](https://github.com/f-eld-ch/sitrep/commit/21ddf029ea6dbc21248ed9f5bc0756bc68e4c8a0))
- *(deps)* Bump html-react-parser from 5.2.6 to 5.2.7 in /ui ([#1084](https://github.com/f-eld-ch/sitrep/issues/1084)) - ([dcf3f2e](https://github.com/f-eld-ch/sitrep/commit/dcf3f2ed0bc6e691d3cb72161b9965c3c29d6f28))
- *(deps)* Bump react-i18next from 16.0.0 to 16.0.1 in /ui ([#1083](https://github.com/f-eld-ch/sitrep/issues/1083)) - ([7195501](https://github.com/f-eld-ch/sitrep/commit/71955014421eca96e78fb5b75bec0e17b5223579))
- *(deps)* Bump i18next from 25.5.3 to 25.6.0 in /ui ([#1080](https://github.com/f-eld-ch/sitrep/issues/1080)) - ([d6dca6a](https://github.com/f-eld-ch/sitrep/commit/d6dca6a0801d7f11b796dff12d33fdec77fc51fa))
- *(deps)* Bump maplibre-gl from 5.8.0 to 5.9.0 in /ui ([#1078](https://github.com/f-eld-ch/sitrep/issues/1078)) - ([4e72520](https://github.com/f-eld-ch/sitrep/commit/4e7252005af4189bd35f14817603884fabcbb380))
- *(deps)* Bump react-router from 7.9.3 to 7.9.4 in /ui ([#1076](https://github.com/f-eld-ch/sitrep/issues/1076)) - ([0c0727f](https://github.com/f-eld-ch/sitrep/commit/0c0727f6bbd11b611423ae7d51d3de600c123c0b))
- *(deps)* Bump @fortawesome/react-fontawesome ([#1071](https://github.com/f-eld-ch/sitrep/issues/1071)) - ([cf868da](https://github.com/f-eld-ch/sitrep/commit/cf868dade1006482d11f1bd63339dadfcad53186))
- *(deps)* Bump react-map-gl from 8.0.4 to 8.1.0 in /ui ([#1072](https://github.com/f-eld-ch/sitrep/issues/1072)) - ([9ff86e7](https://github.com/f-eld-ch/sitrep/commit/9ff86e70ed163f5acbf97c4cc6fcc61aecc05325))


## [25.10.0](https://github.com/f-eld-ch/sitrep/compare/v25.8.3..v25.10.0) - 2025-10-02

### ⛰️  Features

- *(oidc)* Properly handle refresh tokens ([#1060](https://github.com/f-eld-ch/sitrep/issues/1060)) - ([a1f3a1a](https://github.com/f-eld-ch/sitrep/commit/a1f3a1a933a59c9fecdd4d1db2b569a695b2b5a3))

### 🐛 Bug Fixes

- *(backend)* Use otel semconv v1.37 - ([490b554](https://github.com/f-eld-ch/sitrep/commit/490b554e34ee9ba7ba38c9bdab876e59b528efcd))
- *(oidc)* Use proper scopes for refresh token handling ([#1061](https://github.com/f-eld-ch/sitrep/issues/1061)) - ([5e4367f](https://github.com/f-eld-ch/sitrep/commit/5e4367fdad26d429f94eb1695ab3bcedae98fc23))
- *(oidc)* Fix cookie length handling ([#1053](https://github.com/f-eld-ch/sitrep/issues/1053)) - ([96b337c](https://github.com/f-eld-ch/sitrep/commit/96b337c3572e9c648f65fd8a54c198b445e11687))
- *(ui)* Properly show spinner when loading data initially ([#1058](https://github.com/f-eld-ch/sitrep/issues/1058)) - ([522b84e](https://github.com/f-eld-ch/sitrep/commit/522b84ef2642466c59e7cacfdcf2b7bfa48a0310))

### ⚙️  Other

- *(dependabot)* Update go dependabot configuration ([#990](https://github.com/f-eld-ch/sitrep/issues/990)) - ([203f67a](https://github.com/f-eld-ch/sitrep/commit/203f67a7a4e5e7533c9168c79d3a0b8be22c5690))
- *(deps)* Bump ossf/scorecard-action from 2.4.2 to 2.4.3 ([#1063](https://github.com/f-eld-ch/sitrep/issues/1063)) - ([0c9c9da](https://github.com/f-eld-ch/sitrep/commit/0c9c9da98ce0a99a95ede623b20b52908d16c090))
- *(deps)* Bump i18next from 25.5.2 to 25.5.3 in /ui ([#1065](https://github.com/f-eld-ch/sitrep/issues/1065)) - ([d8740c2](https://github.com/f-eld-ch/sitrep/commit/d8740c2f472f0755b775cb647f1d6890626b2abb))
- *(deps)* Bump the fontawesome group in /ui with 4 updates ([#1064](https://github.com/f-eld-ch/sitrep/issues/1064)) - ([a7499bf](https://github.com/f-eld-ch/sitrep/commit/a7499bfab736d9035fba1a837f1e3626ccb36cdc))
- *(deps)* Bump maplibre-gl from 5.7.3 to 5.8.0 in /ui ([#1055](https://github.com/f-eld-ch/sitrep/issues/1055)) - ([94011c2](https://github.com/f-eld-ch/sitrep/commit/94011c22d66b348b12652dcb9ee5c54fa7d7570e))
- *(deps)* Bump @openfeature/web-sdk from 1.6.1 to 1.6.2 in /ui ([#1056](https://github.com/f-eld-ch/sitrep/issues/1056)) - ([327c927](https://github.com/f-eld-ch/sitrep/commit/327c9275f4790a8fe6e6f6766a1ada7ac6189990))
- *(deps)* Bump @apollo/client from 4.0.6 to 4.0.7 in /ui ([#1057](https://github.com/f-eld-ch/sitrep/issues/1057)) - ([31eba94](https://github.com/f-eld-ch/sitrep/commit/31eba9458a1a78f5eaeaa931fc668134cca8086c))
- *(deps)* Bump @openfeature/core from 1.9.0 to 1.9.1 in /ui ([#1049](https://github.com/f-eld-ch/sitrep/issues/1049)) - ([70ee831](https://github.com/f-eld-ch/sitrep/commit/70ee8319abb66ce2e5c2b2a23adaa52548c123fc))
- *(deps)* Bump github.com/zitadel/oidc/v3 from 3.44.0 to 3.45.0 ([#1052](https://github.com/f-eld-ch/sitrep/issues/1052)) - ([34e4fdf](https://github.com/f-eld-ch/sitrep/commit/34e4fdff45cbbe3fa9a90b87fa70d05265c5b748))
- *(deps)* Bump react-router from 7.9.2 to 7.9.3 in /ui ([#1045](https://github.com/f-eld-ch/sitrep/issues/1045)) - ([babbe59](https://github.com/f-eld-ch/sitrep/commit/babbe595282058a8c7532b25f2430b7a5d0ebbf6))
- *(deps)* Bump react-i18next from 15.7.3 to 16.0.0 in /ui ([#1046](https://github.com/f-eld-ch/sitrep/issues/1046)) - ([682cb50](https://github.com/f-eld-ch/sitrep/commit/682cb50cf2c02de760322bcf1914bb7b2222f1b0))
- *(deps)* Bump @apollo/client from 4.0.5 to 4.0.6 in /ui ([#1043](https://github.com/f-eld-ch/sitrep/issues/1043)) - ([b214500](https://github.com/f-eld-ch/sitrep/commit/b21450049fa8cb1fafd8613081fb4ab0024b0a54))
- *(deps)* Bump github/codeql-action from 3.30.3 to 3.30.4 ([#1044](https://github.com/f-eld-ch/sitrep/issues/1044)) - ([f1c6e57](https://github.com/f-eld-ch/sitrep/commit/f1c6e57b6c9cbf06e806fd4b962bd3d390a0aa95))
- *(deps)* Bump react-router from 7.9.1 to 7.9.2 in /ui ([#1041](https://github.com/f-eld-ch/sitrep/issues/1041)) - ([d406222](https://github.com/f-eld-ch/sitrep/commit/d406222798f6efa02e325bb45f1373e8775d1a62))
- *(deps)* Bump maplibre-gl from 5.7.1 to 5.7.3 in /ui ([#1033](https://github.com/f-eld-ch/sitrep/issues/1033)) - ([0606d24](https://github.com/f-eld-ch/sitrep/commit/0606d2441ab18aa21e74cc6254f60f6de0ff6cd0))
- *(deps)* Bump @apollo/client from 3.13.9 to 4.0.5 in /ui ([#1024](https://github.com/f-eld-ch/sitrep/issues/1024)) - ([f6eccd3](https://github.com/f-eld-ch/sitrep/commit/f6eccd35617a7bdb9be6cff70b3fd3dbb21f695c))
- *(deps)* Bump react-router from 7.9.0 to 7.9.1 in /ui ([#1027](https://github.com/f-eld-ch/sitrep/issues/1027)) - ([5ce0eba](https://github.com/f-eld-ch/sitrep/commit/5ce0eba06163c854d85a52f430b048fc1c15463e))
- *(deps)* Bump actions/create-github-app-token from 2.1.2 to 2.1.4 ([#1028](https://github.com/f-eld-ch/sitrep/issues/1028)) - ([989d8d2](https://github.com/f-eld-ch/sitrep/commit/989d8d2589ac6e8d66056f7a15e324c5f2eef4f8))
- *(deps)* Bump actions/create-github-app-token from 2.1.1 to 2.1.2 ([#1022](https://github.com/f-eld-ch/sitrep/issues/1022)) - ([00deae1](https://github.com/f-eld-ch/sitrep/commit/00deae1d5cfaf2d5b1eece836e644bdbef8b0234))
- *(deps)* Bump react-router from 7.8.2 to 7.9.0 in /ui ([#1021](https://github.com/f-eld-ch/sitrep/issues/1021)) - ([baf371a](https://github.com/f-eld-ch/sitrep/commit/baf371a8d86a373938a76d1fc57834de27945671))
- *(deps)* Bump i18next from 25.4.2 to 25.5.2 in /ui ([#1010](https://github.com/f-eld-ch/sitrep/issues/1010)) - ([1a3b647](https://github.com/f-eld-ch/sitrep/commit/1a3b64735292b0582a0d825310fd59f8944d665a))
- *(deps)* Bump actions/setup-node from 4.4.0 to 5.0.0 ([#1006](https://github.com/f-eld-ch/sitrep/issues/1006)) - ([9ce0143](https://github.com/f-eld-ch/sitrep/commit/9ce0143649ad7c3f2813acfd7d9ab49326842f10))
- *(deps)* Bump github.com/samber/slog-multi from 1.4.1 to 1.5.0 ([#1005](https://github.com/f-eld-ch/sitrep/issues/1005)) - ([0ba8b5b](https://github.com/f-eld-ch/sitrep/commit/0ba8b5b6d5de6791e08bfe6858414aade682bce1))
- *(deps)* Bump uuid from 11.1.0 to 13.0.0 in /ui ([#1014](https://github.com/f-eld-ch/sitrep/issues/1014)) - ([c314750](https://github.com/f-eld-ch/sitrep/commit/c314750d9f7754854befb0fa9675c484d9880fa3))
- *(deps)* Bump undici from 7.15.0 to 7.16.0 in /ui ([#1015](https://github.com/f-eld-ch/sitrep/issues/1015)) - ([2cdd290](https://github.com/f-eld-ch/sitrep/commit/2cdd290ee951fcc5bab428ce9fd3e61e82d8d796))
- *(deps)* Bump maplibre-gl from 5.7.0 to 5.7.1 in /ui ([#1008](https://github.com/f-eld-ch/sitrep/issues/1008)) - ([0b79315](https://github.com/f-eld-ch/sitrep/commit/0b793155eac7bf53fa1beed59cf2bb7bb7720f82))
- *(deps)* Bump actions/setup-go from 5.5.0 to 6.0.0 ([#1004](https://github.com/f-eld-ch/sitrep/issues/1004)) - ([7f47052](https://github.com/f-eld-ch/sitrep/commit/7f470528e8c4bd6932ca9351c358d50f1cd07983))
- *(deps)* Bump github.com/spf13/viper from 1.20.1 to 1.21.0 ([#1013](https://github.com/f-eld-ch/sitrep/issues/1013)) - ([59ee203](https://github.com/f-eld-ch/sitrep/commit/59ee2039ae5b84c01a374655a5e98318aa37f69f))
- *(deps)* Bump github/codeql-action from 3.30.0 to 3.30.3 ([#1019](https://github.com/f-eld-ch/sitrep/issues/1019)) - ([8694691](https://github.com/f-eld-ch/sitrep/commit/869469157b8f67ce797d6accff51df33a58bed6d))
- *(deps)* Update fontawesome to 7.0.1 ([#1000](https://github.com/f-eld-ch/sitrep/issues/1000)) - ([d789f97](https://github.com/f-eld-ch/sitrep/commit/d789f97b952978e00b4b04a02b2fb713e7475bfa))
- *(deps)* Bump github/codeql-action from 3.29.11 to 3.30.0 ([#997](https://github.com/f-eld-ch/sitrep/issues/997)) - ([7f0bac6](https://github.com/f-eld-ch/sitrep/commit/7f0bac6b23998d5b5a2c7bc6187e780b873a2e61))
- *(deps)* Bump @watergis/maplibre-gl-export in /ui ([#981](https://github.com/f-eld-ch/sitrep/issues/981)) - ([90750fd](https://github.com/f-eld-ch/sitrep/commit/90750fd160b27029a3e1850caf98806d612ab621))
- *(deps)* Bump the otel group across 1 directory with 4 updates ([#995](https://github.com/f-eld-ch/sitrep/issues/995)) - ([6d10ced](https://github.com/f-eld-ch/sitrep/commit/6d10ced1494e532da27d42bd70e01a0d77eba962))
- *(deps)* Bump dayjs from 1.11.15 to 1.11.18 in /ui ([#992](https://github.com/f-eld-ch/sitrep/issues/992)) - ([6014cde](https://github.com/f-eld-ch/sitrep/commit/6014cde9384b59f33a8edfdd00fbadcb3a6b8271))
- *(deps)* Bump @fortawesome/react-fontawesome ([#993](https://github.com/f-eld-ch/sitrep/issues/993)) - ([e00e29f](https://github.com/f-eld-ch/sitrep/commit/e00e29f6396584f0496f5f0d867ca321286d2d38))
- *(deps)* Bump go.opentelemetry.io/otel from 1.37.0 to 1.38.0 ([#988](https://github.com/f-eld-ch/sitrep/issues/988)) - ([81d7162](https://github.com/f-eld-ch/sitrep/commit/81d71623e05f31b03a9e8068341b0dc9d24f5d87))
- *(deps)* Bump react-i18next from 15.7.2 to 15.7.3 in /ui ([#977](https://github.com/f-eld-ch/sitrep/issues/977)) - ([881f88a](https://github.com/f-eld-ch/sitrep/commit/881f88aa65bdd9bc2adf1cb1f8abfae0e27d7e8f))
- *(deps)* Bump dayjs from 1.11.14 to 1.11.15 in /ui ([#976](https://github.com/f-eld-ch/sitrep/issues/976)) - ([64f4449](https://github.com/f-eld-ch/sitrep/commit/64f444909af2de5c6ccbf91c1854c346d2833f4e))
- *(deps)* Bump @fortawesome/react-fontawesome from 3.0.0 to 3.0.1 in /ui in the fontawesome group ([#974](https://github.com/f-eld-ch/sitrep/issues/974)) - ([6a15786](https://github.com/f-eld-ch/sitrep/commit/6a15786b385a47cde83c9baf816a04cd1b05f56b))
- *(deps)* Bump dayjs from 1.11.13 to 1.11.14 in /ui ([#972](https://github.com/f-eld-ch/sitrep/issues/972)) - ([1ab463a](https://github.com/f-eld-ch/sitrep/commit/1ab463a697aed1d2da540bd1c2aaac15dd26a6a6))
- *(deps)* Bump actions/dependency-review-action from 4.7.2 to 4.7.3 ([#970](https://github.com/f-eld-ch/sitrep/issues/970)) - ([9ca0d9a](https://github.com/f-eld-ch/sitrep/commit/9ca0d9adb429b62f134c7c95335201607dfc19ae))


## [25.8.3](https://github.com/f-eld-ch/sitrep/compare/v25.8.2..v25.8.3) - 2025-08-26

### ⛰️  Features

- *(server)* Add enduser information to traces ([#969](https://github.com/f-eld-ch/sitrep/issues/969)) - ([cec50da](https://github.com/f-eld-ch/sitrep/commit/cec50da5a07bdf5d5eefce6ac3b4dcd001bceec6))

### ⚙️  Other

- *(deps)* Bump react-i18next from 15.7.1 to 15.7.2 in /ui ([#964](https://github.com/f-eld-ch/sitrep/issues/964)) - ([46c6d30](https://github.com/f-eld-ch/sitrep/commit/46c6d30b606a8960c0fed778bfbfbdff800becd6))
- *(deps)* Bump maplibre-gl from 5.6.2 to 5.7.0 in /ui ([#968](https://github.com/f-eld-ch/sitrep/issues/968)) - ([c32b880](https://github.com/f-eld-ch/sitrep/commit/c32b880fc76d858d514cd999445c60f4fd1d65c1))
- *(deps)* Bump i18next from 25.4.0 to 25.4.2 in /ui ([#967](https://github.com/f-eld-ch/sitrep/issues/967)) - ([9c99e14](https://github.com/f-eld-ch/sitrep/commit/9c99e14200155060299d01b0d2e435e202f47d19))


## [25.8.2](https://github.com/f-eld-ch/sitrep/compare/v25.8.1..v25.8.2) - 2025-08-26

### 🐛 Bug Fixes

- *(map)* Make sure map style files are properly prefixed - ([7a29692](https://github.com/f-eld-ch/sitrep/commit/7a2969293c11640153d981a9fe81b4e14d2bd244))


## [25.8.1](https://github.com/f-eld-ch/sitrep/compare/v25.8.0..v25.8.1) - 2025-08-26

### ⛰️  Features

- *(backend)* Add health check routes ([#960](https://github.com/f-eld-ch/sitrep/issues/960)) - ([bc09ece](https://github.com/f-eld-ch/sitrep/commit/bc09ece32d63df7b3135ce4a25877c3bdfd45516))
- *(backend)* Minimal go backend to replace oauth2_proxy ([#943](https://github.com/f-eld-ch/sitrep/issues/943)) - ([fc4b631](https://github.com/f-eld-ch/sitrep/commit/fc4b63105e44dd1b53495f3e0fae3d023ad122b9))

### ⚙️  Other

- *(deps)* Bump @fortawesome/react-fontawesome from 0.2.5 to 3.0.0 in /ui in the fontawesome group ([#961](https://github.com/f-eld-ch/sitrep/issues/961)) - ([23f5557](https://github.com/f-eld-ch/sitrep/commit/23f5557930606542b747ad790325bec37d6d31b8))
- *(deps)* Bump react-router from 7.8.1 to 7.8.2 in /ui ([#963](https://github.com/f-eld-ch/sitrep/issues/963)) - ([c42701a](https://github.com/f-eld-ch/sitrep/commit/c42701a1ab8fbba43cf8da960069514c670a8c56))
- *(deps)* Bump undici from 7.14.0 to 7.15.0 in /ui ([#962](https://github.com/f-eld-ch/sitrep/issues/962)) - ([e3f926d](https://github.com/f-eld-ch/sitrep/commit/e3f926dd86da2e7c5a592eb0719657e8baeb758d))
- *(deps)* Bump github/codeql-action from 3.29.10 to 3.29.11 ([#957](https://github.com/f-eld-ch/sitrep/issues/957)) - ([eda77cd](https://github.com/f-eld-ch/sitrep/commit/eda77cd6dc241878219749a89e618669cfbad600))
- *(deps)* Bump react-i18next from 15.6.1 to 15.7.0 in /ui ([#955](https://github.com/f-eld-ch/sitrep/issues/955)) - ([fa58e3f](https://github.com/f-eld-ch/sitrep/commit/fa58e3f17d7411c32f062ccf6f4e90dff0d0ca78))
- *(deps)* Bump i18next from 25.3.6 to 25.4.0 in /ui ([#954](https://github.com/f-eld-ch/sitrep/issues/954)) - ([d88686a](https://github.com/f-eld-ch/sitrep/commit/d88686a2ba8dcce136921f37f0b711aaf20dfddd))
- *(deps)* Bump @fortawesome/react-fontawesome ([#953](https://github.com/f-eld-ch/sitrep/issues/953)) - ([81811e8](https://github.com/f-eld-ch/sitrep/commit/81811e8b22ace071382b15ca13833d0fb3f22302))
- *(deps)* Bump undici from 7.13.0 to 7.14.0 in /ui ([#946](https://github.com/f-eld-ch/sitrep/issues/946)) - ([c5a481f](https://github.com/f-eld-ch/sitrep/commit/c5a481f0b2963db312bd3ae5a5e4dee73c34093a))
- *(deps)* Bump @openfeature/react-sdk from 1.0.0 to 1.0.1 in /ui ([#949](https://github.com/f-eld-ch/sitrep/issues/949)) - ([d1d2e48](https://github.com/f-eld-ch/sitrep/commit/d1d2e4846d6c7aefb2e83498eb94d5443e9d34e3))
- *(deps)* Bump react-router from 7.8.0 to 7.8.1 in /ui ([#944](https://github.com/f-eld-ch/sitrep/issues/944)) - ([e3dff8a](https://github.com/f-eld-ch/sitrep/commit/e3dff8a27afbe090ba1e91c58f3ec36b6c28ea08))
- *(deps)* Bump @openfeature/web-sdk from 1.6.0 to 1.6.1 in /ui ([#941](https://github.com/f-eld-ch/sitrep/issues/941)) - ([ea5ed46](https://github.com/f-eld-ch/sitrep/commit/ea5ed461cabadc9708a4606d0727974d512ed31a))
- *(deps)* Bump i18next from 25.3.4 to 25.3.6 in /ui ([#942](https://github.com/f-eld-ch/sitrep/issues/942)) - ([8232b1d](https://github.com/f-eld-ch/sitrep/commit/8232b1daf9e917abc01b28f7370eb868c231d90d))
- *(deps)* Bump flipt-io/setup-action from 0.4.0 to 0.5.0 ([#936](https://github.com/f-eld-ch/sitrep/issues/936)) - ([e24208b](https://github.com/f-eld-ch/sitrep/commit/e24208be5b0aeaafe0cbbd0bccb599511fbb9eae))
- *(deps)* Bump @openfeature/web-sdk from 1.5.0 to 1.6.0 in /ui ([#939](https://github.com/f-eld-ch/sitrep/issues/939)) - ([d770971](https://github.com/f-eld-ch/sitrep/commit/d770971729e6fc2c7ac4026cb47a16823c35228c))
- *(deps)* Bump @openfeature/core from 1.8.1 to 1.9.0 in /ui ([#938](https://github.com/f-eld-ch/sitrep/issues/938)) - ([790f17e](https://github.com/f-eld-ch/sitrep/commit/790f17e2902dec3cedff4c9fd74ffa7a480225ca))
- *(ui)* Improve chunksizes of build assets ([#950](https://github.com/f-eld-ch/sitrep/issues/950)) - ([a9e0708](https://github.com/f-eld-ch/sitrep/commit/a9e07086b3425810958151f998f5953df1c6f637))


## [25.8.0](https://github.com/f-eld-ch/sitrep/compare/v25.7.0..v25.8.0) - 2025-08-12

### 🐛 Bug Fixes

- *(ui)* Downgrade openfeature/flipt-web-provider to 0.1.2 ([#932](https://github.com/f-eld-ch/sitrep/issues/932)) - ([16d7ee1](https://github.com/f-eld-ch/sitrep/commit/16d7ee1e4ad98cd4368673b7df44839f05553ddd))
- *(ui)* Fix wrong translation for Incident List - ([37891b3](https://github.com/f-eld-ch/sitrep/commit/37891b328c9d4871b877e9580387b73f6f588946))

### ⚙️  Other

- *(deps)* Bump i18next from 25.3.2 to 25.3.4 in /ui ([#930](https://github.com/f-eld-ch/sitrep/issues/930)) - ([497f339](https://github.com/f-eld-ch/sitrep/commit/497f3391b8807decf82cd62bd318dc0cf6da5ac7))
- *(deps)* Bump oauth2-proxy/oauth2-proxy from v7.10.0 to v7.11.0 ([#928](https://github.com/f-eld-ch/sitrep/issues/928)) - ([c589ce9](https://github.com/f-eld-ch/sitrep/commit/c589ce974a61ebe059ce7a82b089eb35114f1b09))
- *(deps)* Bump github/codeql-action from 3.29.7 to 3.29.8 ([#923](https://github.com/f-eld-ch/sitrep/issues/923)) - ([658eda9](https://github.com/f-eld-ch/sitrep/commit/658eda93e1fa2d6d40be9b100d19250818d6ebe1))
- *(deps)* Bump react-router from 7.7.1 to 7.8.0 in /ui ([#921](https://github.com/f-eld-ch/sitrep/issues/921)) - ([98419f7](https://github.com/f-eld-ch/sitrep/commit/98419f7768f36bea2cdfed29694f9dfe70facbc3))
- *(deps)* Bump maplibre-gl from 5.6.1 to 5.6.2 in /ui ([#918](https://github.com/f-eld-ch/sitrep/issues/918)) - ([d718b85](https://github.com/f-eld-ch/sitrep/commit/d718b85a25ba92a23d49b09c8514ecc6ccfa915d))
- *(deps)* Bump docker/login-action from 3.4.0 to 3.5.0 ([#916](https://github.com/f-eld-ch/sitrep/issues/916)) - ([0679c30](https://github.com/f-eld-ch/sitrep/commit/0679c307a9f9a502d46b3c017dfe93adeaf8292c))
- *(deps)* Bump docker/metadata-action from 5.7.0 to 5.8.0 ([#915](https://github.com/f-eld-ch/sitrep/issues/915)) - ([c7ca858](https://github.com/f-eld-ch/sitrep/commit/c7ca858daddcab56106c7f18d01faba203980051))
- *(deps)* Bump web-vitals from 5.0.3 to 5.1.0 in /ui ([#913](https://github.com/f-eld-ch/sitrep/issues/913)) - ([c26e121](https://github.com/f-eld-ch/sitrep/commit/c26e121619d5336add2a4561c47021e3ba580e4a))
- *(deps)* Bump @apollo/client from 3.13.8 to 3.13.9 in /ui ([#908](https://github.com/f-eld-ch/sitrep/issues/908)) - ([f71252d](https://github.com/f-eld-ch/sitrep/commit/f71252dfff4f540375afa75675a33575f56702b7))
- *(deps)* Bump undici from 7.12.0 to 7.13.0 in /ui ([#912](https://github.com/f-eld-ch/sitrep/issues/912)) - ([e4baa7b](https://github.com/f-eld-ch/sitrep/commit/e4baa7b1f9eabf5d240a7d14a028622d4668b664))
- *(deps)* Bump github/codeql-action from 3.29.4 to 3.29.5 ([#911](https://github.com/f-eld-ch/sitrep/issues/911)) - ([fb6d866](https://github.com/f-eld-ch/sitrep/commit/fb6d866e957377dfe8c76aedf0d9b875477e4023))
- *(deps)* Bump orhun/git-cliff-action from 4.4.2 to 4.5.1 ([#906](https://github.com/f-eld-ch/sitrep/issues/906)) - ([33f0cad](https://github.com/f-eld-ch/sitrep/commit/33f0cad799870870a9ac0445c43c19f47dbcaac2))
- *(deps)* Bump github/codeql-action from 3.29.2 to 3.29.4 ([#903](https://github.com/f-eld-ch/sitrep/issues/903)) - ([536a0b3](https://github.com/f-eld-ch/sitrep/commit/536a0b3ed25ed16874abdf404b4473fb12af0a2f))
- *(deps)* Bump the fontawesome group across 1 directory with 5 updates ([#902](https://github.com/f-eld-ch/sitrep/issues/902)) - ([c5b0630](https://github.com/f-eld-ch/sitrep/commit/c5b0630fef64dd1b29caf9adfc883b7983197141))
- *(deps)* Bump react-i18next from 15.6.0 to 15.6.1 in /ui ([#900](https://github.com/f-eld-ch/sitrep/issues/900)) - ([b3ed236](https://github.com/f-eld-ch/sitrep/commit/b3ed236bf4e00c4fd89f332c8ef09460fc9991b9))
- *(deps)* Bump oauth2-proxy/oauth2-proxy from v7.9.0 to v7.10.0 ([#897](https://github.com/f-eld-ch/sitrep/issues/897)) - ([43ade70](https://github.com/f-eld-ch/sitrep/commit/43ade705589ee7cb9244ad5579747e6985bb1cec))
- *(deps)* Bump undici from 7.11.0 to 7.12.0 in /ui ([#895](https://github.com/f-eld-ch/sitrep/issues/895)) - ([802a81c](https://github.com/f-eld-ch/sitrep/commit/802a81c5458e6d671b224023e0c5f2aaf3f68257))
- *(deps)* Bump html-react-parser from 5.2.5 to 5.2.6 in /ui ([#894](https://github.com/f-eld-ch/sitrep/issues/894)) - ([4534d7c](https://github.com/f-eld-ch/sitrep/commit/4534d7c3d95a6bbc5da10cf4de03f32b9ccc9a9e))
- *(deps)* Bump react-router from 7.6.3 to 7.7.1 in /ui ([#904](https://github.com/f-eld-ch/sitrep/issues/904)) - ([a3727d5](https://github.com/f-eld-ch/sitrep/commit/a3727d59a4535469049d90abffe0181bab271c0a))


## [25.7.0](https://github.com/f-eld-ch/sitrep/compare/v25.5.3..v25.7.0) - 2025-07-16

### ⚙️  Other

- *(deps)* Upgrade hasura to v2.48.1 ([#891](https://github.com/f-eld-ch/sitrep/issues/891)) - ([ddf29a6](https://github.com/f-eld-ch/sitrep/commit/ddf29a6d5f6cedae45cc2b33cc4ca236105305eb))
- *(deps)* Bump i18next from 25.3.1 to 25.3.2 in /ui ([#888](https://github.com/f-eld-ch/sitrep/issues/888)) - ([fa98bb9](https://github.com/f-eld-ch/sitrep/commit/fa98bb919fa0d50e33b2b293a04bb52241b89338))
- *(deps)* Bump i18next from 25.3.0 to 25.3.1 in /ui ([#884](https://github.com/f-eld-ch/sitrep/issues/884)) - ([4fd062d](https://github.com/f-eld-ch/sitrep/commit/4fd062da8bdeb84a2e1d1664f153fc2c3c1d76d4))
- *(deps)* Bump ossf/scorecard-action from 2.4.1 to 2.4.2 ([#882](https://github.com/f-eld-ch/sitrep/issues/882)) - ([a001005](https://github.com/f-eld-ch/sitrep/commit/a001005569c1dfed93ea7f96fcb5fc33714f7242))
- *(deps)* Bump actions/upload-artifact from 4.6.1 to 4.6.2 ([#883](https://github.com/f-eld-ch/sitrep/issues/883)) - ([3455da3](https://github.com/f-eld-ch/sitrep/commit/3455da35bc9237226894e0afacf5b136b0e2a4cc))
- *(deps)* Bump react-i18next from 15.5.3 to 15.6.0 in /ui ([#876](https://github.com/f-eld-ch/sitrep/issues/876)) - ([6d0b2b1](https://github.com/f-eld-ch/sitrep/commit/6d0b2b111a7ce71ac59654d5bb76d26373357236))
- *(deps)* Bump maplibre-gl from 5.6.0 to 5.6.1 in /ui ([#874](https://github.com/f-eld-ch/sitrep/issues/874)) - ([17c6f92](https://github.com/f-eld-ch/sitrep/commit/17c6f92cc6635fbf1042d59a5aabf19253cd520e))
- *(deps)* Bump i18next from 25.2.1 to 25.3.0 in /ui ([#870](https://github.com/f-eld-ch/sitrep/issues/870)) - ([9867a56](https://github.com/f-eld-ch/sitrep/commit/9867a56f4e774c4292287bb67c570faedd917fa9))
- *(deps)* Bump react-to-print from 3.1.0 to 3.1.1 in /ui ([#871](https://github.com/f-eld-ch/sitrep/issues/871)) - ([597b315](https://github.com/f-eld-ch/sitrep/commit/597b3154032d5407228359b1ed9d3f0e90f9d2e4))
- *(deps)* Bump @openfeature/core from 1.8.0 to 1.8.1 in /ui ([#866](https://github.com/f-eld-ch/sitrep/issues/866)) - ([fbeacad](https://github.com/f-eld-ch/sitrep/commit/fbeacadf5abe0016f7c2b6dfa04e2d343d430d8a))
- *(deps)* Bump react-router from 7.6.2 to 7.6.3 in /ui ([#867](https://github.com/f-eld-ch/sitrep/issues/867)) - ([112397e](https://github.com/f-eld-ch/sitrep/commit/112397ece4e7b2affa58a3b4b836594243133e3b))
- *(deps)* Bump undici from 7.10.0 to 7.11.0 in /ui ([#868](https://github.com/f-eld-ch/sitrep/issues/868)) - ([d3aa2b1](https://github.com/f-eld-ch/sitrep/commit/d3aa2b15ae3b1ae7746176a309e1563e750eb56a))
- *(deps)* Bump @flipt-io/flipt-client-js from 0.1.0 to 0.2.0 in /ui ([#861](https://github.com/f-eld-ch/sitrep/issues/861)) - ([8602681](https://github.com/f-eld-ch/sitrep/commit/8602681b40e7e5eabb8e0c4d09ac47f9a2cae9f4))
- *(deps)* Bump ol from 10.6.0 to 10.6.1 in /ui ([#859](https://github.com/f-eld-ch/sitrep/issues/859)) - ([8dbee95](https://github.com/f-eld-ch/sitrep/commit/8dbee95a1ff2be793f7c317c9ea5ae03facf799f))
- *(deps)* Bump ol from 10.5.0 to 10.6.0 in /ui ([#851](https://github.com/f-eld-ch/sitrep/issues/851)) - ([dcab81b](https://github.com/f-eld-ch/sitrep/commit/dcab81b9127a4eb98700322cbcc7882d200e07f0))
- *(deps)* Bump @openfeature/flipt-web-provider in /ui ([#837](https://github.com/f-eld-ch/sitrep/issues/837)) - ([f4d42ff](https://github.com/f-eld-ch/sitrep/commit/f4d42ff17e03df26b05c2ace495d8d143b651a46))
- *(deps)* Bump brace-expansion ([#846](https://github.com/f-eld-ch/sitrep/issues/846)) - ([488f0ae](https://github.com/f-eld-ch/sitrep/commit/488f0ae279ed3bb1f8a98c9a9a0512d38d92c01a))
- *(deps)* Bump web-vitals from 5.0.2 to 5.0.3 in /ui ([#845](https://github.com/f-eld-ch/sitrep/issues/845)) - ([e25b9a4](https://github.com/f-eld-ch/sitrep/commit/e25b9a417788240a6009dc62efe5934aa446f4ca))
- *(deps)* Bump i18next-browser-languagedetector in /ui ([#842](https://github.com/f-eld-ch/sitrep/issues/842)) - ([ff6db6b](https://github.com/f-eld-ch/sitrep/commit/ff6db6bebaa3aa58e9b75f5cce91695defb354b1))
- *(deps)* Bump react-i18next from 15.5.2 to 15.5.3 in /ui ([#849](https://github.com/f-eld-ch/sitrep/issues/849)) - ([59a1ec2](https://github.com/f-eld-ch/sitrep/commit/59a1ec21bbdacb2cd9e1de68f97e9fb51c629297))
- *(deps)* Bump @flipt-io/flipt-client-js from 0.0.6 to 0.1.0 in /ui ([#838](https://github.com/f-eld-ch/sitrep/issues/838)) - ([afdf678](https://github.com/f-eld-ch/sitrep/commit/afdf6785dcbd2e7c623cddf19845aede8ada4a4d))
- *(deps)* Bump flipt-io/setup-action from 0.3.1 to 0.4.0 ([#840](https://github.com/f-eld-ch/sitrep/issues/840)) - ([ed28f0f](https://github.com/f-eld-ch/sitrep/commit/ed28f0fc0f12ea094294f6dbbfa04c503ca8398e))
- *(deps)* Bump react-router from 7.6.1 to 7.6.2 in /ui ([#835](https://github.com/f-eld-ch/sitrep/issues/835)) - ([9bfab83](https://github.com/f-eld-ch/sitrep/commit/9bfab834360314b4a793c89dec8bf4b2ef06c318))
- *(deps)* Bump maplibre-gl from 5.5.0 to 5.6.0 in /ui ([#834](https://github.com/f-eld-ch/sitrep/issues/834)) - ([3d495af](https://github.com/f-eld-ch/sitrep/commit/3d495af4cc177617a1541214d8007744a0b5bf9f))
- *(deps)* Bump @openfeature/flipt-web-provider in /ui ([#833](https://github.com/f-eld-ch/sitrep/issues/833)) - ([3da6215](https://github.com/f-eld-ch/sitrep/commit/3da621508ac52ea99fe30eebe769d881adb17d9a))
- *(deps)* Bump web-vitals from 5.0.1 to 5.0.2 in /ui ([#830](https://github.com/f-eld-ch/sitrep/issues/830)) - ([2542089](https://github.com/f-eld-ch/sitrep/commit/2542089de610675e675c8c4f564475bf8e4e99df))

## New Contributors ❤️

* @step-security-bot made their first contribution in [#878](https://github.com/f-eld-ch/sitrep/pull/878)

## [25.5.3](https://github.com/f-eld-ch/sitrep/compare/v25.5.2..v25.5.3) - 2025-05-28

### 🐛 Bug Fixes

- *(map)* Fix adding customServers - ([d589364](https://github.com/f-eld-ch/sitrep/commit/d58936422914d34b9293b7743dafb7f1c829c4f1))


## [25.5.2](https://github.com/f-eld-ch/sitrep/compare/v25.5.1..v25.5.2) - 2025-05-28

### ⛰️  Features

- *(map)* Improve WMS layer detection and custom server handling ([#828](https://github.com/f-eld-ch/sitrep/issues/828)) - ([9b83119](https://github.com/f-eld-ch/sitrep/commit/9b831199d0374b11e2ac5a517777fba504892081))
- *(map)* Persist WMS layer state locally in localStorage ([#823](https://github.com/f-eld-ch/sitrep/issues/823)) - ([888b0ef](https://github.com/f-eld-ch/sitrep/commit/888b0ef3f6be15f11d51389d29f5a86bb84ff9b0))

### ⚙️  Other

- *(cicd)* Adjust github action permissions ([#824](https://github.com/f-eld-ch/sitrep/issues/824)) - ([f30dc68](https://github.com/f-eld-ch/sitrep/commit/f30dc68f7a8edab133b3e8ea38dac9ece27b226a))
- *(deps)* Bump i18next from 25.2.0 to 25.2.1 in /ui ([#827](https://github.com/f-eld-ch/sitrep/issues/827)) - ([fa21730](https://github.com/f-eld-ch/sitrep/commit/fa217301f23f00ae53fde2fd20a03769bcf85eec))
- *(deps)* Bump react-router from 7.6.0 to 7.6.1 in /ui ([#826](https://github.com/f-eld-ch/sitrep/issues/826)) - ([a5c0b16](https://github.com/f-eld-ch/sitrep/commit/a5c0b16e802c2df4950f64dd8a81c389025821a3))


## [25.5.1](https://github.com/f-eld-ch/sitrep/compare/v25.5.0..v25.5.1) - 2025-05-24

### ⚙️  Other

- *(deps)* Bump react-i18next from 15.5.1 to 15.5.2 in /ui ([#821](https://github.com/f-eld-ch/sitrep/issues/821)) - ([94f3e04](https://github.com/f-eld-ch/sitrep/commit/94f3e04b1eef520a4321dcb2ef92c524b76b7130))
- *(deps)* Bump undici from 7.9.0 to 7.10.0 in /ui ([#820](https://github.com/f-eld-ch/sitrep/issues/820)) - ([6181d5e](https://github.com/f-eld-ch/sitrep/commit/6181d5ea645c3ac446385e74b82990d3a20c930d))
- *(deps)* Bump @flipt-io/flipt-client-js from 0.0.4 to 0.0.5 in /ui ([#817](https://github.com/f-eld-ch/sitrep/issues/817)) - ([0d53ee3](https://github.com/f-eld-ch/sitrep/commit/0d53ee359013939c3028c6a389a1441aa4328f98))
- *(deps)* Bump i18next from 25.1.3 to 25.2.0 in /ui ([#818](https://github.com/f-eld-ch/sitrep/issues/818)) - ([8d9e410](https://github.com/f-eld-ch/sitrep/commit/8d9e410fc73edac34d73218ccd9ff2a47b344d6f))
- *(deps)* Bump i18next from 25.1.2 to 25.1.3 in /ui ([#814](https://github.com/f-eld-ch/sitrep/issues/814)) - ([6b96663](https://github.com/f-eld-ch/sitrep/commit/6b966631db3fb18b1735205807d8bc785bbae4b6))
- *(deps)* Bump web-vitals from 4.2.4 to 5.0.1 in /ui ([#812](https://github.com/f-eld-ch/sitrep/issues/812)) - ([4dc6fe5](https://github.com/f-eld-ch/sitrep/commit/4dc6fe53ad9060aee32d7018c72a4eb629076e08))
- *(deps)* Bump undici from 7.8.0 to 7.9.0 in /ui ([#808](https://github.com/f-eld-ch/sitrep/issues/808)) - ([f5ca37b](https://github.com/f-eld-ch/sitrep/commit/f5ca37b9045eeb493cdf494bf264ed336edf7b78))
- *(deps)* Bump html-react-parser from 5.2.3 to 5.2.5 in /ui ([#811](https://github.com/f-eld-ch/sitrep/issues/811)) - ([3c45d28](https://github.com/f-eld-ch/sitrep/commit/3c45d2822cf6cec735c20cba604d71c485705069))
- *(deps)* Bump i18next from 25.1.1 to 25.1.2 in /ui ([#806](https://github.com/f-eld-ch/sitrep/issues/806)) - ([16e42b4](https://github.com/f-eld-ch/sitrep/commit/16e42b4c20855452e7d12293c743247dff80d854))
- *(deps)* Bump react-router from 7.5.3 to 7.6.0 in /ui ([#805](https://github.com/f-eld-ch/sitrep/issues/805)) - ([7babb91](https://github.com/f-eld-ch/sitrep/commit/7babb9169f4c408aebfa7a14a727793786f7634d))
- *(deps)* Bump maplibre-gl from 5.4.0 to 5.5.0 in /ui ([#801](https://github.com/f-eld-ch/sitrep/issues/801)) - ([2dd420b](https://github.com/f-eld-ch/sitrep/commit/2dd420b8393935217247b3571126e4600683ec4e))
- *(deps)* Bump i18next from 25.0.2 to 25.1.1 in /ui ([#800](https://github.com/f-eld-ch/sitrep/issues/800)) - ([6f61022](https://github.com/f-eld-ch/sitrep/commit/6f61022dc35bf6cd45ba36a2bedf7c5f232ae5a9))


## [25.5.0](https://github.com/f-eld-ch/sitrep/compare/v25.4.0..v25.5.0) - 2025-05-04

### ⚙️  Other

- *(deps)* Bump i18next-browser-languagedetector in /ui ([#797](https://github.com/f-eld-ch/sitrep/issues/797)) - ([5b7eef1](https://github.com/f-eld-ch/sitrep/commit/5b7eef1165309a09fe1bf5f5d98bb33200425097))
- *(deps)* Bump @flipt-io/flipt-client-js from 0.0.3 to 0.0.4 in /ui ([#798](https://github.com/f-eld-ch/sitrep/issues/798)) - ([f9bab85](https://github.com/f-eld-ch/sitrep/commit/f9bab8562b5bc6295a74e558d6f533fd9b34989d))
- *(deps)* Bump i18next from 25.0.1 to 25.0.2 in /ui ([#791](https://github.com/f-eld-ch/sitrep/issues/791)) - ([38dd51c](https://github.com/f-eld-ch/sitrep/commit/38dd51cb4cbb89bf4a9d512c20b2f78a6c567305))
- *(deps)* Bump graphql from 16.10.0 to 16.11.0 in /ui ([#792](https://github.com/f-eld-ch/sitrep/issues/792)) - ([07cb2b2](https://github.com/f-eld-ch/sitrep/commit/07cb2b2a8f8e34f5ee7f208424ee66a16645a3ad))
- *(deps)* Bump react-to-print from 3.0.6 to 3.1.0 in /ui ([#793](https://github.com/f-eld-ch/sitrep/issues/793)) - ([5813da1](https://github.com/f-eld-ch/sitrep/commit/5813da1f85ed59354836df7b980069e2428971b3))
- *(deps)* Bump react-router from 7.5.2 to 7.5.3 in /ui ([#794](https://github.com/f-eld-ch/sitrep/issues/794)) - ([3b3adf6](https://github.com/f-eld-ch/sitrep/commit/3b3adf6bd09d9b83819ab40d36b248e578610fd0))
- *(deps)* Bump oauth2-proxy/oauth2-proxy from v7.8.2 to v7.9.0 ([#790](https://github.com/f-eld-ch/sitrep/issues/790)) - ([b28795d](https://github.com/f-eld-ch/sitrep/commit/b28795d87cab184749cb86d867e70f20055cb823))


## [25.4.0](https://github.com/f-eld-ch/sitrep/compare/v25.3.4..v25.4.0) - 2025-04-26

### ⚙️  Other

- *(dependabot)* Update reviewer for update PRs - ([42b4361](https://github.com/f-eld-ch/sitrep/commit/42b4361325bc56a34bc702441b295f91a9bc345c))
- *(deps)* Bump react-router from 7.5.1 to 7.5.2 in /ui ([#788](https://github.com/f-eld-ch/sitrep/issues/788)) - ([1e6118f](https://github.com/f-eld-ch/sitrep/commit/1e6118f91b0660c6de31667eee99191c9e7f34b1))
- *(deps)* Bump react-i18next from 15.4.1 to 15.5.1 in /ui ([#786](https://github.com/f-eld-ch/sitrep/issues/786)) - ([8e8eb63](https://github.com/f-eld-ch/sitrep/commit/8e8eb63992b5cfabbe865dc4d687cb201c1be998))
- *(deps)* Bump @flipt-io/flipt-client-js from 0.0.2 to 0.0.3 in /ui ([#785](https://github.com/f-eld-ch/sitrep/issues/785)) - ([fe2e410](https://github.com/f-eld-ch/sitrep/commit/fe2e41085a62cd2822d88af7e1a9c8d35dcec9f2))
- *(deps)* Bump @openfeature/flipt-web-provider in /ui ([#761](https://github.com/f-eld-ch/sitrep/issues/761)) - ([fc189c9](https://github.com/f-eld-ch/sitrep/commit/fc189c9b183347f4a144b53a98a75aa844bd65f2))
- *(deps)* Bump bulma from 1.0.3 to 1.0.4 in /ui ([#780](https://github.com/f-eld-ch/sitrep/issues/780)) - ([a571060](https://github.com/f-eld-ch/sitrep/commit/a57106077a3768d2c56a67f59ec02e33b2ff34ec))
- *(deps)* Bump maplibre-gl from 5.3.1 to 5.4.0 in /ui ([#779](https://github.com/f-eld-ch/sitrep/issues/779)) - ([f05fbc8](https://github.com/f-eld-ch/sitrep/commit/f05fbc842e9d6021e597db6e50d453a633a69f55))
- *(deps)* Bump i18next from 24.2.3 to 25.0.1 in /ui ([#781](https://github.com/f-eld-ch/sitrep/issues/781)) - ([8d7dcf3](https://github.com/f-eld-ch/sitrep/commit/8d7dcf39b97c5f6b9a61423fb2ce5d72d4d329a4))
- *(deps)* Bump maplibre-gl from 5.3.0 to 5.3.1 in /ui ([#771](https://github.com/f-eld-ch/sitrep/issues/771)) - ([ea91dd3](https://github.com/f-eld-ch/sitrep/commit/ea91dd39c83081a40b724b62e8299cf269b13fee))
- *(deps)* Bump react-map-gl from 8.0.3 to 8.0.4 in /ui ([#773](https://github.com/f-eld-ch/sitrep/issues/773)) - ([fc7a772](https://github.com/f-eld-ch/sitrep/commit/fc7a772d62f7342ec3d4eae0ad3b4c9192de9cc5))
- *(deps)* Bump react-router from 7.5.0 to 7.5.1 in /ui ([#775](https://github.com/f-eld-ch/sitrep/issues/775)) - ([908b6f6](https://github.com/f-eld-ch/sitrep/commit/908b6f68972ac16f96d4b9cb4d111e0f92fcc107))
- *(deps)* Bump @apollo/client from 3.13.7 to 3.13.8 in /ui ([#776](https://github.com/f-eld-ch/sitrep/issues/776)) - ([dc965d9](https://github.com/f-eld-ch/sitrep/commit/dc965d9bc7eea02105ca8b8eae57db18ff452376))
- *(deps)* Bump i18next-browser-languagedetector in /ui ([#777](https://github.com/f-eld-ch/sitrep/issues/777)) - ([09b8b62](https://github.com/f-eld-ch/sitrep/commit/09b8b62f5ee8de0c5ddda6980608f63a30f0712f))
- *(deps)* Bump @openfeature/react-sdk from 0.4.11 to 1.0.0 in /ui ([#769](https://github.com/f-eld-ch/sitrep/issues/769)) - ([7f8e417](https://github.com/f-eld-ch/sitrep/commit/7f8e417168237122ed897c6e9720d1c7b187132d))
- *(deps)* Bump @openfeature/web-sdk from 1.4.1 to 1.5.0 in /ui ([#768](https://github.com/f-eld-ch/sitrep/issues/768)) - ([705740f](https://github.com/f-eld-ch/sitrep/commit/705740f793907dc69d6b99df606fe07a3f57f341))
- *(deps)* Bump @apollo/client from 3.13.6 to 3.13.7 in /ui ([#762](https://github.com/f-eld-ch/sitrep/issues/762)) - ([49b03f9](https://github.com/f-eld-ch/sitrep/commit/49b03f98f251e79f8223eff2260a98a6662f10dc))
- *(deps)* Bump react-to-print from 3.0.5 to 3.0.6 in /ui ([#759](https://github.com/f-eld-ch/sitrep/issues/759)) - ([94e1289](https://github.com/f-eld-ch/sitrep/commit/94e12893270cb2aa98661bd04cc5f4c6d13da091))
- *(deps)* Bump @openfeature/core from 1.7.2 to 1.8.0 in /ui ([#764](https://github.com/f-eld-ch/sitrep/issues/764)) - ([c8fd513](https://github.com/f-eld-ch/sitrep/commit/c8fd513e9dfdaec849a5ea8e3cfa4fd629acf76b))
- *(deps)* Bump react-map-gl from 8.0.2 to 8.0.3 in /ui ([#760](https://github.com/f-eld-ch/sitrep/issues/760)) - ([378fa70](https://github.com/f-eld-ch/sitrep/commit/378fa70c3b613ffda5ad9ebff6f607df51a84732))
- *(deps)* Bump react-router from 7.4.1 to 7.5.0 in /ui ([#757](https://github.com/f-eld-ch/sitrep/issues/757)) - ([0b5e09e](https://github.com/f-eld-ch/sitrep/commit/0b5e09eb5dbd638772e16f1517e2b7f3ba153a28))
- *(deps)* Bump @apollo/client from 3.13.5 to 3.13.6 in /ui ([#756](https://github.com/f-eld-ch/sitrep/issues/756)) - ([f54a9b5](https://github.com/f-eld-ch/sitrep/commit/f54a9b53af3bc7c6b09fb59e8d3791dd5c7b77e2))
- *(deps)* Bump actions/create-github-app-token from 1 to 2 ([#752](https://github.com/f-eld-ch/sitrep/issues/752)) - ([3717c8c](https://github.com/f-eld-ch/sitrep/commit/3717c8c7e9dccd4d5ad41a500be4d0716d7e4018))
- *(deps)* Bump html-react-parser from 5.2.2 to 5.2.3 in /ui ([#751](https://github.com/f-eld-ch/sitrep/issues/751)) - ([b11e3e5](https://github.com/f-eld-ch/sitrep/commit/b11e3e5278e4686e4f5dfd96e83a0a8c2135cab4))
- *(deps)* Bump oauth2-proxy/oauth2-proxy from v7.8.1 to v7.8.2 ([#743](https://github.com/f-eld-ch/sitrep/issues/743)) - ([ee66dbb](https://github.com/f-eld-ch/sitrep/commit/ee66dbb83ca6b6abd1b76d99c7b5451f2cce386e))
- *(deps)* Bump react-router from 7.4.0 to 7.4.1 in /ui ([#748](https://github.com/f-eld-ch/sitrep/issues/748)) - ([aace17b](https://github.com/f-eld-ch/sitrep/commit/aace17bd0a433313cf29392ab7e4f3f5ea304a29))
- *(deps)* Bump ol from 10.4.0 to 10.5.0 in /ui ([#746](https://github.com/f-eld-ch/sitrep/issues/746)) - ([ffe7243](https://github.com/f-eld-ch/sitrep/commit/ffe7243426c307f456459c48cef84bd5925916b7))
- *(deps)* Bump react-map-gl from 8.0.1 to 8.0.2 in /ui ([#744](https://github.com/f-eld-ch/sitrep/issues/744)) - ([88fd468](https://github.com/f-eld-ch/sitrep/commit/88fd468fe71d0ea050b02f457117cfc888c1efc3))


## [25.3.4](https://github.com/f-eld-ch/sitrep/compare/v25.3.3..v25.3.4) - 2025-03-28

### ⚙️  Other

- *(cicd)* Optimize CICD pipelines ([#727](https://github.com/f-eld-ch/sitrep/issues/727)) - ([41e71cf](https://github.com/f-eld-ch/sitrep/commit/41e71cf9381035f90b63a3c470a5c864b1474cf4))
- *(deps)* Bump maplibre-gl from 5.2.0 to 5.3.0 in /ui ([#739](https://github.com/f-eld-ch/sitrep/issues/739)) - ([7549d0a](https://github.com/f-eld-ch/sitrep/commit/7549d0ad2c53e27ac00469f0a6e7fcd4e34ca1d7))
- *(deps)* Bump canvg ([#728](https://github.com/f-eld-ch/sitrep/issues/728)) - ([4118420](https://github.com/f-eld-ch/sitrep/commit/411842044f9071707220d4741b7b62f9383b247d))
- *(deps)* Bump react-router from 7.3.0 to 7.4.0 in /ui ([#731](https://github.com/f-eld-ch/sitrep/issues/731)) - ([5b83921](https://github.com/f-eld-ch/sitrep/commit/5b839219c8d5f21460cbe07162a8d1ff489e0dbf))
- *(deps)* Bump @apollo/client from 3.13.4 to 3.13.5 in /ui ([#733](https://github.com/f-eld-ch/sitrep/issues/733)) - ([156ad3a](https://github.com/f-eld-ch/sitrep/commit/156ad3ae07c628b3dd67ad5dfb59d3b8eb8c59a5))
- *(security)* Upgrade jdPDF to v3.0.1 ([#734](https://github.com/f-eld-ch/sitrep/issues/734)) - ([822a5c0](https://github.com/f-eld-ch/sitrep/commit/822a5c043322d8836622e1b866eec44f19ed9373))


## [25.3.3](https://github.com/f-eld-ch/sitrep/compare/v25.3.2..v25.3.3) - 2025-03-14

### ⚙️  Other

- *(deps)* Bump i18next from 24.2.2 to 24.2.3 in /ui ([#726](https://github.com/f-eld-ch/sitrep/issues/726)) - ([5548dd6](https://github.com/f-eld-ch/sitrep/commit/5548dd69e1b586bfec4657ee5ea7d3f6d26767b8))
- *(deps)* Bump @watergis/maplibre-gl-export in /ui ([#722](https://github.com/f-eld-ch/sitrep/issues/722)) - ([5a893ca](https://github.com/f-eld-ch/sitrep/commit/5a893caced8484aa80e996f112bd6583fd2e7c10))
- *(deps)* Bump @babel/runtime ([#724](https://github.com/f-eld-ch/sitrep/issues/724)) - ([b8a8730](https://github.com/f-eld-ch/sitrep/commit/b8a873070f2cd594e74293f20d659454024675ed))
- *(deps)* Bump @apollo/client from 3.13.3 to 3.13.4 in /ui ([#721](https://github.com/f-eld-ch/sitrep/issues/721)) - ([44d8bf0](https://github.com/f-eld-ch/sitrep/commit/44d8bf0de0bba5136c0d4ba4c849fef7e71cc480))
- *(deps)* Bump @babel/helpers ([#723](https://github.com/f-eld-ch/sitrep/issues/723)) - ([a50cf7c](https://github.com/f-eld-ch/sitrep/commit/a50cf7cfbeb88057d9eaf4867a4e825cf2ec761f))


## [25.3.2](https://github.com/f-eld-ch/sitrep/compare/v25.3.1..v25.3.2) - 2025-03-10

### 🐛 Bug Fixes

- *(map)* Reset WMS Layer selection again after adding it - ([8af7ec7](https://github.com/f-eld-ch/sitrep/commit/8af7ec799f9ce9b32d8321ea7227b7cab84d5656))

### 🚜 Refactor

- *(map)* Adds map styles generator function for display and draw - ([a7f59f0](https://github.com/f-eld-ch/sitrep/commit/a7f59f0d55abc25bb8add7fc6fa43f075a49cce3))

### ⚙️  Other

- *(deps)* Bump react-router from 7.2.0 to 7.3.0 in /ui ([#718](https://github.com/f-eld-ch/sitrep/issues/718)) - ([e9cc3eb](https://github.com/f-eld-ch/sitrep/commit/e9cc3eb73624b44ea2498ef084df5182c95193d9))
- *(deps)* Bump react-markdown from 10.0.1 to 10.1.0 in /ui ([#717](https://github.com/f-eld-ch/sitrep/issues/717)) - ([b5300d2](https://github.com/f-eld-ch/sitrep/commit/b5300d243c8ebcb60967abaa12b8210b6c2bcfe9))
- *(deps)* Bump @apollo/client from 3.13.2 to 3.13.3 in /ui ([#716](https://github.com/f-eld-ch/sitrep/issues/716)) - ([26b82fa](https://github.com/f-eld-ch/sitrep/commit/26b82fa827e9ad5a26c8f1a89952fc87ffce75a9))


## [25.3.1](https://github.com/f-eld-ch/sitrep/compare/v25.3.0..v25.3.1) - 2025-03-07

### ⛰️  Features

- *(map)* Add translations for new drawing and WMS layer menu ([#714](https://github.com/f-eld-ch/sitrep/issues/714)) - ([4291477](https://github.com/f-eld-ch/sitrep/commit/42914774fae0dc920a730389af0775490bdbffbc))
- *(map)* Support multiple drawing layers ([#713](https://github.com/f-eld-ch/sitrep/issues/713)) - ([27d22b7](https://github.com/f-eld-ch/sitrep/commit/27d22b7b92fd5f3d4c3e1985ac97cef183ce1205))

### ⚙️  Other

- *(deps)* Bump @apollo/client from 3.13.1 to 3.13.2 in /ui ([#712](https://github.com/f-eld-ch/sitrep/issues/712)) - ([4a271fe](https://github.com/f-eld-ch/sitrep/commit/4a271fe49429a9314fc79e79f227a36d73b1a98c))


## [25.3.0](https://github.com/f-eld-ch/sitrep/compare/v25.2.5..v25.3.0) - 2025-03-06

### ⛰️  Features

- *(map)* Add legend for WMS layers ([#709](https://github.com/f-eld-ch/sitrep/issues/709)) - ([0f7ca59](https://github.com/f-eld-ch/sitrep/commit/0f7ca59ede85cf647283f6d87664c879f03bbf89))
- *(map)* Improve WMS layer parsing - ([1cd5672](https://github.com/f-eld-ch/sitrep/commit/1cd56721b01b33e0419eb8d5b60ede521f61702f))
- *(map)* Allow WMS layers to be loaded from remote servers ([#703](https://github.com/f-eld-ch/sitrep/issues/703)) - ([d773269](https://github.com/f-eld-ch/sitrep/commit/d773269d937371736fcf7b437b99a1478a1af132))

### 🐛 Bug Fixes

- *(map)* Improve WMS layer loading and show proper error messages - ([994883b](https://github.com/f-eld-ch/sitrep/commit/994883ba5e868c344b6178e76a4baa2e07cd3ec9))
- *(map)* Make sure to fetch WMS with proper CORS options - ([90c11c9](https://github.com/f-eld-ch/sitrep/commit/90c11c96686f56d9255ee7f4b706a71bd1f4e47c))

### 🚜 Refactor

- *(map)* Optimize WMS state handling ([#710](https://github.com/f-eld-ch/sitrep/issues/710)) - ([35050cd](https://github.com/f-eld-ch/sitrep/commit/35050cd7b18e3915716d2e21818cd8ebcfbfa0c5))

### ⚙️  Other

- *(deps)* Bump maplibre-gl from 5.1.1 to 5.2.0 in /ui ([#707](https://github.com/f-eld-ch/sitrep/issues/707)) - ([d2ed6fd](https://github.com/f-eld-ch/sitrep/commit/d2ed6fd678a4a7a22cc440652313f39e142b713e))
- *(deps)* Bump react-markdown from 10.0.0 to 10.0.1 in /ui ([#706](https://github.com/f-eld-ch/sitrep/issues/706)) - ([9acc6d8](https://github.com/f-eld-ch/sitrep/commit/9acc6d88693df163c6b64c3b4dd71b01a68b6280))


## [25.2.5](https://github.com/f-eld-ch/sitrep/compare/v25.2.4..v25.2.5) - 2025-02-25

### 🐛 Bug Fixes

- *(map)* Make sure GefahrExplosion is properly named - ([d170ce3](https://github.com/f-eld-ch/sitrep/commit/d170ce3b971b486070c2420ae7aeb38e44213f8c))
- *(ui)* Adjust version info link to Changelog - ([6411d99](https://github.com/f-eld-ch/sitrep/commit/6411d9988301aa2bcde6131209c945f123507c70))
- *(ui)* Change F-ELD link in footer - ([ddcae12](https://github.com/f-eld-ch/sitrep/commit/ddcae126500516eede2b7e114842eccc0e9eda89))

### ⚙️  Other

- *(deps)* Bump maplibre-gl from 5.1.0 to 5.1.1 in /ui ([#697](https://github.com/f-eld-ch/sitrep/issues/697)) - ([2fcc34a](https://github.com/f-eld-ch/sitrep/commit/2fcc34a8f4fc06a1d7c2e9d7931d651cbb7f354b))


## [25.2.4](https://github.com/f-eld-ch/sitrep/compare/v25.2.3..v25.2.4) - 2025-02-20

### 🐛 Bug Fixes

- *(journal)* Improve markdown rendering of message content - ([ea9ef62](https://github.com/f-eld-ch/sitrep/commit/ea9ef629b36f3fd18bd698b836cef1e9ee38fa32))
- *(journal)* Improve journal message list view - ([a20903b](https://github.com/f-eld-ch/sitrep/commit/a20903b073200996ea7f8b38503eac490128dc58))

### ⚙️  Other

- *(deps)* Bump react-markdown from 9.0.3 to 10.0.0 in /ui ([#693](https://github.com/f-eld-ch/sitrep/issues/693)) - ([948e35d](https://github.com/f-eld-ch/sitrep/commit/948e35de5e6a46bc1695b55b5a99e23b457c886e))
- *(deps)* Bump react-router from 7.1.5 to 7.2.0 in /ui ([#691](https://github.com/f-eld-ch/sitrep/issues/691)) - ([bde84d6](https://github.com/f-eld-ch/sitrep/commit/bde84d64d73a0bb0c17652f46a320885a1a74f62))
- *(deps)* Bump i18next-browser-languagedetector in /ui ([#694](https://github.com/f-eld-ch/sitrep/issues/694)) - ([32a986a](https://github.com/f-eld-ch/sitrep/commit/32a986a4d771676202f5a21d7f1b23749d4b979c))
- *(deps)* Bump uuid from 11.0.5 to 11.1.0 in /ui ([#688](https://github.com/f-eld-ch/sitrep/issues/688)) - ([261472c](https://github.com/f-eld-ch/sitrep/commit/261472c6daafbbd521893b9ee76372594d9e3f6b))
- *(deps)* Bump @openfeature/core from 1.7.1 to 1.7.2 in /ui ([#690](https://github.com/f-eld-ch/sitrep/issues/690)) - ([bbfd87c](https://github.com/f-eld-ch/sitrep/commit/bbfd87cd44f78f4d67966a3d1cc99758c817d445))
- *(deps)* Bump react-i18next from 15.4.0 to 15.4.1 in /ui ([#689](https://github.com/f-eld-ch/sitrep/issues/689)) - ([fe3a76b](https://github.com/f-eld-ch/sitrep/commit/fe3a76bed355ef55bce32e29014da5407d1b98f3))


## [25.2.3](https://github.com/f-eld-ch/sitrep/compare/v25.2.2..v25.2.3) - 2025-02-19

### ⛰️  Features

- *(journal)* Improve responsiveness and overflow behavior of messages - ([cfb6f21](https://github.com/f-eld-ch/sitrep/commit/cfb6f2173278332f3e934bce6357cb7bc0729442))

### 🐛 Bug Fixes

- *(journal)* Properly validate and support division assignments - ([e0b8ddb](https://github.com/f-eld-ch/sitrep/commit/e0b8ddbecb562e280294b2402c16ceadb2058978))


## [25.2.2](https://github.com/f-eld-ch/sitrep/compare/v25.2.1..v25.2.2) - 2025-02-18

### ⛰️  Features

- *(journal)* Show sender and receiver detail information - ([0ce3777](https://github.com/f-eld-ch/sitrep/commit/0ce37776d538c5f69975a56a5aa25d414de44916))

### 🐛 Bug Fixes

- *(journal)* Fix invalid date in journal message preview - ([4a075b4](https://github.com/f-eld-ch/sitrep/commit/4a075b479ae16588ef9384129402ebd572ded104))

### ⚙️  Other

- *(deps)* Upgrade hasura to 2.45.2 - ([74ae8bb](https://github.com/f-eld-ch/sitrep/commit/74ae8bbb12c60f7e8ad2adf6d39e5e18f05d836c))
- *(deps)* Bump @openfeature/core from 1.7.0 to 1.7.1 in /ui ([#685](https://github.com/f-eld-ch/sitrep/issues/685)) - ([8a9d8b2](https://github.com/f-eld-ch/sitrep/commit/8a9d8b298eed3dc69b2f7decc5c3a27dc9c4c32a))
- *(deps)* Bump i18next-browser-languagedetector in /ui ([#686](https://github.com/f-eld-ch/sitrep/issues/686)) - ([5224d09](https://github.com/f-eld-ch/sitrep/commit/5224d0980a497f9fcb1409c870a357c6ed7f8548))


## [25.2.1](https://github.com/f-eld-ch/sitrep/compare/v25.2.0..v25.2.1) - 2025-02-17

### ⛰️  Features

- *(journal)* Improve print dialogs for Messages and Journals ([#681](https://github.com/f-eld-ch/sitrep/issues/681)) - ([ad29bcf](https://github.com/f-eld-ch/sitrep/commit/ad29bcf21345ef03e8ebfd968bca0ca62070c983))

### ⚙️  Other

- *(deps)* Bump @apollo/client from 3.12.11 to 3.13.1 in /ui ([#682](https://github.com/f-eld-ch/sitrep/issues/682)) - ([6aebf8f](https://github.com/f-eld-ch/sitrep/commit/6aebf8f19e65b7aa6a098059a9f1defab9f66e3e))
- *(deps)* Bump flipt-io/setup-action from 0.2.0 to 0.3.1 ([#679](https://github.com/f-eld-ch/sitrep/issues/679)) - ([fbb8a7c](https://github.com/f-eld-ch/sitrep/commit/fbb8a7cbdf3f355d349e0eb77bc15df26444f0ac))
- *(deps)* Bump @openfeature/flipt-web-provider in /ui ([#677](https://github.com/f-eld-ch/sitrep/issues/677)) - ([6e95a63](https://github.com/f-eld-ch/sitrep/commit/6e95a6337b289908535678e4a93ec0ffcd7c0789))
- *(deps)* Bump @openfeature/web-sdk from 1.4.0 to 1.4.1 in /ui ([#673](https://github.com/f-eld-ch/sitrep/issues/673)) - ([c52a683](https://github.com/f-eld-ch/sitrep/commit/c52a683cf9b5b945ef6b2db0db2cbed3b31c5bec))
- *(deps)* Bump @openfeature/react-sdk from 0.4.10 to 0.4.11 in /ui ([#674](https://github.com/f-eld-ch/sitrep/issues/674)) - ([d25f0c9](https://github.com/f-eld-ch/sitrep/commit/d25f0c90c6a8c29ac4ca70205686e17f276fcd97))
- *(deps)* Bump @openfeature/core from 1.6.0 to 1.7.0 in /ui ([#670](https://github.com/f-eld-ch/sitrep/issues/670)) - ([4c19c6a](https://github.com/f-eld-ch/sitrep/commit/4c19c6a0e3aafb8e4fa604d3d182adf20c5f6501))
- *(deps)* Bump @apollo/client from 3.12.10 to 3.12.11 in /ui ([#671](https://github.com/f-eld-ch/sitrep/issues/671)) - ([a8a0be1](https://github.com/f-eld-ch/sitrep/commit/a8a0be101cdaca93c8b7df2f901d2b9118c2ccd5))


## [25.2.0](https://github.com/f-eld-ch/sitrep/compare/v25.1.1..v25.2.0) - 2025-02-07

### ⛰️  Features

- *(feature-flags)* Adjust SitrepManaged segment - ([2211110](https://github.com/f-eld-ch/sitrep/commit/22111100501028c48593de24ffc3aa205fda7843))

### ⚙️  Other

- *(cicd)* Use ubuntu arm runners ([#637](https://github.com/f-eld-ch/sitrep/issues/637)) - ([d1bd49f](https://github.com/f-eld-ch/sitrep/commit/d1bd49f99cef8ea2f19d7d1c1bf9a40694f2031d))
- *(deps)* Bump @apollo/client from 3.12.9 to 3.12.10 in /ui ([#665](https://github.com/f-eld-ch/sitrep/issues/665)) - ([2713aec](https://github.com/f-eld-ch/sitrep/commit/2713aecf11cd4a7bb87eab4b59323a4c594a1797))
- *(deps)* Bump react-map-gl from 7.1.9 to 8.0.1 in /ui ([#668](https://github.com/f-eld-ch/sitrep/issues/668)) - ([e64aff7](https://github.com/f-eld-ch/sitrep/commit/e64aff748de82a8eef3a05157f3b5595e8aecc7b))
- *(deps)* Bump usehooks-ts from 3.1.0 to 3.1.1 in /ui ([#666](https://github.com/f-eld-ch/sitrep/issues/666)) - ([168465f](https://github.com/f-eld-ch/sitrep/commit/168465f45a0a2c3ac8c10d92a3e63275f018ce15))
- *(deps)* Bump @apollo/client from 3.12.8 to 3.12.9 in /ui ([#661](https://github.com/f-eld-ch/sitrep/issues/661)) - ([4cc9fce](https://github.com/f-eld-ch/sitrep/commit/4cc9fce26f444b27d54cb4fe9e7bf41aea98c59a))
- *(deps)* Bump react-router from 7.1.4 to 7.1.5 in /ui ([#660](https://github.com/f-eld-ch/sitrep/issues/660)) - ([192ccfb](https://github.com/f-eld-ch/sitrep/commit/192ccfbbbdbc1ac9f411608da10e0d14a68ea99d))
- *(deps)* Bump react-router from 7.1.3 to 7.1.4 in /ui ([#657](https://github.com/f-eld-ch/sitrep/issues/657)) - ([dcc3d1c](https://github.com/f-eld-ch/sitrep/commit/dcc3d1c58dbc9545a7123cf61d6939a2953a9a64))
- *(deps)* Bump react-map-gl from 7.1.8 to 7.1.9 in /ui ([#653](https://github.com/f-eld-ch/sitrep/issues/653)) - ([162bbbc](https://github.com/f-eld-ch/sitrep/commit/162bbbc9e55b964eaae084eba40336597e1a5996))
- *(deps)* Bump i18next from 24.2.1 to 24.2.2 in /ui ([#651](https://github.com/f-eld-ch/sitrep/issues/651)) - ([5c848cd](https://github.com/f-eld-ch/sitrep/commit/5c848cd1273ec724969028a7ecb37c141b8f9c2a))
- *(deps)* Bump @apollo/client from 3.12.7 to 3.12.8 in /ui ([#650](https://github.com/f-eld-ch/sitrep/issues/650)) - ([a3ed5aa](https://github.com/f-eld-ch/sitrep/commit/a3ed5aa4dca79ec985c3f74efbf87a26b0a0e64f))


## [25.1.1](https://github.com/f-eld-ch/sitrep/compare/v25.1.0..v25.1.1) - 2025-01-27

### ⛰️  Features

- *(lang)* Translate translations.json in fr ([#631](https://github.com/f-eld-ch/sitrep/issues/631)) - ([e296bf2](https://github.com/f-eld-ch/sitrep/commit/e296bf21bee71c813230af263dfe544e0e8efa5c))
- *(ui)* Add hosted by VSHN in footer for managed instances ([#621](https://github.com/f-eld-ch/sitrep/issues/621)) - ([28efe2b](https://github.com/f-eld-ch/sitrep/commit/28efe2b02586049b1c6e443309ccacc3d22c126b))

### ⚙️  Other

- *(deps)* Bump @apollo/client from 3.12.6 to 3.12.7 in /ui ([#646](https://github.com/f-eld-ch/sitrep/issues/646)) - ([f934de8](https://github.com/f-eld-ch/sitrep/commit/f934de84fbc904ffe65e5dbefd54f8dcdaa726b6))
- *(deps)* Bump react-router from 7.1.2 to 7.1.3 in /ui ([#643](https://github.com/f-eld-ch/sitrep/issues/643)) - ([42807bc](https://github.com/f-eld-ch/sitrep/commit/42807bc20e1928f9021e7a4c21786bc26d55e5cb))
- *(deps)* Bump oauth2-proxy/oauth2-proxy from v7.7.1 to v7.8.1 ([#641](https://github.com/f-eld-ch/sitrep/issues/641)) - ([f28f508](https://github.com/f-eld-ch/sitrep/commit/f28f508aab477679b8ee4af5c95c0615afc32b2e))
- *(deps)* Bump react-router from 7.1.1 to 7.1.2 in /ui ([#635](https://github.com/f-eld-ch/sitrep/issues/635)) - ([728849c](https://github.com/f-eld-ch/sitrep/commit/728849cdbb939482d5bbfc50864ba1b4b91eac8e))
- *(deps)* Bump @apollo/client from 3.12.5 to 3.12.6 in /ui ([#633](https://github.com/f-eld-ch/sitrep/issues/633)) - ([157b945](https://github.com/f-eld-ch/sitrep/commit/157b94557be43d9b72f33b04b5b17c238608c7f6))
- *(deps)* Bump uuid from 11.0.4 to 11.0.5 in /ui ([#624](https://github.com/f-eld-ch/sitrep/issues/624)) - ([05f5577](https://github.com/f-eld-ch/sitrep/commit/05f55777ed718c2d5092f33a09bc0b101bf81908))
- *(deps)* Bump @apollo/client from 3.12.4 to 3.12.5 in /ui ([#626](https://github.com/f-eld-ch/sitrep/issues/626)) - ([7b9f71c](https://github.com/f-eld-ch/sitrep/commit/7b9f71c8e8d2509dbeb756ef51d99899c50e46b4))
- *(deps)* Bump uuid from 11.0.3 to 11.0.4 in /ui ([#618](https://github.com/f-eld-ch/sitrep/issues/618)) - ([f957449](https://github.com/f-eld-ch/sitrep/commit/f957449d94a90608d7aedb1f1cc9d014b906fdab))
- *(deps)* Bump react-markdown from 9.0.1 to 9.0.3 in /ui ([#619](https://github.com/f-eld-ch/sitrep/issues/619)) - ([c817101](https://github.com/f-eld-ch/sitrep/commit/c8171015620cb4b69d7f3b840ac3055fe0483c06))
- *(deps)* Bump i18next from 24.2.0 to 24.2.1 in /ui ([#620](https://github.com/f-eld-ch/sitrep/issues/620)) - ([7dde835](https://github.com/f-eld-ch/sitrep/commit/7dde835b7ee3b94ab41b50c610ff2235e8c55cf0))


## [25.1.0](https://github.com/f-eld-ch/sitrep/compare/v24.12.1..v25.1.0) - 2025-01-06

### ⛰️  Features

- *(lang)* Translate translations.json in it ([#614](https://github.com/f-eld-ch/sitrep/issues/614)) - ([ba3243e](https://github.com/f-eld-ch/sitrep/commit/ba3243e645b731bbd027ecc61e13d16874224568))
- *(lang)* Translate translations.json in en ([#615](https://github.com/f-eld-ch/sitrep/issues/615)) - ([975023b](https://github.com/f-eld-ch/sitrep/commit/975023b584ce4b009a8fed92ff0405e05d15f125))
- *(lang)* Updates for project Sitrep and language it ([#612](https://github.com/f-eld-ch/sitrep/issues/612)) - ([d3735b6](https://github.com/f-eld-ch/sitrep/commit/d3735b6d34cd5dfced2f121f2419a50d740e45bd))
- *(lang)* Translate translations.json in fr ([#610](https://github.com/f-eld-ch/sitrep/issues/610)) - ([5ab1668](https://github.com/f-eld-ch/sitrep/commit/5ab166860f9c00b85e15bbab41ee22ecf12a0bee))
- *(lang)* Translate translations.json in en ([#608](https://github.com/f-eld-ch/sitrep/issues/608)) - ([63043ba](https://github.com/f-eld-ch/sitrep/commit/63043ba4779818a3a8c4a88ce829ab432e2a80a2))
- *(map)* Add translations for map ([#607](https://github.com/f-eld-ch/sitrep/issues/607)) - ([a606535](https://github.com/f-eld-ch/sitrep/commit/a606535ec8170e35571ac0bf3f609f4309ac8a91))
- *(ui)* Remove beta label from situation map nav item - ([e5fc2f8](https://github.com/f-eld-ch/sitrep/commit/e5fc2f8282eafa5655b5dbb3354614ed2c4b5eb2))

### 🐛 Bug Fixes

- *(i18n)* Format times and dates according to locale ([#572](https://github.com/f-eld-ch/sitrep/issues/572)) - ([204bbae](https://github.com/f-eld-ch/sitrep/commit/204bbaea4b402306a5e5f52c9a30e9509adbbb9a))
- *(lang)* Update german translation of map icons - ([208325f](https://github.com/f-eld-ch/sitrep/commit/208325f4764c2b28a1853498aab4af62b590508e))
- *(map)* Do not reload while editing text of feature ([#579](https://github.com/f-eld-ch/sitrep/issues/579)) - ([78f7f7f](https://github.com/f-eld-ch/sitrep/commit/78f7f7f0b4856ba64fdbd4a417fe0f82388e9748))
- *(map)* Fix searchbar icon - ([b7e1f98](https://github.com/f-eld-ch/sitrep/commit/b7e1f98dfaffae53f064d4630d19bd964c4d563d))
- *(ui)* Improve footer padding - ([3224fc2](https://github.com/f-eld-ch/sitrep/commit/3224fc2442fde9a838f6b3ca3f3b85ea55d73998))
- *(ui)* Improve content clipping - ([9dc35d3](https://github.com/f-eld-ch/sitrep/commit/9dc35d34cba2cb79dfc05e9fc59e85506dd5267d))
- *(ui)* Reduce footer size to improve smaller screen experience - ([e9518a7](https://github.com/f-eld-ch/sitrep/commit/e9518a7349ef500411c2c89e30c37a1f715e5222))
- Minor dark-theme improvements - ([d681b9a](https://github.com/f-eld-ch/sitrep/commit/d681b9a92252d836163b63cb59803358f20c69cc))

### 📚 Documentation

- *(security)* Add security.md documentation - ([426ad11](https://github.com/f-eld-ch/sitrep/commit/426ad116b9ca4920ee8f8b44ba8c72468dd88cdc))

### ⚙️  Other

- *(deps)* Upgrade react-router to v7.1.1 ([#616](https://github.com/f-eld-ch/sitrep/issues/616)) - ([1d6a6c7](https://github.com/f-eld-ch/sitrep/commit/1d6a6c7c9efde0b56e35ef68254000f6f047b605))
- *(deps)* Replace react-html-parser with html-react-parser - ([29f311a](https://github.com/f-eld-ch/sitrep/commit/29f311a1d227598f6f3192ff61d6e6879256f284))
- *(deps)* Bump @turf/helpers from 7.1.0 to 7.2.0 in /ui ([#601](https://github.com/f-eld-ch/sitrep/issues/601)) - ([527ab2e](https://github.com/f-eld-ch/sitrep/commit/527ab2eb117030d4ef24d3320e5cbb9939d14315))
- *(deps)* Bump @turf/bearing from 7.1.0 to 7.2.0 in /ui ([#600](https://github.com/f-eld-ch/sitrep/issues/600)) - ([6285612](https://github.com/f-eld-ch/sitrep/commit/6285612b9f878fb98432dee5133c9586e62f3225))
- *(deps)* Bump @turf/center from 7.1.0 to 7.2.0 in /ui ([#602](https://github.com/f-eld-ch/sitrep/issues/602)) - ([cbfd0cc](https://github.com/f-eld-ch/sitrep/commit/cbfd0cc254d9c802c70dc5ff26365301ffa57c63))
- *(deps)* Bump react-i18next from 15.2.0 to 15.4.0 in /ui ([#599](https://github.com/f-eld-ch/sitrep/issues/599)) - ([8a2968c](https://github.com/f-eld-ch/sitrep/commit/8a2968cc4e1bcf2ace3a19f7c5218307c8ca0c75))
- *(deps)* Bump bulma from 1.0.2 to 1.0.3 in /ui ([#597](https://github.com/f-eld-ch/sitrep/issues/597)) - ([110f162](https://github.com/f-eld-ch/sitrep/commit/110f16206882943317eba1f3a449aa8ec63c6d58))
- *(deps)* Bump i18next from 24.1.2 to 24.2.0 in /ui ([#589](https://github.com/f-eld-ch/sitrep/issues/589)) - ([d75f887](https://github.com/f-eld-ch/sitrep/commit/d75f887ebac54fc9ec0428054492123e33551e80))
- *(deps)* Bump react-map-gl from 7.1.7 to 7.1.8 in /ui ([#590](https://github.com/f-eld-ch/sitrep/issues/590)) - ([68a909f](https://github.com/f-eld-ch/sitrep/commit/68a909f66a34f1e6a242c2a65834a4ca138a8182))
- *(deps)* Bump @apollo/client from 3.12.3 to 3.12.4 in /ui ([#587](https://github.com/f-eld-ch/sitrep/issues/587)) - ([cb4c4a4](https://github.com/f-eld-ch/sitrep/commit/cb4c4a4b60807a7d6466e0750d611dd289e69d1e))
- *(deps)* Bump @openfeature/react-sdk from 0.4.9 to 0.4.10 in /ui ([#583](https://github.com/f-eld-ch/sitrep/issues/583)) - ([2644781](https://github.com/f-eld-ch/sitrep/commit/2644781491c9686396d6f27d6c61abd1860cb353))
- *(deps)* Bump @openfeature/web-sdk from 1.3.2 to 1.4.0 in /ui ([#585](https://github.com/f-eld-ch/sitrep/issues/585)) - ([0b4d782](https://github.com/f-eld-ch/sitrep/commit/0b4d78298f52f957915cfea668ca8b764a598eb8))
- *(deps)* Bump @openfeature/core from 1.5.0 to 1.6.0 in /ui ([#584](https://github.com/f-eld-ch/sitrep/issues/584)) - ([40213fb](https://github.com/f-eld-ch/sitrep/commit/40213fb5af2254a078174a580861d91ae5348e21))
- *(deps)* Bump i18next from 24.1.0 to 24.1.2 in /ui ([#581](https://github.com/f-eld-ch/sitrep/issues/581)) - ([8147e96](https://github.com/f-eld-ch/sitrep/commit/8147e96a25bbe5dab84f3a1e75d978c360a6d2c4))
- *(deps)* Bump the fontawesome group in /ui with 4 updates ([#580](https://github.com/f-eld-ch/sitrep/issues/580)) - ([c4e7f76](https://github.com/f-eld-ch/sitrep/commit/c4e7f7662269bec38076f4adee20790d0a176a75))
- *(deps)* Bump graphql from 16.9.0 to 16.10.0 in /ui ([#574](https://github.com/f-eld-ch/sitrep/issues/574)) - ([a9b6fce](https://github.com/f-eld-ch/sitrep/commit/a9b6fce868736db4133956a8a31406abe603260c))
- *(deps)* Bump @apollo/client from 3.11.10 to 3.12.3 in /ui ([#569](https://github.com/f-eld-ch/sitrep/issues/569)) - ([50564e5](https://github.com/f-eld-ch/sitrep/commit/50564e52fe5043d2c218257aede67115d419ff0b))
- *(deps)* Bump react-i18next from 15.1.4 to 15.2.0 in /ui ([#570](https://github.com/f-eld-ch/sitrep/issues/570)) - ([dd2e0ad](https://github.com/f-eld-ch/sitrep/commit/dd2e0ad169b1edfd462d55f41ec841ac3ca71b09))
- *(deps)* Bump i18next from 24.0.5 to 24.1.0 in /ui ([#568](https://github.com/f-eld-ch/sitrep/issues/568)) - ([70613f6](https://github.com/f-eld-ch/sitrep/commit/70613f654fb6dcdbfe629893c74d02fd8030a0d3))
- *(deps)* Bump nanoid ([#566](https://github.com/f-eld-ch/sitrep/issues/566)) - ([b72b6fb](https://github.com/f-eld-ch/sitrep/commit/b72b6fbce3483c3956885bfb78de006bab9682d6))
- *(deps)* Bump react-i18next from 15.1.3 to 15.1.4 in /ui ([#562](https://github.com/f-eld-ch/sitrep/issues/562)) - ([7d440c6](https://github.com/f-eld-ch/sitrep/commit/7d440c65e90c54c21926b5bc0c2086fdd66fb8a7))
- *(deps)* Bump @watergis/maplibre-gl-export in /ui ([#564](https://github.com/f-eld-ch/sitrep/issues/564)) - ([fef0797](https://github.com/f-eld-ch/sitrep/commit/fef07978cc2123562f89ac4cce38ea941259582d))
- *(deps)* Bump i18next-browser-languagedetector in /ui ([#563](https://github.com/f-eld-ch/sitrep/issues/563)) - ([1d8f273](https://github.com/f-eld-ch/sitrep/commit/1d8f27328f2be404eed85751e12dc0acf2e28317))
- *(deps)* Bump @openfeature/react-sdk from 0.4.8 to 0.4.9 in /ui ([#549](https://github.com/f-eld-ch/sitrep/issues/549)) - ([3669f0a](https://github.com/f-eld-ch/sitrep/commit/3669f0a97519d59d69c6d241419a70cb62c010cf))

## New Contributors ❤️

* @transifex-integration[bot] made their first contribution in [#614](https://github.com/f-eld-ch/sitrep/pull/614)

## [24.12.1](https://github.com/f-eld-ch/sitrep/compare/v24.12.0..v24.12.1) - 2024-12-04

### ⛰️  Features

- *(map)* Add searchbox ([#551](https://github.com/f-eld-ch/sitrep/issues/551)) - ([e5012b8](https://github.com/f-eld-ch/sitrep/commit/e5012b8453e1c9f630d857c21dfea49ed26288ce))

### 🐛 Bug Fixes

- *(messages)* Properly hide create tasks from Message component - ([4e769db](https://github.com/f-eld-ch/sitrep/commit/4e769dbedcaba4c12071b753b37f0ee40c520c8c))


## [24.12.0](https://github.com/f-eld-ch/sitrep/compare/v24.11.0..v24.12.0) - 2024-12-04

### 🐛 Bug Fixes

- *(ui)* Text color in footer changed to be adaptive ([#500](https://github.com/f-eld-ch/sitrep/issues/500)) - ([21a9a60](https://github.com/f-eld-ch/sitrep/commit/21a9a60c90a963b921b2ceb5655b982e89a7c594))
- *(ui)* 'SitRep' text changed in footer - ([9a57445](https://github.com/f-eld-ch/sitrep/commit/9a57445a3b0f46fd14270d230d7726a044b4593a))

### ⚙️  Other

- *(deps)* Bump i18next from 24.0.2 to 24.0.5 in /ui ([#544](https://github.com/f-eld-ch/sitrep/issues/544)) - ([170f686](https://github.com/f-eld-ch/sitrep/commit/170f686dc455b41269b80f541e00b2315b754eb0))
- *(deps)* Bump i18next from 23.16.8 to 24.0.2 in /ui ([#532](https://github.com/f-eld-ch/sitrep/issues/532)) - ([1848ac6](https://github.com/f-eld-ch/sitrep/commit/1848ac6c1e3dbdf559eae85af46739c9ea8b6de1))
- *(deps)* Bump react-i18next from 15.1.1 to 15.1.3 in /ui ([#538](https://github.com/f-eld-ch/sitrep/issues/538)) - ([c190fae](https://github.com/f-eld-ch/sitrep/commit/c190fae480c6dc549d362346e5ec814ef366aa73))
- *(deps)* Bump @openfeature/flipt-web-provider in /ui ([#540](https://github.com/f-eld-ch/sitrep/issues/540)) - ([086850a](https://github.com/f-eld-ch/sitrep/commit/086850a68f6ad7829b40e108fa7034cccfdc167c))
- *(deps)* Bump the fontawesome group in /ui with 4 updates ([#529](https://github.com/f-eld-ch/sitrep/issues/529)) - ([689fdfc](https://github.com/f-eld-ch/sitrep/commit/689fdfcd649b0ee8c868f82a99b821bb4ec39374))
- *(deps)* Bump i18next from 23.16.6 to 23.16.8 in /ui ([#524](https://github.com/f-eld-ch/sitrep/issues/524)) - ([141f3e2](https://github.com/f-eld-ch/sitrep/commit/141f3e2e4510c47ecab5b866276ff7a9581cf44b))
- *(deps)* Upgrade hasura to v2.44.0-ce ([#522](https://github.com/f-eld-ch/sitrep/issues/522)) - ([066129b](https://github.com/f-eld-ch/sitrep/commit/066129bfe3003c32d20dc564f697112b33251500))
- *(deps)* Bump i18next from 23.16.5 to 23.16.6 in /ui ([#518](https://github.com/f-eld-ch/sitrep/issues/518)) - ([7bbc9ad](https://github.com/f-eld-ch/sitrep/commit/7bbc9ad2f1483c24094bb2dc2a48e50302cb1045))
- *(deps)* Bump cross-spawn ([#514](https://github.com/f-eld-ch/sitrep/issues/514)) - ([faa2ef8](https://github.com/f-eld-ch/sitrep/commit/faa2ef882bf1bddc9cc459ca515aa8aaac391d58))
- *(deps)* Bump @eslint/plugin-kit ([#513](https://github.com/f-eld-ch/sitrep/issues/513)) - ([e3e283c](https://github.com/f-eld-ch/sitrep/commit/e3e283cfcaaf87750eef867805ed0ce668de4eec))
- *(deps)* Bump @watergis/maplibre-gl-export in /ui ([#510](https://github.com/f-eld-ch/sitrep/issues/510)) - ([9dc556f](https://github.com/f-eld-ch/sitrep/commit/9dc556f03ca4319154bb044e95d99d765dc23383))
- *(deps)* Bump @apollo/client from 3.11.9 to 3.11.10 in /ui ([#508](https://github.com/f-eld-ch/sitrep/issues/508)) - ([a238bdf](https://github.com/f-eld-ch/sitrep/commit/a238bdfa833d52623bd991858744d83e57270a0b))
- *(deps)* Bump uuid from 11.0.2 to 11.0.3 in /ui ([#507](https://github.com/f-eld-ch/sitrep/issues/507)) - ([df9e7d6](https://github.com/f-eld-ch/sitrep/commit/df9e7d6a0ea60b485c2a3b5d2ea9e07cd6edb117))
- *(deps)* Bump i18next from 23.16.4 to 23.16.5 in /ui ([#505](https://github.com/f-eld-ch/sitrep/issues/505)) - ([615213f](https://github.com/f-eld-ch/sitrep/commit/615213f559c84a9b3e6741f9047f54303385183e))
- *(deps)* Bump react-i18next from 15.1.0 to 15.1.1 in /ui ([#503](https://github.com/f-eld-ch/sitrep/issues/503)) - ([a719574](https://github.com/f-eld-ch/sitrep/commit/a719574ddbb2510bc2b7a51134c93f50aefee53d))
- *(deps)* Bump react-router-dom from 6.27.0 to 6.28.0 in /ui ([#502](https://github.com/f-eld-ch/sitrep/issues/502)) - ([b641d5a](https://github.com/f-eld-ch/sitrep/commit/b641d5a8be28e5f623c33251678de25859e3ab12))
- *(deps)* Bump @openfeature/web-sdk from 1.3.1 to 1.3.2 in /ui ([#504](https://github.com/f-eld-ch/sitrep/issues/504)) - ([ec14e62](https://github.com/f-eld-ch/sitrep/commit/ec14e626bdf4cb50b36f51e8932f4526f6b65a1f))
- *(deps)* Bump @apollo/client from 3.11.8 to 3.11.9 in /ui ([#501](https://github.com/f-eld-ch/sitrep/issues/501)) - ([81c7b2c](https://github.com/f-eld-ch/sitrep/commit/81c7b2ce99d11ba8202c7e5cf033bde3973efec0))
- *(dev-env)* Fix local docker compose files - ([5c5d823](https://github.com/f-eld-ch/sitrep/commit/5c5d8238a7c656a0ad275c0e432ede62a4fb2d02))

### Build

- *(dev)* Remove idea files - ([a46ab03](https://github.com/f-eld-ch/sitrep/commit/a46ab037aeb5199bec3ff065014f008b7d3237b4))


## [24.11.0](https://github.com/f-eld-ch/sitrep/compare/v24.10.2..v24.11.0) - 2024-11-07

### 🐛 Bug Fixes

- *(journal)* Properly validate required fields ([#499](https://github.com/f-eld-ch/sitrep/issues/499)) - ([291d918](https://github.com/f-eld-ch/sitrep/commit/291d918b87ab57699a68b0ac02949a68aa89a292))

### ⚙️  Other

- *(cicd)* Fix flipt-io/setup-actions - ([03fa621](https://github.com/f-eld-ch/sitrep/commit/03fa6212bffb54aa3e53004b3c1e42e74c34847b))
- *(deps)* Bump uuid from 10.0.0 to 11.0.1 in /ui ([#490](https://github.com/f-eld-ch/sitrep/issues/490)) - ([9500e26](https://github.com/f-eld-ch/sitrep/commit/9500e260d4aa7fce1cc6fbadf0cdacf5ec066ab7))
- *(deps)* Bump flipt-io/setup-action from 0.1.0 to 0.2.0 ([#494](https://github.com/f-eld-ch/sitrep/issues/494)) - ([c6480ca](https://github.com/f-eld-ch/sitrep/commit/c6480caf2965b163fc039a59afc23d18a38268fb))
- *(deps)* Bump @openfeature/react-sdk from 0.4.6 to 0.4.8 in /ui ([#492](https://github.com/f-eld-ch/sitrep/issues/492)) - ([70f78e8](https://github.com/f-eld-ch/sitrep/commit/70f78e81f0537fd8f425f1376f5a2a9bc3bd5891))
- *(deps)* Bump @openfeature/web-sdk from 1.2.4 to 1.3.1 in /ui ([#491](https://github.com/f-eld-ch/sitrep/issues/491)) - ([6b0aa34](https://github.com/f-eld-ch/sitrep/commit/6b0aa34ee409a6829b728258566a5a5704cd87a2))
- *(deps)* Bump @openfeature/core from 1.4.0 to 1.5.0 in /ui ([#493](https://github.com/f-eld-ch/sitrep/issues/493)) - ([753fe14](https://github.com/f-eld-ch/sitrep/commit/753fe145042d536aacb36d9abeee18a474514c62))


## [24.10.2](https://github.com/f-eld-ch/sitrep/compare/v24.10.1..v24.10.2) - 2024-10-29

### ⛰️  Features

- *(feature-flags)* Use flipt as feature flag service ([#486](https://github.com/f-eld-ch/sitrep/issues/486)) - ([fad5799](https://github.com/f-eld-ch/sitrep/commit/fad57995b3c265165cb2b872e14ee7bc563c1495))

### 🐛 Bug Fixes

- *(ui)* Navbar dropdowns should better align with main navbar ([#485](https://github.com/f-eld-ch/sitrep/issues/485)) - ([3ad0a37](https://github.com/f-eld-ch/sitrep/commit/3ad0a371cc92bba0ee41bf580f0bd17d04b052c5))

### 📚 Documentation

- Adjust licsense to use AGPLv3 ([#470](https://github.com/f-eld-ch/sitrep/issues/470)) - ([eeac052](https://github.com/f-eld-ch/sitrep/commit/eeac052a060924ae20bf1742a907ee6f4c0e12c9))

### ⚙️  Other

- *(cicd)* Auto-assign new issues - ([1e26064](https://github.com/f-eld-ch/sitrep/commit/1e260644c74cf6e1dd511185c6ef6d95a45f78af))
- *(deps)* Bump pozil/auto-assign-issue from 1 to 2 ([#477](https://github.com/f-eld-ch/sitrep/issues/477)) - ([26d0f7d](https://github.com/f-eld-ch/sitrep/commit/26d0f7d3307c56150f294139729c6d1daa98bd6d))
- *(deps)* Bump web-vitals from 4.2.3 to 4.2.4 in /ui ([#479](https://github.com/f-eld-ch/sitrep/issues/479)) - ([1ce53e1](https://github.com/f-eld-ch/sitrep/commit/1ce53e125e02b78d0809b5959950bf83d63fed80))
- *(deps)* Bump i18next from 23.16.2 to 23.16.4 in /ui ([#483](https://github.com/f-eld-ch/sitrep/issues/483)) - ([0c0f711](https://github.com/f-eld-ch/sitrep/commit/0c0f711fb990878008e965c2266ef6933ff8a87b))
- *(deps)* Bump i18next from 23.16.0 to 23.16.2 in /ui ([#474](https://github.com/f-eld-ch/sitrep/issues/474)) - ([f98a7d1](https://github.com/f-eld-ch/sitrep/commit/f98a7d1d0afcdb2a3bb208ee2706df0255d6f08f))
- *(deps)* Bump react-i18next from 15.0.3 to 15.1.0 in /ui ([#475](https://github.com/f-eld-ch/sitrep/issues/475)) - ([0404632](https://github.com/f-eld-ch/sitrep/commit/04046324aa605973b6255d815c0621d932b7c292))


## [24.10.1](https://github.com/f-eld-ch/sitrep/compare/v24.10.0..v24.10.1) - 2024-10-15

### ⛰️  Features

- *(map)* Improve Map layout to have more space ([#469](https://github.com/f-eld-ch/sitrep/issues/469)) - ([e2f266e](https://github.com/f-eld-ch/sitrep/commit/e2f266e7e23f695165c90b039e368f1b3d5d5db9))

### 🐛 Bug Fixes

- *(ui)* Improve mono-font-family ([#459](https://github.com/f-eld-ch/sitrep/issues/459)) - ([8335b34](https://github.com/f-eld-ch/sitrep/commit/8335b34dc1be3cc1690d4d82098f17d04de9a632))

### ⚙️  Other

- *(deps)* Bump react-i18next from 15.0.2 to 15.0.3 in /ui ([#468](https://github.com/f-eld-ch/sitrep/issues/468)) - ([802b12e](https://github.com/f-eld-ch/sitrep/commit/802b12ea267fb5487f72fff1fa22c8f8199c1027))
- *(deps)* Bump i18next from 23.15.2 to 23.16.0 in /ui ([#467](https://github.com/f-eld-ch/sitrep/issues/467)) - ([6434feb](https://github.com/f-eld-ch/sitrep/commit/6434febc02a98772c2ff85eb4d7abc1977e40da8))
- *(deps)* Bump react-router-dom from 6.26.2 to 6.27.0 in /ui ([#465](https://github.com/f-eld-ch/sitrep/issues/465)) - ([6c052ba](https://github.com/f-eld-ch/sitrep/commit/6c052bada15c5279db80c8a9cb13afd84585be21))
- *(deps)* Bump oauth2-proxy/oauth2-proxy from v7.6.0 to v7.7.1 ([#463](https://github.com/f-eld-ch/sitrep/issues/463)) - ([f15203a](https://github.com/f-eld-ch/sitrep/commit/f15203a97b5c5569ebe49e9c97eacdcc64e16beb))
- *(deps)* Bump i18next from 23.15.1 to 23.15.2 in /ui ([#457](https://github.com/f-eld-ch/sitrep/issues/457)) - ([1a46b1b](https://github.com/f-eld-ch/sitrep/commit/1a46b1bbd9a0a74625968b8e4abb442091ad3cf0))
- *(deps)* Bump ytanikin/PRConventionalCommits from 1.1.0 to 1.3.0 ([#450](https://github.com/f-eld-ch/sitrep/issues/450)) - ([c8ed466](https://github.com/f-eld-ch/sitrep/commit/c8ed466fea65fda46f15826a8aae3332b6f0bb8a))
- Add proper permisisons to PR Validation - ([afcb730](https://github.com/f-eld-ch/sitrep/commit/afcb730e6bafebc3a74b29008a87cbf91b3d0ecc))
- Use forked ConventionalCommits validation workflow ([#453](https://github.com/f-eld-ch/sitrep/issues/453)) - ([0c28812](https://github.com/f-eld-ch/sitrep/commit/0c28812b18868a4e3d8636b84aba88c6acdb107e))
- Use dedicated app for changelog ([#451](https://github.com/f-eld-ch/sitrep/issues/451)) - ([4864691](https://github.com/f-eld-ch/sitrep/commit/486469108df6eb4654f7d872ab877a16ad2fb84e))


## [24.10.0](https://github.com/f-eld-ch/sitrep/compare/v24.9.0..v24.10.0) - 2024-10-01

### ⛰️  Features

- *(map)* Cleanup icon styling for map - ([8327e53](https://github.com/f-eld-ch/sitrep/commit/8327e5367b4347e90f002e07cd7753cf644f6a40))
- *(map)* Improve map drawing synchronization ([#447](https://github.com/f-eld-ch/sitrep/issues/447)) - ([2ae1a2f](https://github.com/f-eld-ch/sitrep/commit/2ae1a2f4504c959a04eb64ed98d87e4641b6ae6c))
- *(ui)* Autoamtically update service worker - ([8879b4c](https://github.com/f-eld-ch/sitrep/commit/8879b4cfd96da98b57df7184231488144c0b19de))

### 🐛 Bug Fixes

- *(sw)* Update service worker - ([2e120d9](https://github.com/f-eld-ch/sitrep/commit/2e120d91d9dcb425bf5226a32ba21c50a4536a2d))
- *(ui)* Make darkMode persistent - ([40e4e77](https://github.com/f-eld-ch/sitrep/commit/40e4e77f0bd4f6ad0295d433b4c0aeae8ecfb2e4))

### ⚙️  Other

- *(deps)* Cleanup resolutions - ([29a664e](https://github.com/f-eld-ch/sitrep/commit/29a664e5132ceb1f1d94b91a6b5794c3784381e2))
- *(deps)* Update rollup to 4.22.4 - ([8a7380e](https://github.com/f-eld-ch/sitrep/commit/8a7380e7e32636a6f37323b632e6063e328cfcc6))
- Adds CODEOWNERS file - ([e1b842d](https://github.com/f-eld-ch/sitrep/commit/e1b842d4a76718651fc211906edf41aa21042cdc))
- Update Changelog - ([505a014](https://github.com/f-eld-ch/sitrep/commit/505a014a6f0d94024583a174467ea811dbe80637))


## [24.9.0](https://github.com/f-eld-ch/sitrep/compare/v24.8.0..v24.9.0) - 2024-09-26

### ⛰️  Features

- *(map)* Improve map loading speed - ([27fee1c](https://github.com/f-eld-ch/sitrep/commit/27fee1c8cca78f5ee889ac116b4ad4269374ac4d))
- *(map)* Improve styling of railways and aeroways - ([6d17578](https://github.com/f-eld-ch/sitrep/commit/6d175783b4769cadfe5d935a3df2bf8b3151fe40))
- *(map)* Also adjust imagery map with new style - ([be1953d](https://github.com/f-eld-ch/sitrep/commit/be1953dad063ba48a9aac88e182f37940a5252c8))
- *(map)* Switch mapstyle to basemap vector tiles and enable housenumbers - ([9dbe2dc](https://github.com/f-eld-ch/sitrep/commit/9dbe2dc9ff227d35c1c4e96c2f796fa8a5bc0fa8))
- *(translation)* Update french translations ([#442](https://github.com/f-eld-ch/sitrep/issues/442)) - ([b0cd8f2](https://github.com/f-eld-ch/sitrep/commit/b0cd8f2b3e0ab332be486ccd27c3f08c7113531a))

### 🐛 Bug Fixes

- *(map)* Prevent that style switching causes map to not move anymore - ([231fab1](https://github.com/f-eld-ch/sitrep/commit/231fab15491605680824e5086fbea309d25fa127))
- *(map)* Improve map styling - ([0be9528](https://github.com/f-eld-ch/sitrep/commit/0be95289b28281b762175a187306992e8c4eba54))

### ⚙️  Other

- *(dependabot)* Update dependabot configuration - ([78f1a38](https://github.com/f-eld-ch/sitrep/commit/78f1a38153af010d242c655dfcd99a0d440cdba8))
- *(deps)* Bump dompurify ([#435](https://github.com/f-eld-ch/sitrep/issues/435)) - ([1fe260b](https://github.com/f-eld-ch/sitrep/commit/1fe260b1e1599a0dc98a9c7d29458361e9378ce3))
- *(deps)* Bump react-i18next from 15.0.1 to 15.0.2 in /ui ([#433](https://github.com/f-eld-ch/sitrep/issues/433)) - ([d9cfb28](https://github.com/f-eld-ch/sitrep/commit/d9cfb2850d5039f176f569bafcf66cce2aa8e2ab))
- *(deps)* Bump i18next from 23.14.0 to 23.15.1 in /ui ([#428](https://github.com/f-eld-ch/sitrep/issues/428)) - ([65d5671](https://github.com/f-eld-ch/sitrep/commit/65d56713caef169e963666759e515ff35073a1ab))
- *(deps)* Bump react-router-dom from 6.26.1 to 6.26.2 in /ui ([#426](https://github.com/f-eld-ch/sitrep/issues/426)) - ([f63ff02](https://github.com/f-eld-ch/sitrep/commit/f63ff025f53d2eba8383ccdabb4e0744e1579947))
- *(deps)* Bump @apollo/client from 3.11.7 to 3.11.8 in /ui ([#422](https://github.com/f-eld-ch/sitrep/issues/422)) - ([1f32757](https://github.com/f-eld-ch/sitrep/commit/1f32757f46b7cb5b126896544e17901e6a36d451))
- *(deps)* Bump @apollo/client from 3.11.6 to 3.11.7 in /ui ([#419](https://github.com/f-eld-ch/sitrep/issues/419)) - ([875f948](https://github.com/f-eld-ch/sitrep/commit/875f9487a9f1ed99f005361538a89799d67758a0))
- *(deps)* Bump @apollo/client from 3.11.5 to 3.11.6 in /ui ([#417](https://github.com/f-eld-ch/sitrep/issues/417)) - ([10e2664](https://github.com/f-eld-ch/sitrep/commit/10e2664b5c6fae0e71a7e4e162e067e8545be0c0))
- *(deps)* Bump @apollo/client from 3.11.4 to 3.11.5 in /ui ([#411](https://github.com/f-eld-ch/sitrep/issues/411)) - ([5efe7be](https://github.com/f-eld-ch/sitrep/commit/5efe7be2a00f084cbc41f06d03920769e0470461))
- *(deps)* Bump @watergis/maplibre-gl-export in /ui ([#407](https://github.com/f-eld-ch/sitrep/issues/407)) - ([8c51d3d](https://github.com/f-eld-ch/sitrep/commit/8c51d3d821fc84f3f8e7372425f850c9b4f3f8fd))
- *(deps)* Bump micromatch ([#400](https://github.com/f-eld-ch/sitrep/issues/400)) - ([f93589a](https://github.com/f-eld-ch/sitrep/commit/f93589af303956bc28e526106c80cb8330dd6d94))
- *(docker)* Add selinux compose file - ([33d4c5f](https://github.com/f-eld-ch/sitrep/commit/33d4c5fbea7517f4ffe5c1d009d010b57f6cef4d))

## New Contributors ❤️

* @sebug made their first contribution in [#442](https://github.com/f-eld-ch/sitrep/pull/442)

## [24.8.0](https://github.com/f-eld-ch/sitrep/compare/v24.6.0..v24.8.0) - 2024-08-23

### ⚙️  Other

- *(dependabot)* Update dependabot configuration - ([1c0f161](https://github.com/f-eld-ch/sitrep/commit/1c0f1610f78015afbed7985c0164d0f1f3e49473))
- *(dependabot)* Update dependabot configuration - ([847d756](https://github.com/f-eld-ch/sitrep/commit/847d756316b3251af485e9b5e3c9d4e4e74c2604))
- *(dependabot)* Update dependabot configuration - ([dbfefae](https://github.com/f-eld-ch/sitrep/commit/dbfefae004d435407eb77453adf07701afe53ae1))
- *(dependabot)* Update dependabot configuration - ([936ad47](https://github.com/f-eld-ch/sitrep/commit/936ad470834f2a12f4d4138f5e562cc5a6ea9bed))
- *(deps)* Update to maplibre 4.5.2 ([#399](https://github.com/f-eld-ch/sitrep/issues/399)) - ([05b5f8c](https://github.com/f-eld-ch/sitrep/commit/05b5f8cfd504d1144ea991386dd7c1ebec9ecaea))
- *(deps)* Add vite 5.4.2 to resolutions - ([094b5ab](https://github.com/f-eld-ch/sitrep/commit/094b5abfa8244498cf254bdd1a093a47363c027e))
- *(deps)* Bump docker/build-push-action from 5 to 6 ([#389](https://github.com/f-eld-ch/sitrep/issues/389)) - ([65e3e2b](https://github.com/f-eld-ch/sitrep/commit/65e3e2b5f2596eabd4258e13abc145fff8e33ba6))
- *(deps)* Bump dayjs from 1.11.12 to 1.11.13 in /ui ([#391](https://github.com/f-eld-ch/sitrep/issues/391)) - ([ed03ba4](https://github.com/f-eld-ch/sitrep/commit/ed03ba488459cf4171fbad50a167c69cf318f3a7))
- *(deps)* Bump @watergis/maplibre-gl-export from 2.0.1 to 3.8.2 in /ui ([#382](https://github.com/f-eld-ch/sitrep/issues/382)) - ([8552298](https://github.com/f-eld-ch/sitrep/commit/855229851a2d1a85c64ac602326b6f7b82b42db1))
- *(deps)* Bump oauth2-proxy/oauth2-proxy from v7.5.1 to v7.6.0 ([#347](https://github.com/f-eld-ch/sitrep/issues/347)) - ([5d2d825](https://github.com/f-eld-ch/sitrep/commit/5d2d82514e8be5e433daee6466d5b5f6449776c3))
- *(deps)* Update yarn and easy dependencies ([#388](https://github.com/f-eld-ch/sitrep/issues/388)) - ([b127a15](https://github.com/f-eld-ch/sitrep/commit/b127a1554e6689ff21b915933ed9ffd8879ea4c2))
- *(deps)* Bump the npm_and_yarn group across 1 directory with 2 updates ([#368](https://github.com/f-eld-ch/sitrep/issues/368)) - ([e64e70d](https://github.com/f-eld-ch/sitrep/commit/e64e70dc06fce590d72f9806a82d473adff74e4d))


## [24.6.0](https://github.com/f-eld-ch/sitrep/compare/v24.2.3..v24.6.0) - 2024-05-28

### ⛰️  Features

- *(ui)* Enable DarkMode in UI ([#365](https://github.com/f-eld-ch/sitrep/issues/365)) - ([c0bdb9c](https://github.com/f-eld-ch/sitrep/commit/c0bdb9c11a8823d93ce4e8257fc5dfe758cef9e0))

### 🐛 Bug Fixes

- *(ui)* Adds missing autocomplete for email receiver details - ([beca908](https://github.com/f-eld-ch/sitrep/commit/beca9084247a2c91e1d1b1cc3e24bbbccc5d0ca0))

### ⚙️  Other

- *(deps)* Upgrade yarn and other dependencies ([#364](https://github.com/f-eld-ch/sitrep/issues/364)) - ([b7a31fc](https://github.com/f-eld-ch/sitrep/commit/b7a31fc608a829cb9e321516327265d2fd5fdaaf))
- *(deps)* Bump ejs from 3.1.8 to 3.1.10 in /ui ([#362](https://github.com/f-eld-ch/sitrep/issues/362)) - ([57913d5](https://github.com/f-eld-ch/sitrep/commit/57913d5883949429518f5c09369065e43c8662dd))
- *(deps)* Bump tar from 6.1.12 to 6.2.1 in /ui ([#360](https://github.com/f-eld-ch/sitrep/issues/360)) - ([ba7f979](https://github.com/f-eld-ch/sitrep/commit/ba7f97998970c60eddcab03d50182096faecbf0e))
- Update cleanup script - ([acf9dff](https://github.com/f-eld-ch/sitrep/commit/acf9dff8595e58fdd78ab14e779f23dbfca7117d))


## [24.2.3](https://github.com/f-eld-ch/sitrep/compare/v24.2.2..v24.2.3) - 2024-02-22

### ⛰️  Features

- *(map)* Improve icon text coloring and alignment ([#355](https://github.com/f-eld-ch/sitrep/issues/355)) - ([5a48958](https://github.com/f-eld-ch/sitrep/commit/5a4895844b3340f64ff59a0a5e87a2dfb7df3207))
- *(map)* Sync map to backend ([#354](https://github.com/f-eld-ch/sitrep/issues/354)) - ([f66d947](https://github.com/f-eld-ch/sitrep/commit/f66d947b22b0b5fbb9d6320d42be675e61624746))

### 🐛 Bug Fixes

- *(graphql)* Fix camelCase error in updateIncident mutation - ([f9a9314](https://github.com/f-eld-ch/sitrep/commit/f9a9314e844156e5a8c5ebe06980d40aa81f65a2))


## [24.2.2](https://github.com/f-eld-ch/sitrep/compare/v24.2.1..v24.2.2) - 2024-02-21

### ⛰️  Features

- Feat_better incident name - ([4ffc6f9](https://github.com/f-eld-ch/sitrep/commit/4ffc6f9038cc1371a77764cfd9925515e1db5ffd))

### ⚙️  Other

- *(deps)* Bump ip from 2.0.0 to 2.0.1 in /ui ([#351](https://github.com/f-eld-ch/sitrep/issues/351)) - ([e1e13b5](https://github.com/f-eld-ch/sitrep/commit/e1e13b59e23c2e99c0102a7286181dac4903ad71))


## [24.2.1](https://github.com/f-eld-ch/sitrep/compare/v24.2.0..v24.2.1) - 2024-02-20

### ⛰️  Features

- *(hasura)* Update hasura to v2.37.0-ce ([#343](https://github.com/f-eld-ch/sitrep/issues/343)) - ([be245c2](https://github.com/f-eld-ch/sitrep/commit/be245c2a214a2bc1c12490737c3a3cedbc08956f))
- *(journal)* Make autoscroll feed conditional - ([7e89ca4](https://github.com/f-eld-ch/sitrep/commit/7e89ca46b980c75fa0c465a16aeb1cd171792a6b))
- *(journal)* Scroll to top in feed on new messages - ([06c14df](https://github.com/f-eld-ch/sitrep/commit/06c14df8de15079df65f5d5bf4bb18a6c7121397))
- *(map)* Add custom style with B612 fonts to map ([#346](https://github.com/f-eld-ch/sitrep/issues/346)) - ([1111007](https://github.com/f-eld-ch/sitrep/commit/111100769ff1593943befae2d5cde9a7d91140f3))
- *(map)* Set initial bounding box of map - ([71e8bd1](https://github.com/f-eld-ch/sitrep/commit/71e8bd1dd1da5a3c677eecd833e5003f580d82e0))
- *(map)* Adds icon rotation lock - ([a6a00a1](https://github.com/f-eld-ch/sitrep/commit/a6a00a128685effa1df5b81922a9079bda1baacb))
- *(map)* Improve feature name editor selection - ([07f8a3b](https://github.com/f-eld-ch/sitrep/commit/07f8a3b6caac856ca355a0df038899658942c816))
- *(map)* Improve map drawing - ([f66ff47](https://github.com/f-eld-ch/sitrep/commit/f66ff471d7362e23dd76e408ba19b8eaeca65ab4))
- *(map)* Improve icon drawing mode - ([f072f51](https://github.com/f-eld-ch/sitrep/commit/f072f5182e21deb8167e6608472ad1e225a6fe5f))
- *(map)* Adds new icon controllers - ([ec4fee5](https://github.com/f-eld-ch/sitrep/commit/ec4fee54b5a7c60355f57c7931ab02723d15b7d8))
- *(map)* Rework layer enrichment - ([0277fcf](https://github.com/f-eld-ch/sitrep/commit/0277fcf71079af8e1a5f09080a5e31f768f5b87b))
- *(map)* Enrich LineString start/endpoints - ([8314580](https://github.com/f-eld-ch/sitrep/commit/831458091594882c33e6415f949903993120ad8b))
- *(service-worker)* Add new service worker configuration - ([9effb2c](https://github.com/f-eld-ch/sitrep/commit/9effb2c48f2a9fa725304e2f3422f4d9fb45f01a))
- *(translation)* Translations update from Hosted Weblate ([#334](https://github.com/f-eld-ch/sitrep/issues/334)) - ([f2f6663](https://github.com/f-eld-ch/sitrep/commit/f2f666313155bca7a48f9e27d1aeea044d7f69e4))
- *(ui)* Add dedicated Login screen - ([b567ff1](https://github.com/f-eld-ch/sitrep/commit/b567ff13897def23dcbbfd2f90a0ef58b3fa45b9))
- *(ui)* Replace favicon - ([7643950](https://github.com/f-eld-ch/sitrep/commit/76439501b83d8d6eccc18253ed4ef9991108a32f))
- *(ui)* Change logo and footer styling - ([ede3612](https://github.com/f-eld-ch/sitrep/commit/ede361204ef04b550273347f7c89569f1e82b466))
- *(ui)* Adds clock to navbar - ([9647a8a](https://github.com/f-eld-ch/sitrep/commit/9647a8a6e1f2e9621ac8badd6ee47be579079c42))
- *(ui)* Switch to B612 font for better readability - ([d41b66d](https://github.com/f-eld-ch/sitrep/commit/d41b66dda62640d6fe7864eee5f894138ac6966c))
- Cleanup githooks - ([c9831ad](https://github.com/f-eld-ch/sitrep/commit/c9831ada7543d55f999be12e2234a8150bb33722))
- Cleanup Hasura related files and move in individual subfolder ([#342](https://github.com/f-eld-ch/sitrep/issues/342)) - ([2f57e1c](https://github.com/f-eld-ch/sitrep/commit/2f57e1c637d1bc197c510f42a4f2b7bd2dabcdc2))
- Migrate CRA to vite ([#341](https://github.com/f-eld-ch/sitrep/issues/341)) - ([30b8716](https://github.com/f-eld-ch/sitrep/commit/30b8716f6efe30d255f7e31c52e2fccc97450b3f))
- Move ui to ui folder ([#340](https://github.com/f-eld-ch/sitrep/issues/340)) - ([6c550a8](https://github.com/f-eld-ch/sitrep/commit/6c550a83446388e7a904f89c8267d8405ad0080e))
- Activate service worker and switch to browserrouter - ([5467b48](https://github.com/f-eld-ch/sitrep/commit/5467b487d9026736e4315871791046fead44d876))
- Add initial version of CSP and refactor some inline styling - ([62f76e8](https://github.com/f-eld-ch/sitrep/commit/62f76e83e0a3529d120bcd5181867d6ed5990118))

### 🐛 Bug Fixes

- *(deps)* Update dependencies and fix minor eslint errors - ([a454d71](https://github.com/f-eld-ch/sitrep/commit/a454d7155e8cddb44b0b7193feadbfd53bde607d))
- *(deps)* Relock dependencies - ([1d3ca52](https://github.com/f-eld-ch/sitrep/commit/1d3ca52a7734e2e40121ec290f38300003cdbbe0))
- *(map)* Fix fonts on drawing layer - ([9e1c110](https://github.com/f-eld-ch/sitrep/commit/9e1c1105c92b65f88462dc732b2d784d6ca5bc5a))
- *(map)* Improve scaling of polygon fill pattern - ([d07765e](https://github.com/f-eld-ch/sitrep/commit/d07765eacd4333595a547ceb55e237307ac9631e))
- *(map)* Cleanup unused style layers - ([64d0a4f](https://github.com/f-eld-ch/sitrep/commit/64d0a4f83851f49584df65f6a6a5e378b1e44d42))
- *(map)* Downgrade maplibre-gl to v2 as it casuses some issues with v3 - ([f0b788c](https://github.com/f-eld-ch/sitrep/commit/f0b788c6f7156bd027c7ae6fb22522489bd223b2))
- *(sw)* Switch to prompt based update - ([0781264](https://github.com/f-eld-ch/sitrep/commit/0781264d6752eb2f9e39b8a928a4ea16f0a16027))
- *(sw)* Add navigateFallbackDenylist for oauth2 and api - ([d8ee779](https://github.com/f-eld-ch/sitrep/commit/d8ee7790d9d009211365f0633f89eaa995a97b92))
- *(ui)* Adjust styling of clock in Navbar - ([e105c4c](https://github.com/f-eld-ch/sitrep/commit/e105c4cab92f8ec2dbd7dfd8339c5c040d52d06a))
- Properly inject version information during build - ([0f182a4](https://github.com/f-eld-ch/sitrep/commit/0f182a4f1800d097b0e2232e730c58a44fa14a53))
- Fix cicd docker build - ([c68168e](https://github.com/f-eld-ch/sitrep/commit/c68168eac4a3af451f71dd1f085e004bf581e412))
- Package.json & yarn.lock to reduce vulnerabilities ([#270](https://github.com/f-eld-ch/sitrep/issues/270)) - ([b4271d6](https://github.com/f-eld-ch/sitrep/commit/b4271d67eb42a7f6d214eb8fa941b1c0baac18ca))
- Properly lock dependencyies on their minor version - ([1b74758](https://github.com/f-eld-ch/sitrep/commit/1b7475865c12e18a4cb2b83af3feb19dfa680aab))
- Fix workflow - ([a9e4850](https://github.com/f-eld-ch/sitrep/commit/a9e48505789e6c47bf0ce82c633a97ffe6717a32))
- Fix docker build for new yarn version - ([8afa6c4](https://github.com/f-eld-ch/sitrep/commit/8afa6c4de968681e86eca6f36d47781f87ec99a3))
- Adds migration to add other enum for medium - ([8a19b4e](https://github.com/f-eld-ch/sitrep/commit/8a19b4e2a435293a5b1d362f367dfcfde5906e66))
- Use proper info in user navbar - ([ac356f2](https://github.com/f-eld-ch/sitrep/commit/ac356f26df61a7b1d53c5d3191a1a0681a8cc9eb))
- Adds migration to add other enum for medium - ([8555f52](https://github.com/f-eld-ch/sitrep/commit/8555f52d5f19c240983b1108ee1eab320c2fe19b))
- Use proper info in user navbar - ([e94401b](https://github.com/f-eld-ch/sitrep/commit/e94401b2d7d420a087784af4534d8cef6aaed70a))
- Add polling for Incident and Journal list - ([255ce66](https://github.com/f-eld-ch/sitrep/commit/255ce6679fa736a11cb1b5dc701c78d2cfe9f1d7))
- Hide unfinished task module - ([b67a6f6](https://github.com/f-eld-ch/sitrep/commit/b67a6f6aec9ac98938e76504f2c878dd048429c5))
- Replace BrowserRouter with Hashrouter - ([6c8a55e](https://github.com/f-eld-ch/sitrep/commit/6c8a55e73d99b7b0793ee264cd0ee7e47f41865e))
- Improve triage view visually - ([2f89798](https://github.com/f-eld-ch/sitrep/commit/2f897981ad78824e2eeec460099503f140badf86))
- Fix version navbar - ([0b38ca3](https://github.com/f-eld-ch/sitrep/commit/0b38ca3256b69daeb10b6656154417b206bbae4d))
- Fix divisions permissions - ([ed3e992](https://github.com/f-eld-ch/sitrep/commit/ed3e992c9dafaa486113c3bf43f1bb2ae51d2a5b))
- Fix divisions permissions for viewer - ([f3652ca](https://github.com/f-eld-ch/sitrep/commit/f3652ca1c074841af2d9da4d9a1582d72b235031))
- Fix polygon styling - ([042bc7b](https://github.com/f-eld-ch/sitrep/commit/042bc7b37bd3925d436782e93669d68afe4d8dd5))
- Fix polygon fill for Einsatzraum and Schadengebiet - ([eeb644b](https://github.com/f-eld-ch/sitrep/commit/eeb644b069219164270627431a03e4157e6b5fc8))
- Fix map drawing feature detail editor - ([def1e24](https://github.com/f-eld-ch/sitrep/commit/def1e24ccee13dfbfcbc4857f4eab90bf43c0af3))
- Fix uppercase/lowercase typos - ([46bf567](https://github.com/f-eld-ch/sitrep/commit/46bf567cd39c265a48db2fc6559830fb61f470b6))
- Fix feature combination and improve pattern styling - ([257e381](https://github.com/f-eld-ch/sitrep/commit/257e381f151cb6975b1a12565e92e673a6f3a324))
- Fix icon rotation assignment - ([6d7776a](https://github.com/f-eld-ch/sitrep/commit/6d7776af12532cc811b2cb9d5304c170de510161))
- Fix editor reducer to be pure - ([693d321](https://github.com/f-eld-ch/sitrep/commit/693d321e85ffe87f103e5b80f0b5d2a6d91badae))
- Fix Editor handling media types - ([e5e2f7b](https://github.com/f-eld-ch/sitrep/commit/e5e2f7bb5434de72379803d9bd5906b0b819f835))
- Fix hasura naming convention issues - ([f26ca40](https://github.com/f-eld-ch/sitrep/commit/f26ca40dec5d8c93463b18c9bad1005ab7bad752))
- Fix gap issue with Message List - ([c425357](https://github.com/f-eld-ch/sitrep/commit/c425357c9a43f214823dd0caad17c4541d37395c))
- Fix NavBar - ([1be0747](https://github.com/f-eld-ch/sitrep/commit/1be074753cc544ba586a1cd804f132669e5cf8d8))
- Fix some capitalization issues from translation - ([dfcb6db](https://github.com/f-eld-ch/sitrep/commit/dfcb6db12afd40064d7c7796af9f30ed72e91a2c))
- Fix remaining translation error - ([f9cf55e](https://github.com/f-eld-ch/sitrep/commit/f9cf55ee10694a964efc9d8d64a487b85e6ae7db))
- Fix some translations - ([3b8f874](https://github.com/f-eld-ch/sitrep/commit/3b8f874d47c93b6847862a75b9221de81e767c39))
- Fix vulnerabilities - ([6556dbe](https://github.com/f-eld-ch/sitrep/commit/6556dbedcb7b8456db004332c1c57df10c5b477a))
- Fix version - ([783df5f](https://github.com/f-eld-ch/sitrep/commit/783df5fc4d26f8f1b36bb4f0c3ad2f01c11d6573))
- Fix revisions - ([3d0930c](https://github.com/f-eld-ch/sitrep/commit/3d0930cc0cbb9ff912b5657b221f54ca8cbc32d6))
- Fix docker build - ([2bd2048](https://github.com/f-eld-ch/sitrep/commit/2bd2048e1a488d8dba97da4d016aa2e2e6c0e22b))
- Fix docker build - ([b4d3337](https://github.com/f-eld-ch/sitrep/commit/b4d3337527a9e0756d4a9b9eae30431b7938ebc7))
- Fix version handling - ([67ddd3d](https://github.com/f-eld-ch/sitrep/commit/67ddd3dd391e112df7dc83af6d1306a0ae3c2311))
- Fix incident editing - ([1737b82](https://github.com/f-eld-ch/sitrep/commit/1737b821392eb3e18693951118582a09da03cbbd))
- Fix navbar on top - ([1f10e9a](https://github.com/f-eld-ch/sitrep/commit/1f10e9ab4868b86bc79afccac79396b7603113aa))
- Fix tests - ([130e769](https://github.com/f-eld-ch/sitrep/commit/130e76985beef300019748b573ad65d0d2e49fb5))
- Fix wrong trigger on journals - ([31864ba](https://github.com/f-eld-ch/sitrep/commit/31864ba2b8335a55f6b3d2bfe9b8098e4e0b0607))
- Fix users trigger - ([9151461](https://github.com/f-eld-ch/sitrep/commit/9151461d34df3c487efa0b6f4aa818206f40c5b9))
- Fix message permissions - ([e862119](https://github.com/f-eld-ch/sitrep/commit/e862119bedadf1d4d1979ac8da6493552c02df19))
- Fix image name in docker workflow - ([6735a13](https://github.com/f-eld-ch/sitrep/commit/6735a1310088cd67e86be967bee6afabd589fc14))
- Fix moreinfo triage_status in migrations - ([69de56d](https://github.com/f-eld-ch/sitrep/commit/69de56d56174882d03e9b61b4c65d4761f8e7e9a))
- Package.json & yarn.lock to reduce vulnerabilities - ([0c21582](https://github.com/f-eld-ch/sitrep/commit/0c215823e2e3c816bedf20a74149e101871077c1))
- Upgrade lodash from 4.17.20 to 4.17.21 - ([30fd7e7](https://github.com/f-eld-ch/sitrep/commit/30fd7e76d5ead6570376faed933e798dfc1802d1))
- Upgrade bulma from 0.9.2 to 0.9.3 - ([e012065](https://github.com/f-eld-ch/sitrep/commit/e012065f8f658d1546c947d4988b1d52b3b9dc97))
- Upgrade multiple dependencies with Snyk - ([8231e26](https://github.com/f-eld-ch/sitrep/commit/8231e26ff13f96a3f76bd199afebbc0efe92a8d1))
- Upgrade @apollo/client from 3.5.7 to 3.5.8 - ([eb560d0](https://github.com/f-eld-ch/sitrep/commit/eb560d0fc6c922e522bcf1bcdb342582cfc5227a))
- Upgrade web-vitals from 1.1.0 to 1.1.2 - ([6bf0fe7](https://github.com/f-eld-ch/sitrep/commit/6bf0fe7fe7bfc0e6e12270984d2c9e55ef1726ee))
- Upgrade @testing-library/react from 11.2.5 to 11.2.7 - ([df04afa](https://github.com/f-eld-ch/sitrep/commit/df04afacaa0ffb8e36ae129d8e18b5b31c68a89e))
- Upgrade classnames from 2.2.6 to 2.3.1 - ([9844f6e](https://github.com/f-eld-ch/sitrep/commit/9844f6e9e475cf9d0cea5adcdd7808f354b6d388))
- Upgrade react-router-dom from 5.2.0 to 5.3.0 - ([155e5c8](https://github.com/f-eld-ch/sitrep/commit/155e5c8c029cfa12d978df953bb86ffcb2c151ac))
- Upgrade multiple dependencies with Snyk - ([3fd3e5e](https://github.com/f-eld-ch/sitrep/commit/3fd3e5e200092c1b6ff3f1e6a46ddf029a8457a7))
- Upgrade @types/node from 14.18.5 to 14.18.9 - ([f654ad2](https://github.com/f-eld-ch/sitrep/commit/f654ad25f7c8016133627082786ead0eae68f594))
- Upgrade @testing-library/user-event from 12.7.1 to 12.8.3 - ([a41a41e](https://github.com/f-eld-ch/sitrep/commit/a41a41ee8345eb20c01d8b97e808850f25b517e3))
- Upgrade @testing-library/jest-dom from 5.11.9 to 5.16.1 - ([8f20b83](https://github.com/f-eld-ch/sitrep/commit/8f20b83dd4dc7a1286433e4d3a1704d82d4c1145))
- Upgrade graphql from 15.5.0 to 15.8.0 - ([1b8e2ae](https://github.com/f-eld-ch/sitrep/commit/1b8e2ae433b1069638d6746d75c021fe4aa2ee98))
- Upgrade @types/jest from 26.0.20 to 26.0.24 - ([31df133](https://github.com/f-eld-ch/sitrep/commit/31df133b2553922338ed3c2ef412853396b4bcc5))
- Upgrade dayjs from 1.10.4 to 1.10.7 - ([79d5cc1](https://github.com/f-eld-ch/sitrep/commit/79d5cc139aac3528f432581bb90970da908b0ba7))
- Upgrade typescript from 4.1.5 to 4.5.4 - ([1c5e7c7](https://github.com/f-eld-ch/sitrep/commit/1c5e7c79dab5f5ed0325e6fd666581c4644e0dea))
- Upgrade @types/react from 17.0.2 to 17.0.37 - ([3ff8437](https://github.com/f-eld-ch/sitrep/commit/3ff8437fafffd52df0680b4015a4faf4f8c734b6))
- Upgrade @types/node from 14.14.28 to 14.18.2 - ([84e7b6b](https://github.com/f-eld-ch/sitrep/commit/84e7b6b4aa24bdabe30c782ed350757ec5afaa45))
- Upgrade @types/react-dom from 17.0.1 to 17.0.11 - ([faefaa9](https://github.com/f-eld-ch/sitrep/commit/faefaa90c740dd6b55826db9fd03ae849428c94e))
- Upgrade @apollo/client from 3.3.11 to 3.5.6 - ([3cd66de](https://github.com/f-eld-ch/sitrep/commit/3cd66dea494c81492ee2391892cfbe05d9be34ee))

### 🚜 Refactor

- Refactor editor components and introduce other medium - ([aa2d031](https://github.com/f-eld-ch/sitrep/commit/aa2d0310b3ce42dcc9ff1b16e1f9fe235f6d061d))
- Refactor Journal editor with reducer pattern

Details:
* this is preparation work for supporting several distinct editors for
  the Medium (Phone, Email, Radio, etc).
* The Editor parent component is creating and managing the state with
  the use of a state,dispatch context.
* The child objects, i.e. the radioInput form may reuse the context with
  the state and use the dispatch function to dispatch input state change
  events. - ([1c66a5d](https://github.com/f-eld-ch/sitrep/commit/1c66a5dfdc19a4c3ab5774ab6fe6b1ef2f325b80))

### 📚 Documentation

- Add example how to run with local dex IDP - ([7097be4](https://github.com/f-eld-ch/sitrep/commit/7097be426b7f1d71de785c1aecbba48911df2045))
- Add note for weblate - ([4912b33](https://github.com/f-eld-ch/sitrep/commit/4912b336c9df067276866f26c11926d81ac17a2d))

### ⚙️  Other

- *(cicd)* Update github workflows - ([b143f69](https://github.com/f-eld-ch/sitrep/commit/b143f6983e00da4d55185907d1cfd39e02a5606b))
- *(dependabot)* Update dependabot configuration - ([3f2666e](https://github.com/f-eld-ch/sitrep/commit/3f2666e4bd544d2af71e947affd9af75a936a3d3))
- *(dependabot)* Update dependabot configuration - ([87a855f](https://github.com/f-eld-ch/sitrep/commit/87a855fc0f7b2a22139f0cd12ba1a1502c66e5b3))
- *(deps)* Update version - ([82780c8](https://github.com/f-eld-ch/sitrep/commit/82780c8d874a25a919f5f7482261f55ca43b92cd))
- *(deps)* Update to react 18 - ([abdf046](https://github.com/f-eld-ch/sitrep/commit/abdf04611a912db4391d36818b173c633d749f3c))
- *(deps)* Update i18next, usehooks-ts and @types/node - ([001f555](https://github.com/f-eld-ch/sitrep/commit/001f5557ed542cef970ec94bffef06990e89fb17))
- *(deps)* Bump react-i18next from 12.3.1 to 14.0.0 ([#315](https://github.com/f-eld-ch/sitrep/issues/315)) - ([f5eca30](https://github.com/f-eld-ch/sitrep/commit/f5eca3076b06233427d079751a3290cf663fc433))
- *(deps)* Bump @adobe/css-tools from 4.3.1 to 4.3.2 ([#309](https://github.com/f-eld-ch/sitrep/issues/309)) - ([106ccd2](https://github.com/f-eld-ch/sitrep/commit/106ccd28960a60d2c701d13cb3fcfae62dd198f0))
- *(deps)* Bump follow-redirects from 1.15.2 to 1.15.4 ([#319](https://github.com/f-eld-ch/sitrep/issues/319)) - ([f7d24bf](https://github.com/f-eld-ch/sitrep/commit/f7d24bf07b9c32351115e3a7fecee99c305a4f41))
- *(deps)* Bump @apollo/client from 3.8.6 to 3.8.9 ([#320](https://github.com/f-eld-ch/sitrep/issues/320)) - ([ed4053b](https://github.com/f-eld-ch/sitrep/commit/ed4053b4e4c30193df9da969582f0d69fd1cc402))
- *(deps)* Bump @babel/traverse from 7.20.1 to 7.23.2 ([#277](https://github.com/f-eld-ch/sitrep/issues/277)) - ([d816924](https://github.com/f-eld-ch/sitrep/commit/d8169243be7666ce774d370cfff239de35f24744))
- *(deps)* Bump oauth2-proxy/oauth2-proxy from v7.5.0 to v7.5.1 ([#272](https://github.com/f-eld-ch/sitrep/issues/272)) - ([f5bd70a](https://github.com/f-eld-ch/sitrep/commit/f5bd70a71d947445093dfe76e4444085649c0ac9))
- *(deps)* Bump @testing-library/dom from 9.3.1 to 9.3.3 ([#267](https://github.com/f-eld-ch/sitrep/issues/267)) - ([45bb1ce](https://github.com/f-eld-ch/sitrep/commit/45bb1ce540106b076275cd8a97c5641febac9902))
- *(deps)* Bump dayjs from 1.11.8 to 1.11.10 ([#271](https://github.com/f-eld-ch/sitrep/issues/271)) - ([a791a3a](https://github.com/f-eld-ch/sitrep/commit/a791a3a54f54b467e6cbfdcbe8690e65b95da535))
- *(deps)* Bump @apollo/client from 3.8.1 to 3.8.6 ([#275](https://github.com/f-eld-ch/sitrep/issues/275)) - ([de8a424](https://github.com/f-eld-ch/sitrep/commit/de8a424eaae2e939158f19124285c05bbd866d11))
- *(deps)* Bump oauth2-proxy/oauth2-proxy from v7.4.0 to v7.5.0 ([#258](https://github.com/f-eld-ch/sitrep/issues/258)) - ([9417226](https://github.com/f-eld-ch/sitrep/commit/941722641193e4199d4f24d363a76d1100a2ea0b))
- *(deps)* Bump @svgr/webpack from 6.5.1 to 8.1.0 ([#255](https://github.com/f-eld-ch/sitrep/issues/255)) - ([86592ce](https://github.com/f-eld-ch/sitrep/commit/86592ce300d9e65bcd17db074168b89c38edfeea))
- *(deps)* Bump @watergis/mapbox-gl-export from 1.2.21 to 1.2.22 ([#256](https://github.com/f-eld-ch/sitrep/issues/256)) - ([9353956](https://github.com/f-eld-ch/sitrep/commit/9353956e2eb66267852c2726a0dd85e50dbe35b8))
- *(deps)* Bump react-router-dom from 6.11.0 to 6.15.0 ([#257](https://github.com/f-eld-ch/sitrep/issues/257)) - ([d060f7b](https://github.com/f-eld-ch/sitrep/commit/d060f7b9d27538977fb4ea5b4c7dc20fbea44f6b))
- *(deps)* Bump @testing-library/dom from 9.3.0 to 9.3.1 ([#250](https://github.com/f-eld-ch/sitrep/issues/250)) - ([7ca3184](https://github.com/f-eld-ch/sitrep/commit/7ca3184fe38edb607a85a6aabec2dde89f5663e4))
- *(deps)* Bump @apollo/client from 3.7.7 to 3.8.1 ([#252](https://github.com/f-eld-ch/sitrep/issues/252)) - ([39a1c93](https://github.com/f-eld-ch/sitrep/commit/39a1c93bd88f30c90793a37bb7d071f081134946))
- *(deps)* Bump i18next-browser-languagedetector from 7.0.1 to 7.1.0 ([#247](https://github.com/f-eld-ch/sitrep/issues/247)) - ([5913d91](https://github.com/f-eld-ch/sitrep/commit/5913d919bef044c7b39a253893a22b7adc1dbfab))
- *(deps)* Bump @fortawesome/free-regular-svg-icons ([#240](https://github.com/f-eld-ch/sitrep/issues/240)) - ([5888725](https://github.com/f-eld-ch/sitrep/commit/5888725d820c2b334d0c880105fda8ea45a75171))
- *(deps)* Update dependencies - ([558b9d4](https://github.com/f-eld-ch/sitrep/commit/558b9d4e7bdaf60766bd2966c8408025df0c4c83))
- *(deps)* Update semver to fix vulnerability - ([84c15d4](https://github.com/f-eld-ch/sitrep/commit/84c15d40fbbaa4aae57cf4c2da588cea1d2320e8))
- *(deps)* Bump @fortawesome/free-solid-svg-icons from 6.4.0 to 6.4.2 ([#244](https://github.com/f-eld-ch/sitrep/issues/244)) - ([d176a83](https://github.com/f-eld-ch/sitrep/commit/d176a83364450dda89081550d6a406cca5aa7362))
- *(deps)* Bump eslint from 8.41.0 to 8.48.0 ([#246](https://github.com/f-eld-ch/sitrep/issues/246)) - ([3474ce4](https://github.com/f-eld-ch/sitrep/commit/3474ce4dd3f287adc4f95f112faab058a8a49c93))
- *(deps)* Bump @fortawesome/fontawesome-svg-core from 6.4.0 to 6.4.2 ([#243](https://github.com/f-eld-ch/sitrep/issues/243)) - ([5a979f1](https://github.com/f-eld-ch/sitrep/commit/5a979f16f989b15fdefc0ecfff85ba964afff0c8))
- *(deps)* Bump graphql from 16.6.0 to 16.8.0 ([#245](https://github.com/f-eld-ch/sitrep/issues/245)) - ([4c1d4a2](https://github.com/f-eld-ch/sitrep/commit/4c1d4a2c23e257858bd25acae3d6cfecd191fd49))
- *(deps)* Bump @typescript-eslint/parser from 6.2.0 to 6.3.0 ([#236](https://github.com/f-eld-ch/sitrep/issues/236)) - ([07710e6](https://github.com/f-eld-ch/sitrep/commit/07710e639a3688cfab1a0a931e4ef059b6ae0363))
- *(deps)* Bump library/node from 18 to 20 ([#207](https://github.com/f-eld-ch/sitrep/issues/207)) - ([8a663d3](https://github.com/f-eld-ch/sitrep/commit/8a663d341f0d385fab4923b61e57cf3e9f96ec03))
- *(deps)* Bump tough-cookie from 4.1.2 to 4.1.3 ([#220](https://github.com/f-eld-ch/sitrep/issues/220)) - ([7128012](https://github.com/f-eld-ch/sitrep/commit/7128012dffc66e67d8f0da0a029579953f58c8ea))
- *(deps)* Bump react-i18next from 12.1.4 to 12.3.1 ([#208](https://github.com/f-eld-ch/sitrep/issues/208)) - ([a72c1cc](https://github.com/f-eld-ch/sitrep/commit/a72c1cc29279aee676fd41740556c4063586d8ed))
- *(deps)* Bump semver from 6.3.0 to 6.3.1 ([#225](https://github.com/f-eld-ch/sitrep/issues/225)) - ([fe2cb24](https://github.com/f-eld-ch/sitrep/commit/fe2cb243562f8ac4c1563f0a7e0dee40ef0c266b))
- *(deps)* Bump i18next from 22.4.9 to 23.2.11 ([#226](https://github.com/f-eld-ch/sitrep/issues/226)) - ([150ddba](https://github.com/f-eld-ch/sitrep/commit/150ddba2004504eb5bceace1b26523a6338b8e2f))
- *(deps)* Bump word-wrap from 1.2.3 to 1.2.4 ([#228](https://github.com/f-eld-ch/sitrep/issues/228)) - ([f624f72](https://github.com/f-eld-ch/sitrep/commit/f624f7241b14f689130ccfadaba999f702f8d9c0))
- *(deps)* Bump @typescript-eslint/parser from 5.59.9 to 6.2.0 ([#229](https://github.com/f-eld-ch/sitrep/issues/229)) - ([29fee63](https://github.com/f-eld-ch/sitrep/commit/29fee634ef03a5b43732b5606b9d5d364bcaec4f))
- *(deps)* Bump maplibre-gl from 2.4.0 to 3.2.1 ([#230](https://github.com/f-eld-ch/sitrep/issues/230)) - ([7f6bec9](https://github.com/f-eld-ch/sitrep/commit/7f6bec93f584579546b94f1711936e6aa22431cb))
- *(deps)* Bump dayjs from 1.11.7 to 1.11.8 ([#202](https://github.com/f-eld-ch/sitrep/issues/202)) - ([f24f7c7](https://github.com/f-eld-ch/sitrep/commit/f24f7c79ae53d4df5d98a173a1763b7bbde5b8c3))
- *(deps)* Bump web-vitals from 3.3.1 to 3.3.2 ([#203](https://github.com/f-eld-ch/sitrep/issues/203)) - ([97e9807](https://github.com/f-eld-ch/sitrep/commit/97e980763c50d79dbe38c1423e39c0a3ced472eb))
- *(deps)* Bump @typescript-eslint/parser from 5.59.8 to 5.59.9 ([#205](https://github.com/f-eld-ch/sitrep/issues/205)) - ([f8fc81f](https://github.com/f-eld-ch/sitrep/commit/f8fc81fec642a0be3e59221af7f7ad7cc00a59bc))
- *(deps)* Bump @fortawesome/free-solid-svg-icons from 6.2.1 to 6.4.0 ([#198](https://github.com/f-eld-ch/sitrep/issues/198)) - ([f0bc3db](https://github.com/f-eld-ch/sitrep/commit/f0bc3dbdb16ad34b7f3174969185863e894c617c))
- *(deps)* Bump react-markdown from 8.0.5 to 8.0.7 ([#197](https://github.com/f-eld-ch/sitrep/issues/197)) - ([4d287f1](https://github.com/f-eld-ch/sitrep/commit/4d287f11b8c2f1c7b51118c9f0c2dbdab6a0853f))
- *(deps)* Bump web-vitals from 3.1.1 to 3.3.1 ([#186](https://github.com/f-eld-ch/sitrep/issues/186)) - ([a28219b](https://github.com/f-eld-ch/sitrep/commit/a28219b9ab3e35ca5fdd3c71e15daca82aacb55d))
- *(deps)* Bump @fortawesome/free-regular-svg-icons ([#192](https://github.com/f-eld-ch/sitrep/issues/192)) - ([e110d66](https://github.com/f-eld-ch/sitrep/commit/e110d66d42fe54bb6e6e114f8f398a7432c5d8d5))
- *(deps)* Bump react-router-dom from 6.8.0 to 6.11.0 ([#193](https://github.com/f-eld-ch/sitrep/issues/193)) - ([723b547](https://github.com/f-eld-ch/sitrep/commit/723b5470fb3e77592f8291bcc8949faae4c8df88))
- *(deps)* Bump react-map-gl from 7.0.21 to 7.0.23 - ([032ffef](https://github.com/f-eld-ch/sitrep/commit/032ffef33566a731af9a9fb810d3e593e41dfcaf))
- *(deps)* Bump library/node from 19 to 20 - ([b005e13](https://github.com/f-eld-ch/sitrep/commit/b005e1385401368fc993f5def5b966ebbf4d8a64))
- *(deps)* Bump @fortawesome/fontawesome-svg-core from 6.2.1 to 6.4.0 ([#180](https://github.com/f-eld-ch/sitrep/issues/180)) - ([957f45f](https://github.com/f-eld-ch/sitrep/commit/957f45f399382786a8e04c5cc8811b9c59072e34))
- *(deps)* Bump webpack from 5.75.0 to 5.76.1 ([#175](https://github.com/f-eld-ch/sitrep/issues/175)) - ([d6a5cd6](https://github.com/f-eld-ch/sitrep/commit/d6a5cd650edf479747bcabb6b16760f736b09811))
- *(deps)* Bump @mapbox/mapbox-gl-draw from 1.3.0 to 1.4.1 ([#166](https://github.com/f-eld-ch/sitrep/issues/166)) - ([a6ecfea](https://github.com/f-eld-ch/sitrep/commit/a6ecfead4374efe8f5e13173b086f14206d2374d))
- *(deps)* Bump @apollo/client from 3.7.5 to 3.7.7 - ([408e637](https://github.com/f-eld-ch/sitrep/commit/408e637e0acfbd305b5bcddbd0fe106beacb5eca))
- *(deps)* Bump @apollo/client from 3.7.4 to 3.7.5 ([#154](https://github.com/f-eld-ch/sitrep/issues/154)) - ([431c012](https://github.com/f-eld-ch/sitrep/commit/431c0123db302d7c27b8919b7b89b84ee8ddd106))
- *(deps)* Bump react-router-dom from 6.4.3 to 6.8.0 ([#153](https://github.com/f-eld-ch/sitrep/issues/153)) - ([b710d3d](https://github.com/f-eld-ch/sitrep/commit/b710d3d528d53a96bea0dd8a5e1a273e949961f8))
- *(deps)* Bump web-vitals from 3.1.0 to 3.1.1 ([#151](https://github.com/f-eld-ch/sitrep/issues/151)) - ([00f420a](https://github.com/f-eld-ch/sitrep/commit/00f420a1ddcccfc7829760b8c2cc1aa9191cbdb4))
- *(deps)* Bump react-i18next from 12.0.0 to 12.1.4 ([#147](https://github.com/f-eld-ch/sitrep/issues/147)) - ([c573d21](https://github.com/f-eld-ch/sitrep/commit/c573d2171241104d5126efaf0a941069d27b994f))
- *(deps)* Bump react-markdown from 8.0.4 to 8.0.5 ([#145](https://github.com/f-eld-ch/sitrep/issues/145)) - ([0c13b23](https://github.com/f-eld-ch/sitrep/commit/0c13b239be22b2971ea96b5ef9937446a4333efd))
- *(deps)* Bump i18next from 22.0.6 to 22.4.9 ([#148](https://github.com/f-eld-ch/sitrep/issues/148)) - ([5c4ca84](https://github.com/f-eld-ch/sitrep/commit/5c4ca841f6c882085b7a2857f6cfd5f82ac0e674))
- *(deps)* Bump react-map-gl from 7.0.19 to 7.0.21 ([#143](https://github.com/f-eld-ch/sitrep/issues/143)) - ([d94eeb4](https://github.com/f-eld-ch/sitrep/commit/d94eeb4d7b835a709c2c075f6e8084ccb4eeebbb))
- *(deps)* Bump @apollo/client from 3.7.1 to 3.7.4 ([#142](https://github.com/f-eld-ch/sitrep/issues/142)) - ([755309a](https://github.com/f-eld-ch/sitrep/commit/755309a392665b86c998baa26d9d85848b827dfb))
- *(deps)* Bump dayjs from 1.11.6 to 1.11.7 ([#140](https://github.com/f-eld-ch/sitrep/issues/140)) - ([78b1ac5](https://github.com/f-eld-ch/sitrep/commit/78b1ac52595cc86534b693c62508f03d6faf6577))
- *(deps)* Bump json5 from 1.0.1 to 1.0.2 - ([a0fdf2e](https://github.com/f-eld-ch/sitrep/commit/a0fdf2e9305439ce2e7383153b595b6429b8e2c9))
- *(deps)* Bump react-markdown from 8.0.3 to 8.0.4 - ([5d6c141](https://github.com/f-eld-ch/sitrep/commit/5d6c14172c57facdadccd31db85df11c0e32a8bf))
- *(deps)* Update i18next from 22.0.5 to 22.0.6 - ([b1bf8b4](https://github.com/f-eld-ch/sitrep/commit/b1bf8b4f8f9dc56731e793a20ce31681470383af))
- *(deps)* Update i18next-browser-languagedetector from 6.1.8 to 7.0.1 - ([5f1a0ee](https://github.com/f-eld-ch/sitrep/commit/5f1a0ee96948864030702261d7409fe62a495e63))
- *(deps)* Update react-i18next from 11.18.6 to 12.0.0 - ([ae1f5c6](https://github.com/f-eld-ch/sitrep/commit/ae1f5c61b4f8cd30f2f13e04c524529617f74430))
- *(deps)* Update @typescript-eslint/eslint-plugin from 5.42.1 to 5.43.0 - ([e990ba7](https://github.com/f-eld-ch/sitrep/commit/e990ba721cb066d04004620c1e9735d8e2492e50))
- *(deps)* Update usehooks-ts from 2.7.2 to 2.9.1 - ([0a1ac4a](https://github.com/f-eld-ch/sitrep/commit/0a1ac4a88a0a707930ebf4973bbbf3615af52f56))
- *(deps)* Update loader-utils from 2.0.2 to 2.0.3 - ([2f9958d](https://github.com/f-eld-ch/sitrep/commit/2f9958daf88a795286544a798fee898041083b17))
- *(deps)* Update web-vitals from 3.0.3 to 3.0.4 - ([80576cb](https://github.com/f-eld-ch/sitrep/commit/80576cb2aa682afb27b9e69e37aba0d0f0d7ab75))
- *(deps)* Update @types/jest from 29.1.2 to 29.2.2 - ([a90d598](https://github.com/f-eld-ch/sitrep/commit/a90d598f1503bcc108bb6b02b5135dfccd2df000))
- *(deps)* Update library/node from 18 to 19 - ([23bd701](https://github.com/f-eld-ch/sitrep/commit/23bd7019443f0fe74b251e156d0f91df7fcfbf40))
- *(deps)* Update @watergis/mapbox-gl-export from 1.2.18 to 1.2.21 - ([d9db5b2](https://github.com/f-eld-ch/sitrep/commit/d9db5b267c19c5dc1e038722acb8e26af111fe34))
- *(deps)* Update web-vitals from 3.0.2 to 3.0.3 - ([6a4cb95](https://github.com/f-eld-ch/sitrep/commit/6a4cb95d492c5f5f185a857cdea71a96c3ddc2c3))
- *(deps)* Update @typescript-eslint/eslint-plugin from 5.39.0 to 5.40.1 - ([09b3cbe](https://github.com/f-eld-ch/sitrep/commit/09b3cbe5b4dc35a63e7942bffd4597ec02077c12))
- *(deps)* Update @types/jest from 29.1.1 to 29.1.2 - ([fc5b34d](https://github.com/f-eld-ch/sitrep/commit/fc5b34de8e7e7b9129fea6c531abbc5ba26a283d))
- *(deps)* Update react-router-dom from 6.4.1 to 6.4.2 - ([ef53290](https://github.com/f-eld-ch/sitrep/commit/ef53290f9da723b520c8d272ed2f18c2c696e901))
- *(deps)* Update i18next from 21.9.2 to 21.10.0 - ([c424338](https://github.com/f-eld-ch/sitrep/commit/c4243380ec2d98a2c4eb7aecd9d1f4a9b8d90d0e))
- *(deps)* Update @types/node from 18.7.23 to 18.8.0 - ([e86df9a](https://github.com/f-eld-ch/sitrep/commit/e86df9acca1d9ceaeb7ccd27278ae411117f550c))
- *(deps)* Update @typescript-eslint/eslint-plugin from 5.38.1 to 5.39.0 - ([0bf229b](https://github.com/f-eld-ch/sitrep/commit/0bf229b2cca39f8c086a7d69bb12535e7cd15a69))
- *(deps)* Update @types/jest from 29.0.3 to 29.1.1 - ([edc8108](https://github.com/f-eld-ch/sitrep/commit/edc81088f5c5cac77e777456524d795199ea163c))
- *(deps)* Update sass from 1.54.9 to 1.55.0 - ([84062d2](https://github.com/f-eld-ch/sitrep/commit/84062d2266e6acb221e76dc870e291e582504b81))
- *(deps)* Update usehooks-ts from 2.7.0 to 2.7.2 - ([cf5a02f](https://github.com/f-eld-ch/sitrep/commit/cf5a02fd11d4351eab869ee78f0c1f642bc4b5d2))
- *(deps)* Update @types/node from 18.7.18 to 18.7.23 - ([d7125f0](https://github.com/f-eld-ch/sitrep/commit/d7125f0e2a9683713ded2e8838e1ab5516535db9))
- *(deps)* Update source-map-explorer from 2.5.2 to 2.5.3 - ([79c4b28](https://github.com/f-eld-ch/sitrep/commit/79c4b283863e396765c6ed7367cb7f1e9583009f))
- *(deps)* Update @typescript-eslint/eslint-plugin from 5.38.0 to 5.38.1 - ([784add3](https://github.com/f-eld-ch/sitrep/commit/784add35b5faad979f83b046e20cfe67ccd6a49f))
- *(deps)* Update react-router-dom from 6.4.0 to 6.4.1 - ([6418697](https://github.com/f-eld-ch/sitrep/commit/6418697122be249f327689737520fa236fe15b37))
- *(deps)* Update @types/lodash from 4.14.185 to 4.14.186 - ([ebb2a5d](https://github.com/f-eld-ch/sitrep/commit/ebb2a5d4b084dd813116e421cf29b4a06ad100a5))
- *(deps)* Update @apollo/client from 3.6.9 to 3.7.0 - ([d20ffe2](https://github.com/f-eld-ch/sitrep/commit/d20ffe2471c1a28b03d8ec0ac1765ef9e6ddb760))
- *(deps)* Update typescript from 4.8.3 to 4.8.4 - ([457e2aa](https://github.com/f-eld-ch/sitrep/commit/457e2aa748cfb212bc2ddd1c46b6d74de4e8d17c))
- *(deps)* Update @types/lodash from 4.14.184 to 4.14.185 - ([c9aa5ff](https://github.com/f-eld-ch/sitrep/commit/c9aa5ff6bc1cafd52e33543b0ded4b3ae8d55c9f))
- *(deps)* Update usehooks-ts from 2.6.0 to 2.7.0 - ([60b3ccb](https://github.com/f-eld-ch/sitrep/commit/60b3ccb14b8d7f62fedab401574ccb11848e62a5))
- *(deps)* Update @types/node from 18.7.15 to 18.7.18 - ([7cc1e9a](https://github.com/f-eld-ch/sitrep/commit/7cc1e9a3f2bdf8193f7f11a850b23dad6c53f059))
- *(deps)* Update typescript from 4.8.2 to 4.8.3 - ([a18fd3f](https://github.com/f-eld-ch/sitrep/commit/a18fd3f6b1d8cd0098cae1d6b4ca4f68b9ddae77))
- *(deps)* Update @typescript-eslint/eslint-plugin from 5.36.2 to 5.38.0 - ([eeedb08](https://github.com/f-eld-ch/sitrep/commit/eeedb083e8c82a307fa4f56af0143d3f7186ed20))
- *(deps)* Update @types/jest from 29.0.0 to 29.0.3 - ([47793ba](https://github.com/f-eld-ch/sitrep/commit/47793ba8c8ce8692e54f46cb5728fa1d73d559e6))
- *(deps)* Update @typescript-eslint/eslint-plugin from 5.36.1 to 5.36.2 - ([100f9e1](https://github.com/f-eld-ch/sitrep/commit/100f9e19a70733192b0abf49c2e09edf5f974b9e))
- *(deps)* Update @types/node from 18.7.14 to 18.7.15 - ([d14b338](https://github.com/f-eld-ch/sitrep/commit/d14b338e3b65cd3e898600526c2136f6b325da91))
- *(deps)* Update @fortawesome/free-regular-svg-icons from 6.1.2 to 6.2.0 - ([5a459c1](https://github.com/f-eld-ch/sitrep/commit/5a459c19a3af3c78cd9a817fb95b8adf1bbd56e0))
- *(deps)* Update @fortawesome/free-solid-svg-icons from 6.1.2 to 6.2.0 - ([8c17f11](https://github.com/f-eld-ch/sitrep/commit/8c17f117392b247cfdb829e921d710a3abca0c3a))
- *(deps)* Update @typescript-eslint/eslint-plugin from 5.36.0 to 5.36.1 - ([4917dbe](https://github.com/f-eld-ch/sitrep/commit/4917dbef60b3bc97a3e9b04bbb4f8923c2a48692))
- *(deps)* Update react-i18next from 11.18.4 to 11.18.5 - ([37b08c7](https://github.com/f-eld-ch/sitrep/commit/37b08c7a711bd9843c53d98d3aaffb1467252cca))
- *(deps)* Update @fortawesome/fontawesome-svg-core from 6.1.2 to 6.2.0 - ([950e6fb](https://github.com/f-eld-ch/sitrep/commit/950e6fbb0b1de8cb94507e3111375f673c57a0e8))
- *(deps)* Update @types/node from 18.7.10 to 18.7.14 - ([6dac129](https://github.com/f-eld-ch/sitrep/commit/6dac12916047b6cddbb9d7f59cb0851e21b8d47d))
- *(deps)* Update sass from 1.54.5 to 1.54.8 - ([dca2184](https://github.com/f-eld-ch/sitrep/commit/dca218444c5b25766e23b0e4a3d986e3fe8b2852))
- *(deps)* Update web-vitals from 2.1.4 to 3.0.1 - ([cd7fc8e](https://github.com/f-eld-ch/sitrep/commit/cd7fc8e30d6289f523ffdd23d3bb99efc36b9336))
- *(deps)* Update web-vitals from 2.1.4 to 3.0.0 - ([d504b24](https://github.com/f-eld-ch/sitrep/commit/d504b24b4449aeaed4038b5e672ccbe32b9193a9))
- *(deps)* Update @types/jest from 28.1.7 to 29.0.0 - ([e896790](https://github.com/f-eld-ch/sitrep/commit/e89679008e311ff5bdb9a20eaa29ddc267c8d875))
- *(deps)* Update @typescript-eslint/eslint-plugin from 5.34.0 to 5.36.0 - ([43f8572](https://github.com/f-eld-ch/sitrep/commit/43f85727d89276ac2e075e8b271d08b77a3531e3))
- *(deps)* Update maplibre-gl from 2.3.0 to 2.4.0 - ([db373eb](https://github.com/f-eld-ch/sitrep/commit/db373eb18d1ef99b853c6e4196c997a89afb23a6))
- *(deps)* Update typescript from 4.7.4 to 4.8.2 - ([aeed16c](https://github.com/f-eld-ch/sitrep/commit/aeed16cdf62a5050f06decffe647005f181b9fa4))
- *(deps)* Update @types/node from 18.7.9 to 18.7.10 - ([b519488](https://github.com/f-eld-ch/sitrep/commit/b519488257b699275d73d0b53b78299a0e73804d))
- *(deps)* Update @types/node from 18.7.6 to 18.7.9 - ([90208a4](https://github.com/f-eld-ch/sitrep/commit/90208a47bfa3810fc95e37d71e0811eab5355934))
- *(deps)* Update @typescript-eslint/eslint-plugin from 5.33.1 to 5.34.0 - ([f0c132e](https://github.com/f-eld-ch/sitrep/commit/f0c132ea1d7acb5baf28434a06cbeef4c8d97870))
- *(deps)* Update sass from 1.54.4 to 1.54.5 - ([6634ddc](https://github.com/f-eld-ch/sitrep/commit/6634ddcea3e074ecfc4e0b2b1f6df668fe9521db))
- *(deps)* Update graphql from 16.5.0 to 16.6.0 - ([2c0680c](https://github.com/f-eld-ch/sitrep/commit/2c0680c19d38cca55c3a692292341cc66b324cc3))
- *(deps)* Update @types/lodash from 4.14.182 to 4.14.183 - ([cee39dc](https://github.com/f-eld-ch/sitrep/commit/cee39dc2674f7b95c303ac894b470796ea8eedab))
- *(deps)* Update graphql from 16.5.0 to 16.6.0 - ([248e994](https://github.com/f-eld-ch/sitrep/commit/248e994237d7d78e3efd4057de26de09c2274f95))
- *(deps)* Update @types/node from 18.7.5 to 18.7.6 - ([cfb609f](https://github.com/f-eld-ch/sitrep/commit/cfb609fc182ed849ca1f15e96b1be578d38d0714))
- *(deps)* Update i18next from 21.9.0 to 21.9.1 - ([5398edd](https://github.com/f-eld-ch/sitrep/commit/5398edd7e4b0fb2b5ae82f8d57c2ccea6b0569cb))
- *(deps)* Update @testing-library/user-event from 13.5.0 to 14.4.3 - ([19296cf](https://github.com/f-eld-ch/sitrep/commit/19296cf2d7814f96508f2741c064dbb059648782))
- *(deps)* Update library/node from 16 to 18 - ([a8be265](https://github.com/f-eld-ch/sitrep/commit/a8be265cd597f4c4c136254c757d6b7956757c1e))
- *(deps)* Update @types/jest from 27.5.2 to 28.1.7 - ([12d86d9](https://github.com/f-eld-ch/sitrep/commit/12d86d997944203b84a0975eb1e9b542f96b8b99))
- *(deps)* Update @types/node from 17.0.45 to 18.7.5 - ([5cebc60](https://github.com/f-eld-ch/sitrep/commit/5cebc60e46bbef60dd393fe9d6089125326eba9a))
- *(docker-deps)* Update hasura to v2.10.2 - ([c58ccd1](https://github.com/f-eld-ch/sitrep/commit/c58ccd13c7ee212fe5eefaa7d9aef3388df13024))
- Database cleanup script for closed events - ([f3fe3a8](https://github.com/f-eld-ch/sitrep/commit/f3fe3a8bfdcc5b680fb164f52f627dc187aee1a6))
- Update github actions ([#332](https://github.com/f-eld-ch/sitrep/issues/332)) - ([20436c2](https://github.com/f-eld-ch/sitrep/commit/20436c2e449f63ee5e2838e1fc81666bd1283446))
- Fix yarn configurations - ([53fb633](https://github.com/f-eld-ch/sitrep/commit/53fb633fa8c5828490b51e680ef245312a914487))
- Update yarn - ([3c124f2](https://github.com/f-eld-ch/sitrep/commit/3c124f2945b99e88832c03ea18a5706994ee6ae8))
- Fix local development environment to not proxy back from docker but proxy forward from node - ([41b8883](https://github.com/f-eld-ch/sitrep/commit/41b8883a587a47e5a44fce4bb85709082fe1cd6a))
- Yarn use immutable - ([d9ccef0](https://github.com/f-eld-ch/sitrep/commit/d9ccef02c6e3b770152a25c45232f7f706f6e9d0))
- Fix workflow - ([fd03d44](https://github.com/f-eld-ch/sitrep/commit/fd03d442445cd17b0bf81d2f5f38fe02314a8c3d))
- Update yarn and dependencies - ([087e0db](https://github.com/f-eld-ch/sitrep/commit/087e0db593eeee5b8cd55aa084514006ffa2490d))
- Image version should use versions first - ([a9d9b0a](https://github.com/f-eld-ch/sitrep/commit/a9d9b0a7e4e312e868f64044c96e814588518107))
- Adds explicit develop version for gh action - ([d653158](https://github.com/f-eld-ch/sitrep/commit/d6531587b51310c5217d7c154cde37de72f657b9))
- Adjust image tagging for gh action - ([21935cc](https://github.com/f-eld-ch/sitrep/commit/21935cc240c6b50c2806dd21f00746353749b574))
- Various upgrades - ([56eb1e7](https://github.com/f-eld-ch/sitrep/commit/56eb1e7cd1f156cc34b7a56c3ac82cd955ce1825))

### Security

- Update i18next library - ([4fac4d9](https://github.com/f-eld-ch/sitrep/commit/4fac4d9fa72c95fd8d688b31e78f064243871007))
- Upgrade oauth2-proxy to 7.4.0, closes #106 - ([6a79342](https://github.com/f-eld-ch/sitrep/commit/6a7934224e17140124251de9e05047bdec630680))
- Update dependencies to fix minimatch ReDoS - ([45792bc](https://github.com/f-eld-ch/sitrep/commit/45792bcadd5603c0a3577742084414b9e0b6bc86))

## New Contributors ❤️

* @nimdanitro made their first contribution
* @weblate made their first contribution
* @dependabot[bot] made their first contribution
* @lukastresch made their first contribution
* @snyk-bot made their first contribution

Made with ♥️  in Switzerland by F-ELD
