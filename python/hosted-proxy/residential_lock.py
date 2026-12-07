"""SERVER ONLY: a residential-locked, strict hosted proxy for one browser session.

    python residential_lock.py [--states east | --states "New York,New Jersey"]
                               [--replace strict|manual|auto] [--checks 3]
                               [--echo-url URL] [--keep]
    python residential_lock.py --self-test

Creates one Pro hosted proxy with:
- `proxy_config.exit_class: residential`: the proxy exits only through
  providers whose exit address and connection address our IP classification
  places on a consumer ISP (home broadband or mobile), never a hosting or
  datacenter network, and never by fallback;
- `proxy_config.unique_exit` with `exit_location_ids`: one exit, drawn from
  any of the given US states, unique within your network;
- `unique_exit_replace: strict` (the default here): the proxy checks through
  its own tunnel that its exit still answers from the address it was pinned
  to, every 15 to 20 seconds while it carries traffic. Once a check finds the
  exit offline or answering from another address, it refuses connections,
  starts again on its own once a check finds the pinned address, and moves
  only when you call rotate-exit.

Then it checks the exit IP through the proxy a few times (a strict proxy
carries nothing until its first confirm, so the first check may wait), prints
the exit, and removes the proxy unless --keep. Use one proxy per browser
profile. The API never returns the exit IP; only an echo through the proxy
shows it.

Set URNETWORK_ROOT_JWT, the network credential (only a backend holds it), and
optionally URNETWORK_API_URL (default https://api.bringyour.com).
"""
import argparse
import http.server
import json
import os
import sys
import threading
import time

import unique_exit as ue

FIND_PROVIDER_LOCATIONS_PATH = "/network/find-provider-locations"

# US East as the hosted proxy guide defines it: the US Census Northeast and
# South Atlantic divisions. Pass --states to choose your own.
US_EAST = (
    "Maine", "New Hampshire", "Vermont", "Massachusetts", "Rhode Island", "Connecticut",
    "New York", "New Jersey", "Pennsylvania",
    "Delaware", "Maryland", "District of Columbia", "Virginia", "West Virginia",
    "North Carolina", "South Carolina", "Georgia", "Florida",
)

REPLACE_MODES = ("strict", "manual", "auto")
# the server's cap on exit_location_ids
MAX_EXIT_LOCATIONS = 64


def state_location_ids(locations, states, country_code="us"):
    """The region location ids of `states` among find-provider-locations
    results, in the order of `states`. A state with no providers right now is
    not in the results and is left out."""
    wanted = {state.lower(): state for state in states}
    found = {}
    for location in locations or []:
        if not isinstance(location, dict):
            continue
        name = str(location.get("name") or "").lower()
        if (location.get("location_type") == "region" and location.get("country_code") == country_code
                and name in wanted and ue.ID.fullmatch(str(location.get("location_id") or ""))):
            found.setdefault(name, location["location_id"])
    return [found[state.lower()] for state in states if state.lower() in found]


def residential_body(location_ids, replace="strict"):
    """The /network/auth-client request for one residential-locked unique-exit
    proxy whose exit is drawn from `location_ids`."""
    if not location_ids:
        raise ValueError("no state has residential providers right now")
    if len(location_ids) > MAX_EXIT_LOCATIONS:
        raise ValueError("at most %d locations" % MAX_EXIT_LOCATIONS)
    if replace not in REPLACE_MODES:
        raise ValueError("replace must be strict, manual or auto")
    return {
        "description": "residential lock",
        "device_spec": "urnetwork-examples/python-residential-lock",
        "proxy_config": {
            "unique_exit": True,
            "unique_exit_replace": replace,
            "exit_class": "residential",
            "exit_location_ids": list(location_ids),
            # still required by the endpoint; exit_location_ids decides the exit
            "initial_device_state": {"country_code": "us"},
        },
    }


def describe_refusal(refused):
    """What to do about a refused create, from the server's flags."""
    if refused.upgrade:
        return "residential exits are a UR Pro feature: upgrade the network to Pro"
    if refused.no_unique_supply:
        return "no unique residential exit is free in these states right now: add states, or try later"
    return str(refused)


def find_locations(api, query):
    return api.post(FIND_PROVIDER_LOCATIONS_PATH, {"query": query}).get("locations") or []


def resolve_states(api, states):
    location_ids = []
    for state in states:
        location_ids.extend(state_location_ids(find_locations(api, state), [state]))
    return location_ids


def check_exit(proxy, echo_url, checks, out, echo=ue.echo_through, sleep=time.sleep, wait=10):
    """The exit IPs seen through the proxy, one per check. A strict proxy
    refuses connections until its exit is confirmed, so a failed check waits
    and tries again."""
    seen = []
    for check in range(1, checks + 1):
        for attempt in range(3):
            try:
                seen.append(echo(proxy["https_proxy_url"], echo_url))
                break
            except Exception as e:  # a strict proxy fails closed until confirmed
                print("check %d: %s, waiting %ds" % (check, type(e).__name__, wait), file=out)
                sleep(wait)
    distinct = sorted(set(seen))
    print("%d checks, exit IPs seen: %s" % (len(seen), ", ".join(distinct) or "none"), file=out)
    return distinct


def run(api, states, replace, checks, echo_url, keep, out, echo=ue.echo_through, sleep=time.sleep):
    location_ids = resolve_states(api, states)
    print("%d of %d states have providers" % (len(location_ids), len(states)), file=out)
    try:
        proxy = api.create(residential_body(location_ids, replace))
    except ue.Refused as e:
        print("create refused: %s" % describe_refusal(e), file=out)
        return None
    try:
        print("proxy %s: %s" % (proxy["client_id"], ue.describe_exit(proxy["exit"])), file=out)
        if (proxy["exit"] or {}).get("state") == "pending":
            print("the exit is pending: a strict proxy carries nothing until it confirms its exit, so the IP check retries",
                  file=out)
        check_exit(proxy, echo_url, checks, out, echo=echo, sleep=sleep)
        return proxy
    finally:
        if not keep:
            api.remove(proxy["client_id"])
            print("removed the proxy", file=out)


# --self-test: the unique-exit example's loopback API, which answers
# find-provider-locations here too
class MockApi(ue.MockApi):
    def do_POST(self):
        if self.path != FIND_PROVIDER_LOCATIONS_PATH:
            return super().do_POST()
        body = json.loads(self.rfile.read(int(self.headers["Content-Length"])))
        with self.lock:
            self.calls.append((self.path, self.headers.get("Authorization"), body))
        query = body.get("query", "")
        locations = []
        if query in ("New York", "New Jersey"):
            locations = [{"location_id": "019a5d6e-0000-7000-8000-%012x" % len(query), "location_type": "region",
                          "name": query, "country_code": "us"}]
        raw = json.dumps({"locations": locations}).encode()
        self.send_response(200)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(raw)))
        self.end_headers()
        self.wfile.write(raw)


def self_test(out=sys.stdout):
    server = http.server.ThreadingHTTPServer(("127.0.0.1", 0), MockApi)
    threading.Thread(target=server.serve_forever, daemon=True).start()
    try:
        MockApi.calls.clear()
        api = ue.Api("http://127.0.0.1:%d" % server.server_address[1], "self-test-root-jwt")
        proxy = run(api, ["New York", "New Jersey", "Vermont"], "strict", 2, ue.DEFAULT_ECHO_URL, False, out,
                    echo=ue.mock_echo, sleep=lambda seconds: None)
        assert proxy is not None
        creates = [body for path, _, body in MockApi.calls if path == ue.AUTH_CLIENT_PATH]
        assert len(creates) == 1, creates
        config = creates[0]["proxy_config"]
        assert config["exit_class"] == "residential" and config["unique_exit_replace"] == "strict"
        assert len(config["exit_location_ids"]) == 2, config
        print("self-test ok", file=out)
    finally:
        server.shutdown()
        server.server_close()


def main(argv=None):
    parser = argparse.ArgumentParser(description="Create a residential-locked, strict hosted proxy (Pro).")
    parser.add_argument("--states", default="east",
                        help='"east" (the default) or a comma-separated list of US state names')
    parser.add_argument("--replace", choices=REPLACE_MODES, default="strict",
                        help="strict (default) stops traffic when a check finds the exit failing; manual holds; auto moves to a new exit")
    parser.add_argument("--checks", type=int, default=3, help="IP checks through the proxy")
    parser.add_argument("--echo-url", default=ue.DEFAULT_ECHO_URL, help="an IP echo reached through the proxy")
    parser.add_argument("--keep", action="store_true", help="keep the proxy instead of removing it")
    parser.add_argument("--self-test", action="store_true", help="run against a loopback mock API; no network")
    args = parser.parse_args(argv)
    if args.self_test:
        self_test()
        return 0
    states = list(US_EAST) if args.states == "east" else [s.strip() for s in args.states.split(",") if s.strip()]
    api = ue.Api(os.environ.get("URNETWORK_API_URL", ue.DEFAULT_API_URL), os.environ.get("URNETWORK_ROOT_JWT", ""))
    run(api, states, args.replace, max(1, args.checks), args.echo_url, args.keep, sys.stdout)
    return 0


if __name__ == "__main__":
    sys.exit(main())
