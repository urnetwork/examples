# Python hosted proxies with unique exit IPs

[Integration](../integration/README.md) · [Sockets](../socket/README.md) · [Messages](../messages/README.md) · [Provider](../provider/README.md) · [Embed](../embed/README.md) · [Hosted proxies](README.md)

[unique_exit.py](unique_exit.py) is a complete backend program. It:
1. creates N hosted proxies with `proxy_config.unique_exit`;
2. prints each proxy's exit location and `exit_id`;
3. sends one request through each proxy's HTTPS and SOCKS5 URLs to an IP echo, and shows that the exits are distinct;
4. optionally rotates one proxy's exit;
5. removes the proxies again unless `--keep`.

See the [hosted proxy guide](../../HOSTED_PROXIES.md) for what unique exits are, the curl walkthrough, and errors.

[residential_lock.py](residential_lock.py) creates one residential, strict proxy for one browser session: see [Residential exits, one IP per browser session](#residential-exits-one-ip-per-browser-session).

**Pro only.** A Pro network holds up to 20 active hosted proxies, or 1,000 on Pro (Founder), and creates up to 20 a minute. The program paces its creates to that rate, so on Pro (Founder) 1,000 proxies take about 50 minutes.

## Install and run

```sh
python3 -m venv .venv
. .venv/bin/activate
pip install -r requirements.txt
export URNETWORK_ROOT_JWT='your-network-credential'
python unique_exit.py --count 3
python unique_exit.py --count 3 --country de --rotate
python unique_exit.py --count 10 --replace manual --keep
```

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

- **HTTPS:** `proxy_config_result.https_proxy_url` carries the proxy's token in its host name. Requests sends it in the TLS server name.
- **SOCKS5:** the token is the username, with any password. The program uses `socks5h://<token>:x@<proxy_host>:<socks_proxy_port>`, because Requests (PySocks) sends no credentials without a password.

## Residential exits, one IP per browser session

Use it for browser sessions and sign-ins that need one consumer-ISP IP from start to finish. [residential_lock.py](residential_lock.py) creates one Pro hosted proxy for one browser profile:
- `proxy_config.exit_class: residential`: the proxy exits only through providers whose exit address and connection address our IP classification places on a consumer ISP (home broadband or mobile). There is never a fallback to a hosting or datacenter exit: without supply the create is refused.
- `proxy_config.unique_exit` with `exit_location_ids`: one exit, drawn from any of the given US states (the default is the Census Northeast and South Atlantic states), unique within your network. It isn't reserved for you: the unique-exit proxies of up to two other customers, and other URnetwork traffic, can use the same exit.
- `unique_exit_replace: strict`: the proxy checks through its own tunnel that its exit still answers from the address it was pinned to. Once a check finds the exit offline or answering from another address, the proxy refuses connections instead of moving them, and it starts again on its own once a check finds the pinned address. Only `/network/proxy/rotate-exit` moves it.

It looks up each state's region `location_id` with `/network/find-provider-locations` (a state with no providers right now is left out), creates the proxy, prints its exit's location, `exit_id`, `state` and `replace_mode`, and checks the exit IP through it.

```sh
python residential_lock.py
python residential_lock.py --states "New York,New Jersey,Pennsylvania" --keep
python residential_lock.py --replace auto
```

| Option | Meaning |
| --- | --- |
| `--states east\|LIST` | `east` (the default): Maine to Florida, the Census Northeast and South Atlantic states; or a comma-separated list of US state names |
| `--replace strict\|manual\|auto` | `strict` (the default) stops traffic when a check finds the exit failing or on another address; `manual` holds a failed exit until you rotate it, without blocking traffic; `auto` moves to a new residential exit, with a new IP |
| `--checks N` | IP checks through the proxy (default 3) |
| `--echo-url URL` | the IP echo reached through the proxy (default `https://api.ipify.org?format=json`) |
| `--keep` | keep the proxy instead of removing it |

**Strict, plainly.** The proxy checks its exit every 15 to 20 seconds while it carries traffic, once a minute after 10 minutes without traffic, and every 15 to 20 seconds while it is stopped. A changed address can carry traffic until the next check: up to about 20 seconds, or longer if the exit is slow to answer. A failing exit is held as soon as its failure is seen: it shows `state` `replacing`, which can take a minute or two to appear, with the failure as its `state_reason`, never `manual`, for example `offline`, `unreachable`, `verdict` (a failed quality check), `ip_changed` (the exit answered from another address) or `exit_class` (it no longer counts as residential). A strict proxy carries nothing until its first confirm, after it is created or rotated, and its exit shows `state` `pending` until then, so the program retries its first IP check.

**Refusals:** `upgrade_required` (not on Pro) and `no_unique_supply` (no free residential exit in those states; add states or try later). Nothing is created, and neither the cap nor the create rate is spent.

**Best practice:** one proxy per browser profile; check the exit IP through the proxy at the start of each session; rotate an exit you don't want before you sign in, then check again. The [hosted proxy guide](../../HOSTED_PROXIES.md#residential-exits-for-browser-sessions) has the same steps in curl.

## Tests

```sh
python -m unittest -v
python unique_exit.py --self-test
python residential_lock.py --self-test
```

The tests and the self-test run against a loopback stand-in for the API, so they need no credentials, network or installed packages. They check:
- the `auth-client`, `rotate-exit` and `remove-client` requests, and the residential, strict request with its state location ids;
- that a strict proxy's `pending` exit is explained and its IP check retried;
- result parsing, and the refusal flags `client_limit_exceeded`, `upgrade_required`, `no_unique_supply` and `rate_limited`;
- that a refused rotate still removes the proxies, and that `no_unique_supply` stops creating;
- duplicate-exit detection;
- pacing at the Pro creation rate;
- that no credential is printed.
