# TypeScript hosted proxies with unique exit IPs

[Integration](../integration/README.md) · [Sockets](../socket/README.md) · [Messages](../messages/README.md) · [Provider](../provider/README.md) · [Embed](../embed/README.md) · [Hosted proxies](README.md)

[unique-exit.ts](unique-exit.ts) is a complete backend program for Node 24. It:
1. creates N hosted proxies with `proxy_config.unique_exit`;
2. prints each proxy's exit location and `exit_id`;
3. sends one request through each proxy's HTTPS and SOCKS5 URLs to an IP echo, and shows that the exits are distinct;
4. optionally rotates one proxy's exit;
5. removes the proxies again unless `--keep`.

See the [hosted proxy guide](../../HOSTED_PROXIES.md) for what unique exits are, the curl walkthrough, and errors.

**Pro only.** A Pro network holds up to 20 active hosted proxies, or 1,000 on Pro (Founder), and creates up to 20 a minute. The program paces its creates to that rate, so on Pro (Founder) 1,000 proxies take about 50 minutes.

## Install and run

```sh
npm install
export URNETWORK_ROOT_JWT='your-network-credential'
node unique-exit.ts --count 3
node unique-exit.ts --count 3 --country de --rotate
node unique-exit.ts --count 10 --replace manual --keep
```

Node 24 runs the TypeScript directly.

| Option | Meaning |
| --- | --- |
| `--count N` | proxies to create, at most 1,000 (Pro holds 20 active proxies, Pro (Founder) 1,000) |
| `--country CC` | a two-letter country for the exits; the default is best available |
| `--replace auto\|manual` | on exit failure, `auto` (the default) assigns a new unique exit, while `manual` keeps the proxy on its exit until you rotate it |
| `--rotate` | rotate the first proxy to a new unique exit (a proxy may rotate once a minute and 60 times a day) |
| `--echo-url URL` | the IP echo reached through each proxy (default `https://api.ipify.org?format=json`) |
| `--keep` | keep the proxies instead of removing them |

`URNETWORK_ROOT_JWT` is the network credential, so only your backend holds it. `URNETWORK_API_URL` overrides `https://api.bringyour.com`.

The program never prints a credential. It prints each proxy's client id, and its exit's location, `exit_id`, `state` (with `state_reason` while a failed exit waits) and `replace_mode`, plus the exit IP seen through an echo. The API itself never returns exit IPs.

## Refusals

The program reads the server's flags on each refusal:
- **`client_limit_exceeded` about the minute** (the create rate): it waits a minute and tries once more.
- **`client_limit_exceeded` otherwise** (the cap of active proxies): it stops creating.
- **`upgrade_required`** (not on Pro) and **`no_unique_supply`** (no unused exit IP in that location): it stops creating.
- **A rotate refused with `rate_limited` or `no_unique_supply`:** it reports the refusal, and the proxy keeps its exit.

Either way, the proxies it created are still removed at the end.

## How the proxies are reached

- **HTTPS:** `proxy_config_result.https_proxy_url` carries the proxy's token in its host name. undici's `ProxyAgent` sends it in the TLS server name.
- **SOCKS5:** the token is the username, with any password. The program uses `socks5h://<token>:x@<proxy_host>:<socks_proxy_port>` through `socks-proxy-agent`.

## Tests

```sh
npm test
npm run self-test
```

`npm test` type-checks with `tsc`, then runs `node --test` against a loopback stand-in for the API, so it needs no credentials or network. It checks:
- the `auth-client`, `rotate-exit` and `remove-client` requests;
- result parsing, and the refusal flags `client_limit_exceeded`, `upgrade_required`, `no_unique_supply` and `rate_limited`;
- that a refused rotate still removes the proxies, and that `no_unique_supply` stops creating;
- duplicate-exit detection;
- pacing at the Pro creation rate;
- that no credential is printed.
