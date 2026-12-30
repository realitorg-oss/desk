# Report

Written on 2026-12-30.

## 1. Unit tests

All pass. They run 23 % of the code measured: Go statements, C# lines, TypeScript lines (screens
written in `.svelte` files are not measured).

| Directory | Size | Covered |
| --- | ---: | ---: |
| `source/server-tunnel-go` | 1407 | 28 % |
| `source/server-tunnel-go/client` | 224 | 0 % |
| `source/server-tunnel-go/mobile` | 131 | 0 % |

## 2. Known vulnerabilities

In the dependencies and, for Go, its standard library. Only Go tells whether the code calls the vulnerable function; the
badge leaves out those it does not call and those that do not apply here.

| Id | Summary | Found in | Fixed in | Severity | Called by this code |
| --- | --- | --- | --- | --- | --- |
| [GO-2026-6824](https://pkg.go.dev/vuln/GO-2026-6824) | Route context mutation in SupressNotFound middleware in github.com/go-chi/chi | github.com/go-chi/chi/v5 v5.4.0 | v5.5.0 |  | no |

## 3. Dependencies

121, with their own dependencies.

| Name | Version | License |
| --- | --- | --- |
| [filippo.io/edwards25519](https://pkg.go.dev/filippo.io/edwards25519@v1.2.0) | v1.2.0 | BSD-3-Clause |
| [github.com/alexbrainman/sspi](https://pkg.go.dev/github.com/alexbrainman/sspi@v0.0.0-20250919150558-7d374ff0d59e) | v0.0.0-20250919150558-7d374ff0d59e | BSD-3-Clause |
| [github.com/arl/statsviz](https://pkg.go.dev/github.com/arl/statsviz@v0.8.0) | v0.8.0 | MIT |
| [github.com/axiomhq/hyperloglog](https://pkg.go.dev/github.com/axiomhq/hyperloglog@v0.2.6) | v0.2.6 | MIT |
| [github.com/beorn7/perks](https://pkg.go.dev/github.com/beorn7/perks@v1.0.1) | v1.0.1 | MIT |
| [github.com/cenkalti/backoff/v5](https://pkg.go.dev/github.com/cenkalti/backoff/v5@v5.0.3) | v5.0.3 | MIT |
| [github.com/cespare/xxhash/v2](https://pkg.go.dev/github.com/cespare/xxhash/v2@v2.3.0) | v2.3.0 | MIT |
| [github.com/chasefleming/elem-go](https://pkg.go.dev/github.com/chasefleming/elem-go@v0.31.0) | v0.31.0 | MIT |
| [github.com/coder/websocket](https://pkg.go.dev/github.com/coder/websocket@v1.8.15) | v1.8.15 | ISC |
| [github.com/coreos/go-oidc/v3](https://pkg.go.dev/github.com/coreos/go-oidc/v3@v3.18.0) | v3.18.0 | Apache-2.0 |
| [github.com/creachadair/mds](https://pkg.go.dev/github.com/creachadair/mds@v0.31.0) | v0.31.0 | BSD-2-Clause |
| [github.com/creachadair/msync](https://pkg.go.dev/github.com/creachadair/msync@v0.10.1) | v0.10.1 | BSD-2-Clause |
| [github.com/davecgh/go-spew](https://pkg.go.dev/github.com/davecgh/go-spew@v1.1.2-0.20180830191138-d8f796af33cc) | v1.1.2-0.20180830191138-d8f796af33cc | ISC |
| [github.com/dblohm7/wingoes](https://pkg.go.dev/github.com/dblohm7/wingoes@v0.0.0-20260526185140-fb298caac7ca) | v0.0.0-20260526185140-fb298caac7ca | BSD-3-Clause |
| [github.com/dgryski/go-metro](https://pkg.go.dev/github.com/dgryski/go-metro@v0.0.0-20250106013310-edb8663e5e33) | v0.0.0-20250106013310-edb8663e5e33 | MIT |
| [github.com/dustin/go-humanize](https://pkg.go.dev/github.com/dustin/go-humanize@v1.0.1) | v1.0.1 | MIT |
| [github.com/felixge/fgprof](https://pkg.go.dev/github.com/felixge/fgprof@v0.9.5) | v0.9.5 | MIT |
| [github.com/fsnotify/fsnotify](https://pkg.go.dev/github.com/fsnotify/fsnotify@v1.10.1) | v1.10.1 | BSD-3-Clause |
| [github.com/fxamacker/cbor/v2](https://pkg.go.dev/github.com/fxamacker/cbor/v2@v2.9.3) | v2.9.3 | MIT |
| [github.com/gaissmai/bart](https://pkg.go.dev/github.com/gaissmai/bart@v0.29.0) | v0.29.0 | MIT |
| [github.com/glebarez/go-sqlite](https://pkg.go.dev/github.com/glebarez/go-sqlite@v1.22.0) | v1.22.0 | BSD-3-Clause |
| [github.com/glebarez/sqlite](https://pkg.go.dev/github.com/glebarez/sqlite@v1.11.0) | v1.11.0 | MIT |
| [github.com/go-chi/chi/v5](https://pkg.go.dev/github.com/go-chi/chi/v5@v5.4.0) | v5.4.0 | MIT |
| [github.com/go-chi/metrics](https://pkg.go.dev/github.com/go-chi/metrics@v0.1.1) | v0.1.1 | MIT |
| [github.com/go-gormigrate/gormigrate/v2](https://pkg.go.dev/github.com/go-gormigrate/gormigrate/v2@v2.1.6) | v2.1.6 | MIT |
| [github.com/go-jose/go-jose/v4](https://pkg.go.dev/github.com/go-jose/go-jose/v4@v4.1.6) | v4.1.6 | Apache-2.0 |
| [github.com/go-json-experiment/json](https://pkg.go.dev/github.com/go-json-experiment/json@v0.0.0-20260820222146-c27c302e5fc3) | v0.0.0-20260820222146-c27c302e5fc3 | BSD-3-Clause |
| [github.com/go-viper/mapstructure/v2](https://pkg.go.dev/github.com/go-viper/mapstructure/v2@v2.5.0) | v2.5.0 | MIT |
| [github.com/go4org/hashtriemap](https://pkg.go.dev/github.com/go4org/hashtriemap@v0.0.0-20260925222741-44e5305f85d9) | v0.0.0-20260925222741-44e5305f85d9 | BSD-3-Clause |
| [github.com/godbus/dbus/v5](https://pkg.go.dev/github.com/godbus/dbus/v5@v5.2.2) | v5.2.2 | BSD-2-Clause |
| [github.com/gofrs/uuid/v5](https://pkg.go.dev/github.com/gofrs/uuid/v5@v5.4.0) | v5.4.0 | MIT |
| [github.com/golang/groupcache](https://pkg.go.dev/github.com/golang/groupcache@v0.0.0-20241129210726-2c02b8208cf8) | v0.0.0-20241129210726-2c02b8208cf8 | Apache-2.0 |
| [github.com/golang/protobuf](https://pkg.go.dev/github.com/golang/protobuf@v1.5.4) | v1.5.4 | BSD-3-Clause |
| [github.com/google/btree](https://pkg.go.dev/github.com/google/btree@v1.1.3) | v1.1.3 | Apache-2.0 |
| [github.com/google/go-cmp](https://pkg.go.dev/github.com/google/go-cmp@v0.7.0) | v0.7.0 | BSD-3-Clause |
| [github.com/google/pprof](https://pkg.go.dev/github.com/google/pprof@v0.0.0-20260604005048-7023385849c0) | v0.0.0-20260604005048-7023385849c0 | Apache-2.0 |
| [github.com/google/uuid](https://pkg.go.dev/github.com/google/uuid@v1.6.0) | v1.6.0 | BSD-3-Clause |
| [github.com/gorilla/websocket](https://pkg.go.dev/github.com/gorilla/websocket@v1.5.4-0.20250319132907-e064f32e3674) | v1.5.4-0.20250319132907-e064f32e3674 | BSD-2-Clause |
| [github.com/grpc-ecosystem/grpc-gateway/v2](https://pkg.go.dev/github.com/grpc-ecosystem/grpc-gateway/v2@v2.29.0) | v2.29.0 | BSD-3-Clause |
| [github.com/hashicorp/golang-lru/v2](https://pkg.go.dev/github.com/hashicorp/golang-lru/v2@v2.0.8-0.20261012062354-235099c106fc) | v2.0.8-0.20261012062354-235099c106fc | MPL-2.0 |
| [github.com/hdevalence/ed25519consensus](https://pkg.go.dev/github.com/hdevalence/ed25519consensus@v0.2.0) | v0.2.0 | BSD-3-Clause |
| [github.com/huin/goupnp](https://pkg.go.dev/github.com/huin/goupnp@v1.3.0) | v1.3.0 | BSD-2-Clause |
| [github.com/jackc/pgpassfile](https://pkg.go.dev/github.com/jackc/pgpassfile@v1.0.0) | v1.0.0 | MIT |
| [github.com/jackc/pgservicefile](https://pkg.go.dev/github.com/jackc/pgservicefile@v0.0.0-20240606120523-5a60cdf6a761) | v0.0.0-20240606120523-5a60cdf6a761 | MIT |
| [github.com/jackc/pgx/v5](https://pkg.go.dev/github.com/jackc/pgx/v5@v5.10.0) | v5.10.0 | MIT |
| [github.com/jackc/puddle/v2](https://pkg.go.dev/github.com/jackc/puddle/v2@v2.2.2) | v2.2.2 | MIT |
| [github.com/jinzhu/inflection](https://pkg.go.dev/github.com/jinzhu/inflection@v1.0.0) | v1.0.0 | MIT |
| [github.com/jinzhu/now](https://pkg.go.dev/github.com/jinzhu/now@v1.1.5) | v1.1.5 | MIT |
| [github.com/jsimonetti/rtnetlink](https://pkg.go.dev/github.com/jsimonetti/rtnetlink@v1.4.2) | v1.4.2 | MIT |
| [github.com/juanfont/headscale](https://pkg.go.dev/github.com/juanfont/headscale@v0.29.8) | v0.29.8 | BSD-3-Clause |
| [github.com/kamstrup/intmap](https://pkg.go.dev/github.com/kamstrup/intmap@v0.5.2) | v0.5.2 | BSD-2-Clause |
| [github.com/klauspost/compress](https://pkg.go.dev/github.com/klauspost/compress@v1.20.2) | v1.20.2 | Apache-2.0 |
| [github.com/mattn/go-colorable](https://pkg.go.dev/github.com/mattn/go-colorable@v0.1.15) | v0.1.15 | MIT |
| [github.com/mattn/go-isatty](https://pkg.go.dev/github.com/mattn/go-isatty@v0.0.24) | v0.0.24 | MIT |
| [github.com/mdlayher/netlink](https://pkg.go.dev/github.com/mdlayher/netlink@v1.11.2) | v1.11.2 | MIT |
| [github.com/mdlayher/socket](https://pkg.go.dev/github.com/mdlayher/socket@v0.7.0) | v0.7.0 | MIT |
| [github.com/mitchellh/go-ps](https://pkg.go.dev/github.com/mitchellh/go-ps@v1.0.0) | v1.0.0 | MIT |
| [github.com/munnerz/goautoneg](https://pkg.go.dev/github.com/munnerz/goautoneg@v0.0.0-20191010083416-a7dc8b61c822) | v0.0.0-20191010083416-a7dc8b61c822 | BSD-3-Clause |
| [github.com/ncruces/go-strftime](https://pkg.go.dev/github.com/ncruces/go-strftime@v1.0.0) | v1.0.0 | MIT |
| [github.com/pelletier/go-toml/v2](https://pkg.go.dev/github.com/pelletier/go-toml/v2@v2.4.3) | v2.4.3 | MIT |
| [github.com/petermattis/goid](https://pkg.go.dev/github.com/petermattis/goid@v0.0.0-20260330135022-df67b199bc81) | v0.0.0-20260330135022-df67b199bc81 | Apache-2.0 |
| [github.com/philip-bui/grpc-zerolog](https://pkg.go.dev/github.com/philip-bui/grpc-zerolog@v1.0.1) | v1.0.1 | MIT |
| [github.com/pires/go-proxyproto](https://pkg.go.dev/github.com/pires/go-proxyproto@v0.15.0) | v0.15.0 | Apache-2.0 |
| [github.com/pkg/profile](https://pkg.go.dev/github.com/pkg/profile@v1.7.0) | v1.7.0 | BSD-2-Clause |
| [github.com/prometheus/client_golang](https://pkg.go.dev/github.com/prometheus/client_golang@v1.24.1) | v1.24.1 | Apache-2.0 |
| [github.com/prometheus/client_model](https://pkg.go.dev/github.com/prometheus/client_model@v0.6.3) | v0.6.3 | Apache-2.0 |
| [github.com/prometheus/common](https://pkg.go.dev/github.com/prometheus/common@v0.71.0) | v0.71.0 | Apache-2.0 |
| [github.com/prometheus/procfs](https://pkg.go.dev/github.com/prometheus/procfs@v0.21.1) | v0.21.1 | Apache-2.0 |
| [github.com/puzpuzpuz/xsync/v4](https://pkg.go.dev/github.com/puzpuzpuz/xsync/v4@v4.5.0) | v4.5.0 | Apache-2.0 |
| [github.com/realclientip/realclientip-go](https://pkg.go.dev/github.com/realclientip/realclientip-go@v1.0.0) | v1.0.0 | ISC |
| [github.com/remyoudompheng/bigfft](https://pkg.go.dev/github.com/remyoudompheng/bigfft@v0.0.0-20230129092748-24d4a6f8daec) | v0.0.0-20230129092748-24d4a6f8daec | BSD-3-Clause |
| [github.com/rs/zerolog](https://pkg.go.dev/github.com/rs/zerolog@v1.35.1) | v1.35.1 | MIT |
| [github.com/safchain/ethtool](https://pkg.go.dev/github.com/safchain/ethtool@v0.7.0) | v0.7.0 | Apache-2.0 |
| [github.com/sagikazarmark/locafero](https://pkg.go.dev/github.com/sagikazarmark/locafero@v0.12.0) | v0.12.0 | MIT |
| [github.com/samber/lo](https://pkg.go.dev/github.com/samber/lo@v1.53.0) | v1.53.0 | MIT |
| [github.com/sasha-s/go-deadlock](https://pkg.go.dev/github.com/sasha-s/go-deadlock@v0.3.9) | v0.3.9 | Apache-2.0 |
| [github.com/spf13/afero](https://pkg.go.dev/github.com/spf13/afero@v1.15.0) | v1.15.0 | Apache-2.0 |
| [github.com/spf13/cast](https://pkg.go.dev/github.com/spf13/cast@v1.10.0) | v1.10.0 | MIT |
| [github.com/spf13/pflag](https://pkg.go.dev/github.com/spf13/pflag@v1.0.10) | v1.0.10 | BSD-3-Clause |
| [github.com/spf13/viper](https://pkg.go.dev/github.com/spf13/viper@v1.21.0) | v1.21.0 | MIT |
| [github.com/subosito/gotenv](https://pkg.go.dev/github.com/subosito/gotenv@v1.6.0) | v1.6.0 | MIT |
| [github.com/tailscale/certstore](https://pkg.go.dev/github.com/tailscale/certstore@v0.1.1-0.20260409135935-3638fb84b77d) | v0.1.1-0.20260409135935-3638fb84b77d | MIT |
| [github.com/tailscale/go-winio](https://pkg.go.dev/github.com/tailscale/go-winio@v0.0.0-20231025203758-c4f33415bf55) | v0.0.0-20231025203758-c4f33415bf55 | MIT |
| [github.com/tailscale/hujson](https://pkg.go.dev/github.com/tailscale/hujson@v0.0.0-20260727124030-b80ff77dac4f) | v0.0.0-20260727124030-b80ff77dac4f | BSD-3-Clause |
| [github.com/tailscale/peercred](https://pkg.go.dev/github.com/tailscale/peercred@v0.0.0-20250107143737-35a0c7bd7edc) | v0.0.0-20250107143737-35a0c7bd7edc | BSD-3-Clause |
| [github.com/tailscale/setec](https://pkg.go.dev/github.com/tailscale/setec@v0.0.0-20260824224040-f8d7a936837c) | v0.0.0-20260824224040-f8d7a936837c | BSD-3-Clause |
| [github.com/tailscale/squibble](https://pkg.go.dev/github.com/tailscale/squibble@v0.0.0-20260411062017-141f5d618bc4) | v0.0.0-20260411062017-141f5d618bc4 | BSD-3-Clause |
| [github.com/tailscale/tailsql](https://pkg.go.dev/github.com/tailscale/tailsql@v0.0.0-20260522170732-77aec5aabc76) | v0.0.0-20260522170732-77aec5aabc76 | BSD-3-Clause |
| [github.com/tailscale/web-client-prebuilt](https://pkg.go.dev/github.com/tailscale/web-client-prebuilt@v0.0.0-20260917222731-e0ed2d0d0fea) | v0.0.0-20260917222731-e0ed2d0d0fea | BSD-3-Clause |
| [github.com/tailscale/wireguard-go](https://pkg.go.dev/github.com/tailscale/wireguard-go@v0.0.0-20260928213032-417aef361226) | v0.0.0-20260928213032-417aef361226 | MIT |
| [github.com/x448/float16](https://pkg.go.dev/github.com/x448/float16@v0.8.4) | v0.8.4 | MIT |
| [go.yaml.in/yaml/v3](https://pkg.go.dev/go.yaml.in/yaml/v3@v3.0.5) | v3.0.5 | Apache-2.0 |
| [go4.org/mem](https://pkg.go.dev/go4.org/mem@v0.0.0-20240501181205-ae6ca9944745) | v0.0.0-20240501181205-ae6ca9944745 | Apache-2.0 |
| [go4.org/netipx](https://pkg.go.dev/go4.org/netipx@v0.0.0-20260823151212-3075585bcbeb) | v0.0.0-20260823151212-3075585bcbeb | BSD-3-Clause |
| [golang.org/x/crypto](https://pkg.go.dev/golang.org/x/crypto@v0.61.0) | v0.61.0 | BSD-3-Clause |
| [golang.org/x/exp](https://pkg.go.dev/golang.org/x/exp@v0.0.0-20260908205506-85c1c2202aba) | v0.0.0-20260908205506-85c1c2202aba | BSD-3-Clause |
| [golang.org/x/mobile](https://pkg.go.dev/golang.org/x/mobile@v0.0.0-20261210021432-8278c22f72ca) | v0.0.0-20261210021432-8278c22f72ca | BSD-3-Clause |
| [golang.org/x/mod](https://pkg.go.dev/golang.org/x/mod@v0.44.0) | v0.44.0 | BSD-3-Clause |
| [golang.org/x/net](https://pkg.go.dev/golang.org/x/net@v0.65.0) | v0.65.0 | BSD-3-Clause |
| [golang.org/x/oauth2](https://pkg.go.dev/golang.org/x/oauth2@v0.37.0) | v0.37.0 | BSD-3-Clause |
| [golang.org/x/sync](https://pkg.go.dev/golang.org/x/sync@v0.25.0) | v0.25.0 | BSD-3-Clause |
| [golang.org/x/sys](https://pkg.go.dev/golang.org/x/sys@v0.51.0) | v0.51.0 | BSD-3-Clause |
| [golang.org/x/term](https://pkg.go.dev/golang.org/x/term@v0.49.0) | v0.49.0 | BSD-3-Clause |
| [golang.org/x/text](https://pkg.go.dev/golang.org/x/text@v0.45.0) | v0.45.0 | BSD-3-Clause |
| [golang.org/x/time](https://pkg.go.dev/golang.org/x/time@v0.16.0) | v0.16.0 | BSD-3-Clause |
| [golang.org/x/tools](https://pkg.go.dev/golang.org/x/tools@v0.54.0) | v0.54.0 | BSD-3-Clause |
| [golang.zx2c4.com/wintun](https://pkg.go.dev/golang.zx2c4.com/wintun@v0.0.0-20230126152724-0fa3db229ce2) | v0.0.0-20230126152724-0fa3db229ce2 | MIT |
| [golang.zx2c4.com/wireguard/windows](https://pkg.go.dev/golang.zx2c4.com/wireguard/windows@v1.0.1) | v1.0.1 | MIT |
| [google.golang.org/genproto/googleapis/api](https://pkg.go.dev/google.golang.org/genproto/googleapis/api@v0.0.0-20260610212136-7ab31c22f7ad) | v0.0.0-20260610212136-7ab31c22f7ad | Apache-2.0 |
| [google.golang.org/genproto/googleapis/rpc](https://pkg.go.dev/google.golang.org/genproto/googleapis/rpc@v0.0.0-20260526163538-3dc84a4a5aaa) | v0.0.0-20260526163538-3dc84a4a5aaa | Apache-2.0 |
| [google.golang.org/grpc](https://pkg.go.dev/google.golang.org/grpc@v1.83.2) | v1.83.2 | Apache-2.0 |
| [google.golang.org/protobuf](https://pkg.go.dev/google.golang.org/protobuf@v1.36.12) | v1.36.12 | BSD-3-Clause |
| [gopkg.in/yaml.v3](https://pkg.go.dev/gopkg.in/yaml.v3@v3.0.1) | v3.0.1 | Apache-2.0 |
| [gorm.io/driver/postgres](https://pkg.go.dev/gorm.io/driver/postgres@v1.6.0) | v1.6.0 | MIT |
| [gorm.io/gorm](https://pkg.go.dev/gorm.io/gorm@v1.31.1) | v1.31.1 | MIT |
| [gvisor.dev/gvisor](https://pkg.go.dev/gvisor.dev/gvisor@v0.0.0-20261117040555-0303b2605d5e) | v0.0.0-20261117040555-0303b2605d5e | Apache-2.0 |
| [modernc.org/libc](https://pkg.go.dev/modernc.org/libc@v1.72.3) | v1.72.3 | BSD-3-Clause |
| [modernc.org/mathutil](https://pkg.go.dev/modernc.org/mathutil@v1.7.1) | v1.7.1 | BSD-3-Clause |
| [modernc.org/memory](https://pkg.go.dev/modernc.org/memory@v1.11.0) | v1.11.0 | BSD-3-Clause |
| [modernc.org/sqlite](https://pkg.go.dev/modernc.org/sqlite@v1.52.0) | v1.52.0 | BSD-3-Clause |
| [tailscale.com](https://pkg.go.dev/tailscale.com@v1.104.4) | v1.104.4 | BSD-3-Clause |
