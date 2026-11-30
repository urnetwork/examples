"""Credential-free tests for residential_lock.py: the request shape, the state
lookup, the refusals and the whole flow against a loopback mock API. No network
and no installed packages."""
import io
import unittest

import residential_lock as rl
import unique_exit as ue

NEW_YORK = "019a5d6e-0000-7000-8000-000000000008"
NEW_JERSEY = "019a5d6e-0000-7000-8000-00000000000a"


class RequestTest(unittest.TestCase):
    def test_residential_strict_unique_exit_in_the_states(self):
        body = rl.residential_body([NEW_YORK, NEW_JERSEY])
        config = body["proxy_config"]
        self.assertIs(config["unique_exit"], True)
        self.assertEqual(config["exit_class"], "residential")
        self.assertEqual(config["unique_exit_replace"], "strict")
        self.assertEqual(config["exit_location_ids"], [NEW_YORK, NEW_JERSEY])
        self.assertEqual(config["initial_device_state"], {"country_code": "us"})

    def test_rejects_what_the_server_refuses(self):
        with self.assertRaises(ValueError):
            rl.residential_body([])
        with self.assertRaises(ValueError):
            rl.residential_body([NEW_YORK] * (rl.MAX_EXIT_LOCATIONS + 1))
        with self.assertRaises(ValueError):
            rl.residential_body([NEW_YORK], replace="sticky")

    def test_us_east_is_the_census_northeast_and_south_atlantic(self):
        self.assertEqual(len(rl.US_EAST), 18)
        self.assertIn("District of Columbia", rl.US_EAST)
        self.assertNotIn("Ohio", rl.US_EAST)


class StateLookupTest(unittest.TestCase):
    def test_keeps_us_regions_by_name_in_order(self):
        locations = [
            {"location_id": NEW_JERSEY, "location_type": "region", "name": "New Jersey", "country_code": "us"},
            # a city of the same name, and a region elsewhere, are not the state
            {"location_id": "019a5d6e-0000-7000-8000-000000000001", "location_type": "city",
             "name": "New York", "country_code": "us"},
            {"location_id": "019a5d6e-0000-7000-8000-000000000002", "location_type": "region",
             "name": "Georgia", "country_code": "ge"},
            {"location_id": NEW_YORK, "location_type": "region", "name": "New York", "country_code": "us"},
            "not a location",
        ]
        self.assertEqual(rl.state_location_ids(locations, ["New York", "Georgia", "New Jersey"]),
                         [NEW_YORK, NEW_JERSEY])


class RefusalTest(unittest.TestCase):
    def test_says_what_to_do(self):
        self.assertIn("Pro", rl.describe_refusal(ue.Refused("x", upgrade=True)))
        self.assertIn("add states", rl.describe_refusal(ue.Refused("x", no_unique_supply=True)))


class FlowTest(unittest.TestCase):
    def test_self_test_creates_one_locked_proxy_and_removes_it(self):
        out = io.StringIO()
        rl.self_test(out=out)
        self.assertIn("self-test ok", out.getvalue())
        self.assertIn("removed the proxy", out.getvalue())
        self.assertNotIn("self-test-root-jwt", out.getvalue())

    def test_a_pending_strict_exit_is_explained(self):
        # a strict proxy's new exit reads pending until the proxy confirms it,
        # and carries nothing until then
        out = io.StringIO()
        rl.self_test(out=out)
        self.assertIn("pending since", out.getvalue())
        self.assertIn("carries nothing until it confirms its exit", out.getvalue())

    def test_a_strict_proxy_that_is_not_confirmed_yet_is_retried(self):
        attempts = []

        def echo(url, echo_url):
            attempts.append(url)
            if len(attempts) == 1:
                raise ConnectionError("the strict proxy is not confirmed yet")
            return "192.0.2.7"

        out = io.StringIO()
        seen = rl.check_exit({"https_proxy_url": "https://tok.proxy.example:443"}, ue.DEFAULT_ECHO_URL, 2, out,
                             echo=echo, sleep=lambda seconds: None)
        self.assertEqual(seen, ["192.0.2.7"])
        self.assertEqual(len(attempts), 3)


if __name__ == "__main__":
    unittest.main()
