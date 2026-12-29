# Taproom Slim

Slim fork of [MetaCubeX/mihomo](https://github.com/MetaCubeX/mihomo) for the **Taproom** Nikki router build.
Base tag: **v1.19.36**. Version: **`1.19.36-taproom-2`**. License: **GPL-3.0** (see `LICENSE`).

This is a full source fork: code is physically removed from the tree, no patch layer and no custom build tags are used.
`git diff v1.19.36..main` is the complete list of changes.

---

## Что вырезано

### gVisor (TUN)

- TUN оставлен (`listener/sing_tun/`, `listener/inbound/tun.go`, `listener/config/tun.go`, `constant/tun.go`,
  `github.com/metacubex/sing-tun`), но доступны только стеки **`mips`** (по умолчанию) и **`system`**.
- gVisor вырезан: удалены `constant/features/with_gvisor.go`, `constant/features/with_gvisor_stub.go`,
  тег `with_gvisor` в `features.Tags()`, `-tags with_gvisor` в `Makefile`/`flake.nix`, опция `processors-per-channel`
  (gvisor-only) в конфиге, inbound и API.
- `stack: gvisor` и `stack: mixed` (mixed тоже требует gVisor) → ошибка
  `tun stack gvisor is disabled in this build (taproom-slim)` / `tun stack mixed is disabled in this build (taproom-slim)`.
- `github.com/metacubex/gvisor` остаётся в `go.mod` только как `// indirect` (требование `go.mod` sing-tun),
  в бинарь не линкуется: сборка без тега `with_gvisor` использует заглушку `sing-tun`, gVisor-файлы не компилируются.
- Android package resolver в `listener/sing_tun/server_android.go` удалён вместе с `component/process`.

### Outbound-протоколы

Удалены адаптеры и транспорты:

| Протокол | Тип в конфиге |
|---|---|
| ShadowsocksR | `ssr` |
| Snell | `snell` |
| Hysteria 1 | `hysteria` |
| Hysteria 2 | `hysteria2` |
| WireGuard | `wireguard` |
| TUIC | `tuic` |
| ShadowQuic | `shadowquic` |
| Gost relay | `gost-relay` |
| SSH | `ssh` |
| Mieru | `mieru` |
| AnyTLS | `anytls` |
| Sudoku (v1 и v2/tsudoku) | `sudoku` |
| MASQUE | `masque` |
| TrustTunnel | `trusttunnel` |
| Naive (новое в 1.19.36) | `naive` |
| OpenVPN | `openvpn` |
| Tailscale | `tailscale` |
| ZeroTier | `zerotier` |
| EasyTier | `easytier` |

Любой такой узел в `proxies:` → ошибка `<type> is disabled in this build (taproom-slim)`.

Дополнительно вырезаны:

- **ECH на outbound**: `ech-opts` у VLESS/VMess/Trojan/Shadowsocks, файл `adapter/outbound/ech.go`.
  (`component/ech` оставлен: его используют HTTP/SOCKS/Mixed-листенеры, DNS и API.)
- **JLS / Restls / TLSMirror / ShadowTLS-обёртки** у оставшихся протоколов: опции `jls-opts`,
  `restls-opts`, `tlsmirror-opts`, `shadow-tls-opts` и соответствующие режимы транспорта.
- **VMess**: сети `mkcp`, `kcp`, `mekya` → ошибка `vmess network <name> is disabled in this build (taproom-slim)`.
- **Shadowsocks**: любые плагины (`obfs`, `v2ray-plugin`, `gost-plugin`, `shadow-tls`, `restls`, `jls`, `kcptun`) →
  ошибка `ss plugin <name> is disabled in this build (taproom-slim)`.
- **EasyTier / Tailscale / ZeroTier** вырезаны физически вместе с `component/easytier`, `dns/easytier.go`,
  `dns/tailscale.go` и build-тегами `no_easytier`/`no_tailscale`/`no_zerotier`; DNS-схемы `ts://`/`tailscale://`,
  `et://`/`easytier://` → ошибка `<name> is disabled in this build (taproom-slim)`.
- **Naive** (`listener/naive/`, `listener/inbound/naive.go`, `listener/config/naive.go`) и модуль `metacubex/naiveproxy-go`.

### Устаревшие транспорты

Удалены целиком: `transport/{hysteria,openvpn,shadowquic,trusttunnel,ssr,tuic,snell,sudoku,jls,masque,restls,tlsmirror,anytls,shadowtls,mkcp,mekya,kcptun,simple-obfs,v2ray-plugin,gost}`,
а также `listener/shadowtls/` и т.п. Удалены зависимости `kcp-go`, `sing-quic`, `sing-wireguard`,
`wireguard-go` (в linux-сборке), `amneziawg-go`, `metacubex/ssh`, `mieru`, `jls-tls`, `jls-quic-go`,
`restls-client-go`, `sevenzip`, `metacubex/age`, `metacubex/yq`, `naiveproxy-go`, `easytier-go`, `wazero`,
`tailscale`, `zerotier-go`, `coreos/go-iptables`, `gopacket` и др.

Из `transport/tuic/` оставлен только `common/dial.go` — он используется VLESS **xhttp HTTP/3**.

### Inbound-серверы

Оставлены **только**: `http`, `socks`, `mixed`, `redir`, `tproxy`, `tunnel`, `tun` (стеки `mips`/`system`).

Удалены все остальные `listener/*` и `listener/inbound/*`: `sing_vless`, `sing_vmess`, `sing_shadowsocks`,
`sing_hysteria2`, `shadowsocks`, `snell`, `vmess`, `vless`, `trojan`, `hysteria2`, `hysteria2-realm`, `tuic`,
`shadowquic`, `anytls`, `mieru`, `sudoku`, `trusttunnel`, `naive`, `shadowtls`, `jls`, `restls`, `tlsmirror`,
`kcptun`, `mkcp`, `mekya`, `reality` (как отдельный тип; сам `listener/reality` для auth HTTP/SOCKS/Mixed оставлен).

Убраны `ReCreateShadowSocks`, `ReCreateVmess`, `ReCreateTuic`, поля `ss-config`, `vmess-config`,
`tuic-server` и их схемы в API. Любой удалённый тип в `listeners:` → ошибка
`<type> inbound is disabled in this build (taproom-slim)`, те же ключи верхнего уровня → ошибка
`<key> is disabled in this build (taproom-slim)`.

### Process matching

- Удалены `component/process/`, `rules/common/process.go`, `rules/common/uid.go`.
- Правила `PROCESS-NAME`, `PROCESS-PATH`, `PROCESS-NAME-REGEX`, `PROCESS-PATH-REGEX`,
  `PROCESS-NAME-WILDCARD`, `PROCESS-PATH-WILDCARD`, `UID` → ошибка
  `<RULE> rule is disabled in this build (taproom-slim)`.
- `find-process-mode`: отсутствует или `off` → ок; любое другое значение →
  `process matching is disabled in this build (taproom-slim)`.
- Убраны поля `process`/`processPath`/`uid` из метаданных и `find-process-mode` из `GET/PATCH /configs`.

### CLI, API и прочие секции конфига

| Что | Поведение |
|---|---|
| Подкоманды `mihomo yq`, `mihomo age`, `mihomo generate`, `mihomo convert-ruleset` | удалены (как и `component/generator`, `component/age`, `metacubex/yq`, `metacubex/age`) |
| Флаг `-age-secret-key` и шифрованные age конфиги | удалены |
| `POST /upgrade/` (core self-update) | HTTP 403 `core self-update is disabled in this build (taproom-slim)`; `POST /upgrade/ui` и `POST /upgrade/geo` оставлены |
| `/debug/*` (`pprof`, `vars`, ручной `GC`) | удалены |
| Rule bundle (`rules/bundle`, `path-in-bundle` у rule-provider) | ошибка `rule-bundle is disabled in this build (taproom-slim)` |
| `iptables:` auto-setup ядра (`listener/tproxy/tproxy_iptables.go`) | `iptables.enable: true` → ошибка `iptables auto-setup is disabled in this build (taproom-slim)` |
| `ntp:` (служба синхронизации времени `ntp/ntp`) | `ntp.enable: true` → ошибка `ntp is disabled in this build (taproom-slim)`; пакет `ntp.Now` оставлен (нужен TLS/Reality) |
| `external-doh-server` | непустое значение → ошибка `external-doh-server is disabled in this build (taproom-slim)` |
| `clash-for-android:` | поле просто удалено из парсера (игнорируется) |

---

## Что оставлено намеренно

- **TUN** (`tun:` и `listeners: [{type: tun}]`) со стеками `mips` и `system`; gVisor-стек вырезан.
- **Sniffer** целиком: `component/sniffer/`, секция `sniffer:`, хуки в `tunnel.go`/`executor.go`.
- **`sub-rules`** и адаптер **`rematch`** (`rules/logic`, `adapter/outbound/rematch.go`).
- **xhttp** (`transport/xhttp`, VLESS `network: xhttp`, включая HTTP/3).
- **Автообновление UI**: `POST /upgrade/ui`, `external-ui-url`, `external-ui`, `/ui` статика.
- **Geo auto-update**: `geo-auto-update`, `/configs/geo`, `geosite`/`geoip`/mmdb.
- **DNS**: DoH/DoT/DoQ, `nameserver-policy`, `hosts`, fake-ip, `/dns/query`.
- **rule-providers**, **profile** (`store-selected`, `store-fake-ip`), весь REST API для дашбордов.
- Outbound: `ss` (без плагинов), `socks5`, `http`, `vmess` (tcp/ws/grpc/h2/http), `vless` (tcp/ws/grpc/h2/xhttp),
  `trojan` (tcp/ws/grpc), `direct`, `dns`, `reject`, `rematch` + группы (`selector`, `url-test`, `fallback`, `load-balance`, `relay`).
- Reality, V2Ray-подписки (`common/convert`), `tunnel` inbound.

---

## Провайдеры (`proxy-providers`)

- При обновлении/чтении подписки узлы с удалёнными протоколами/опциями (ошибка `... is disabled in this build (taproom-slim)`)
  **пропускаются** с предупреждением в лог: `[Provider] <name>: skip proxy <proxy>: ...`.
- Если после фильтрации не осталось ни одного валидного узла — обновление считается неуспешным,
  прежний список прокси сохраняется (поведение `Fetcher`: ошибка парсера → `onUpdate` не вызывается).
- Явно прописанный в `proxies:` узел с удалённой фичей — всегда ошибка конфига.

---

## Сборка

- Go 1.26, `CGO_ENABLED=0`, `GOOS=linux`, `GOARCH=arm64`, **без build-тегов**.
- CI: `.github/workflows/build.yml`, триггер — теги `v*-taproom` и `v*-taproom-*` (и `workflow_dispatch`).
  Если push тега не запустил workflow (некоторые токены/боты не триггерят `push`-события), запустите вручную:
  `gh workflow run build.yml --ref refs/tags/v1.19.36-taproom-2` (или `workflow_dispatch` в API на ref тега) — шаги сборки и релиза выполнятся по `GITHUB_REF_NAME`.
- Текущий релизный тег: `v1.19.36-taproom-2`; версия ядра `1.19.36-taproom-2`; ассет: `mihomo-linux-arm64-v1.19.36.gz`
  (`asset_version` = часть тега до `-taproom`), `checksums.txt`, `taproom-slim-source.tar.gz` (архив исходников тега, GPL-3.0).
- История релизов:
  - `v1.19.36-taproom` — первый slim-релиз (TUN ещё вырезан);
  - `v1.19.36-taproom-2` — TUN возвращён, вырезан только gVisor (`mips`/`system`); raw 22.0 MiB, gzip 8.08 MiB.
- Локально:

```sh
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath \
  -ldflags "-s -w -buildid= -X github.com/metacubex/mihomo/constant.Version=1.19.36-taproom-2" \
  -o mihomo-linux-arm64-v1.19.36 .
gzip -9 -n -c mihomo-linux-arm64-v1.19.36 > mihomo-linux-arm64-v1.19.36.gz
```

- `go.mod` поддерживает `go 1.20+`, релиз собирается на Go 1.26.

---

## Синхронизация с upstream

1. `git fetch upstream --tags`
2. `git switch -c sync/v1.19.37 v1.19.37`
3. `git rebase --onto v1.19.37 v1.19.36 main` (наши релизные теги `v*-taproom`, с upstream-тегами не конфликтуют)
4. Конфликты: в удалённых файлах оставить удаление; в общих — ручной merge минимальными хунками.
5. `go build ./...`, `go vet ./...`, затем `go mod tidy`, тег `v1.19.37-taproom`, push (`git push --force-with-lease origin main`).
6. Чек-лист по release notes и `git diff v1.19.36..v1.19.37`:
   - новый outbound/inbound/транспорт/протокол → сразу в вырез (как Naive в 1.19.36);
   - новая подкоманда CLI → в вырез (как `yq` в 1.19.36);
   - новая зависимость → проверить, кем тянется; лишнее уйдёт `go mod tidy`.

Хот-споты (часто конфликтуют при rebase): `config/config.go`, `main.go`, `go.mod`, `go.sum`,
`listener/listener.go`, `listener/parse.go`, `adapter/parser.go`, `rules/parser.go`,
`constant/{adapters,rule,metadata}.go`, `constant/features/tags.go`, `hub/executor/executor.go`,
`hub/route/{configs,server,upgrade}.go`, `tunnel/tunnel.go`, `adapter/outbound/{vless,vmess,trojan,shadowsocks}.go`,
`transport/gun/gun.go`, `transport/vmess/tls.go`, `docs/config.yaml`, `.github/workflows/build.yml`.

---

## Совместимость с Nikki (router)

- В `F:\nikkiopen` (`nikki/Makefile`) `MIHOMO_VERSION:=1.19.36-taproom-2`, URL ядра:
  `https://github.com/lanetsky/taproom-slim/releases/download/v$(MIHOMO_VERSION)/mihomo-linux-arm64-v$(PKG_VERSION).gz`.
- `mixin.uc` пишет секцию `tun:` (стеки только `system`/`mips`), но **не** пишет `find-process-mode` (`match_process` удалён).
- `nikki.init` при старте вычищает из профиля только `del(.find-process-mode)`; `tun:` и `listeners[type=tun]` сохраняются.
- В `nikki.conf` оставлены `tun_*`, `core.tun_listener_name`, `proxy.tun_timeout`, `proxy.tun_interval` (`tun_stack 'system'`); удалён `mixin.match_process`.

---

## Лицензия и атрибуция

GPL-3.0 (см. `LICENSE`). Проект основан на MetaCubeX/mihomo (GPL-3.0).
Подход к удалению фич вдохновлён патчами [SaltyMonkey/justclash-core-slim](https://github.com/SaltyMonkey/justclash-core-slim) (GPL-3.0);
подробности — в `DOWNSTREAM.md`.
