# SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
# SPDX-License-Identifier: Apache-2.0

import base64
from copy import deepcopy
import json
from pathlib import Path
import tempfile
import unittest

import httpx2
from pydantic import TypeAdapter
from pydantic_ai import ModelRetry
from pydantic_ai.messages import ModelResponse, ToolCallPart

from nemocua_agent.clients import ServiceClients, ServiceError
from nemocua_agent.config import load_settings, ServiceSettings
from nemocua_agent.interaction_models import Action
from test_config import VALID
import test_executor as fixtures

from interaction_fixtures import PNG, image_payload, screenshot


class InteractionTests(unittest.IsolatedAsyncioTestCase):
    async def asyncSetUp(self):
        self.temp = tempfile.TemporaryDirectory()
        self.addCleanup(self.temp.cleanup)
        self.root = Path(self.temp.name)
        config = self.root / "config.toml"
        config.write_text(VALID)
        self.settings = load_settings(config, environ={})
        self.requests = []
        self.response = screenshot()
        self.status = 200
        self.artifact_status = 200
        self.artifact = base64.b64decode(PNG)

        def service(request):
            self.requests.append(request)
            if request.url.path.startswith("/artifacts/"):
                return httpx2.Response(self.artifact_status, content=self.artifact)
            return httpx2.Response(self.status, json=deepcopy(self.response))

        self.clients = ServiceClients(self.settings, transport=httpx2.MockTransport(service))
        self.addAsyncCleanup(self.clients.aclose)

    run_step = fixtures.ExecutorTests.run_step
    finish = staticmethod(fixtures.ExecutorTests.finish)

    async def test_https_default_and_legacy_configuration_rejected(self):
        self.assertEqual(ServiceSettings(base_host="target").computer_use_url, "https://target:8000")
        from pydantic import ValidationError
        with self.assertRaises(ValidationError):
            ServiceSettings(base_host="target", computer_api="legacy")

    async def test_removed_desktop_actions_cannot_reach_service(self):
        for action in ("click", "zoom", "click_element", "clipboard_read", "key_down"):
            with self.subTest(action=action), self.assertRaises(ModelRetry):
                await self.clients.interaction.computer(action)
        self.assertEqual(self.requests, [])
        self.assertFalse(hasattr(self.clients, "computer"))
        self.assertFalse(hasattr(self.clients, "remember_parser"))

    async def test_inline_and_artifact_screenshots_keep_state_and_geometry(self):
        for disposition in ("inline", "artifact"):
            self.response = screenshot(image_payload(disposition))
            self.requests.clear()
            result = await self.clients.interaction.computer(root_id="root_test")
            state = result["data"]["state"]
            self.assertEqual(state["screenshot"], PNG)
            self.assertEqual(state["header"]["state_id"], "state_test")
            self.assertNotIn("base64", state["image"])
            self.assertEqual(self.requests[0].url.params["root_id"], "root_test")
            self.assertTrue(all(r.headers["Authorization"] == "Bearer service-secret" for r in self.requests))
        self.assertEqual(self.requests[-1].url.path, "/artifacts/artifact_test")
        self.assertEqual((await self.clients.observe_computer())["screenshot"], PNG)

    def grid_model(self, scale=1000):
        role = self.settings.model_for("computer_use")
        self.settings.models["computer_use"] = role.model_copy(update={"coordinate_scale": scale})

    async def test_grid_model_points_become_screenshot_pixels(self):
        self.grid_model()
        self.response = screenshot()
        self.response["data"]["state"]["geometry"] = {"image_width_px": 1920, "image_height_px": 1080}
        await self.clients.interaction.computer()
        self.response = {"ok": True, "request_id": "r", "warnings": [], "data": {
            "transaction_id": "t", "base_state_id": "state_test", "results": []}}
        point = lambda x, y, space="capture_px": {"point": {"space": space, "x": x, "y": y}}
        actions = [TypeAdapter(Action).validate_python(a) for a in (
            {"action": "click", "target": point(781.25, 833.33)},
            {"action": "click", "target": {"region": {"space": "capture_px", "x": 500, "y": 500,
                                                      "width": 100, "height": 50}}},
            {"action": "drag", "from": point(0, 0), "to": point(1000, 1000)},
            {"action": "click", "target": point(40, 30, "desktop_px")},
            {"action": "type_text", "target": {"focused": True}, "text": "hi"})]
        await self.clients.interaction.computer_action("state_test", actions)
        sent = json.loads(self.requests[-1].content)["actions"]
        self.assertEqual(sent[0]["target"]["point"], {"space": "capture_px", "x": 1500, "y": 900})
        self.assertEqual({k: sent[1]["target"]["region"][k] for k in ("x", "y", "width", "height")},
                         {"x": 960, "y": 540, "width": 192, "height": 54})
        # The grid's far edge is the last pixel, never one past it.
        self.assertEqual((sent[2]["from"]["point"]["x"], sent[2]["to"]["point"]["x"], sent[2]["to"]["point"]["y"]),
                         (0, 1919, 1079))
        self.assertEqual(sent[3]["target"]["point"], {"space": "desktop_px", "x": 40, "y": 30})
        self.assertEqual(sent[4]["target"], {"focused": True})

    async def test_grid_model_fraction_answers_are_read_as_fractions(self):
        self.grid_model()
        self.response = screenshot()
        self.response["data"]["state"]["geometry"] = {"image_width_px": 1920, "image_height_px": 1080}
        await self.clients.interaction.computer()
        self.response = {"ok": True, "request_id": "r", "warnings": [], "data": {"results": []}}
        point = lambda x, y: {"point": {"space": "capture_px", "x": x, "y": y}}
        actions = [TypeAdapter(Action).validate_python(a) for a in (
            {"action": "click", "target": point(0.94, 0.04)},     # Minimise, top right, as a fraction
            {"action": "click", "target": point(940, 40)},        # the same point on the grid
            {"action": "click", "target": point(0.5, 700)})]      # mixed: grid, not fractions
        await self.clients.interaction.computer_action("state_test", actions)
        sent = [a["target"]["point"] for a in json.loads(self.requests[-1].content)["actions"]]
        self.assertEqual([(p["x"], p["y"]) for p in sent], [(1805, 43), (1805, 43), (1, 756)])

    async def test_grid_model_needs_the_state_screenshot_and_pixel_models_are_unchanged(self):
        action = TypeAdapter(Action).validate_python(
            {"action": "click", "target": {"point": {"space": "capture_px", "x": 10, "y": 10}}})
        self.response = {"ok": True, "request_id": "r", "warnings": [], "data": {"results": []}}
        await self.clients.interaction.computer_action("state_unseen", [action])
        self.assertEqual(json.loads(self.requests[-1].content)["actions"][0]["target"]["point"]["x"], 10)
        self.grid_model()
        with self.assertRaises(ModelRetry) as caught:
            await self.clients.interaction.computer_action("state_unseen", [action])
        # The refusal points at what works on an accessibility state, not only at a screenshot.
        self.assertIn("desktop_px", str(caught.exception))
        desktop = TypeAdapter(Action).validate_python(
            {"action": "click", "target": {"point": {"space": "desktop_px", "x": 1805, "y": 43}}})
        await self.clients.interaction.computer_action("snapshot_state", [desktop])
        self.assertEqual(json.loads(self.requests[-1].content)["actions"][0]["target"]["point"]["x"], 1805)
        # Ref and focused targets have no screenshot points: they pass on any state, including
        # accessibility snapshot states, which carry no screenshot size.
        refs = [TypeAdapter(Action).validate_python(a) for a in (
            {"action": "press", "target": {"ref": "@e12"}},
            {"action": "type_text", "target": {"focused": True}, "text": "hi"})]
        await self.clients.interaction.computer_action("snapshot_state", refs)
        sent = json.loads(self.requests[-1].content)["actions"]
        self.assertEqual([a["target"] for a in sent], [{"ref": "@e12"}, {"focused": True}])

    async def test_expired_and_corrupt_artifacts_retain_transaction_facts(self):
        for status, body in ((404, b"expired"), (200, b"corrupt")):
            self.artifact_status, self.artifact = status, body
            self.response = {"ok": True, "data": {"transaction_id": "tx_test", "results": [
                {"execution": {"status": "failed"}, "dispatched": True,
                 "successor": {"visual": {"image": image_payload("artifact")}}}]}}
            action = TypeAdapter(Action).validate_python(
                {"action": "click", "target": {"point": {"space": "capture_px", "x": 0, "y": 0}}})
            result = await self.clients.interaction.computer_action("state_test", [action])
            evidence = result["data"]["results"][0]
            self.assertTrue(evidence["dispatched"])
            self.assertEqual(evidence["execution"]["status"], "failed")
            self.assertIn("observation_error", evidence["successor"]["visual"])

    async def test_action_tool_uses_observed_state_and_typed_payload(self):
        calls = 0

        def model(messages, info):
            nonlocal calls
            calls += 1
            if calls == 1:
                names = {tool.name for tool in info.function_tools}
                self.assertTrue({"computer", "computer_action", "accessibility"} <= names)
                return ModelResponse(parts=[ToolCallPart("computer", {"action": "screenshot"}, "observe")])
            if calls == 2:
                self.response = {"ok": True, "data": {"transaction_id": "tx_test",
                    "results": [{"dispatched": True, "execution": {"status": "dispatched"}}]}}
                return ModelResponse(parts=[ToolCallPart("computer_action", {
                    "state_id": "state_test", "idempotency_key": "intent_test",
                    "actions": [{"action": "click", "count": 3,
                                 "target": {"point": {"space": "capture_px", "x": 0, "y": 0}}}],
                }, "click")])
            return self.finish(messages)

        result = await self.run_step(model, profile="computer_use")
        self.assertEqual(result.status, "completed", result.error)
        self.assertEqual([r.url.path for r in self.requests], ["/screenshot/", "/actions"])
        payload = json.loads(self.requests[-1].content)
        self.assertEqual(payload["state_id"], "state_test")
        self.assertEqual(payload["actions"][0]["count"], 3)
        self.assertEqual(payload["idempotency_key"], "intent_test")
        self.assertTrue(Path(result.observations[0].artifacts[0]).exists())
        self.assertNotIn(PNG, json.dumps(result.observations[0].result))
        self.assertEqual(result.observations[1].arguments["actions"], [{"action": "click"}])

    async def test_accessibility_state_and_ref_are_forwarded_without_nulls(self):
        self.response = {"ok": True, "data": {"state_id": "state_semantic"}}
        for command, kwargs, expected in [
            ("snapshot", {"root_id": "root_test"}, {"scope": {"type": "root", "root_id": "root_test"},
                "view": "actionable", "retain": True, "max_nodes": 100}),
            ("search", {"state_id": "state_semantic", "query": "Save"},
                {"state_id": "state_semantic", "query": "Save", "limit": 100}),
            ("inspect", {"state_id": "state_semantic", "ref": "@e1", "fields": ["value"]},
                {"state_id": "state_semantic", "ref": "@e1", "fields": ["value"], "refresh": False}),
            ("read_text", {"state_id": "state_semantic", "ref": "@e1"},
                {"state_id": "state_semantic", "ref": "@e1", "offset": 0, "length": 4096, "source": "snapshot"}),
        ]:
            await self.clients.interaction.accessibility(command, **kwargs)
            self.assertEqual(json.loads(self.requests[-1].content), expected)
        self.assertEqual(self.requests[-1].url.path, "/accessibility/read-text")
        before = len(self.requests)
        with self.assertRaises(ModelRetry):
            await self.clients.interaction.accessibility("inspect", state_id="state_test", ref="@e1")
        self.assertEqual(len(self.requests), before)

    async def test_envelope_failure_is_not_success_and_actions_are_not_retried(self):
        for response in ({"ok": False, "error": {"code": "STALE_STATE"}}, {"ok": True, "data": []}):
            self.response = response
            with self.assertRaises(ServiceError):
                await self.clients.interaction.computer()
        self.assertEqual(len(self.requests), 2)

    async def test_terminal_nonzero_exit_retains_output_and_error(self):
        self.response = {"success": False, "return_code": 7, "output": "build output",
                         "error": "Command exited with status 7", "working_directory": "/work"}
        result = await self.clients.terminal("run", shell_command="build")
        self.assertEqual(result, self.response)
        self.assertEqual(len(self.requests), 1)

    async def test_stale_state_requests_fresh_evidence_but_server_failure_is_uncertain(self):
        action = TypeAdapter(Action).validate_python({"action": "press", "target": {"ref": "@e1"}})
        self.response = {"ok": False, "error": {"code": "state_expired", "message": "private detail"}}
        self.status = 410
        with self.assertRaises(ModelRetry) as caught:
            await self.clients.interaction.computer_action("state_test", [action])
        self.assertIn("fresh observation", str(caught.exception))
        self.assertNotIn("private detail", str(caught.exception))
        self.status = 500
        with self.assertRaises(ServiceError) as caught:
            await self.clients.interaction.computer_action("state_test", [action])
        self.assertTrue(caught.exception.uncertain)
        self.assertEqual(len(self.requests), 2)

    async def test_admission_rejections_are_definite_and_only_correctable_errors_retry(self):
        action = TypeAdapter(Action).validate_python({"action": "press", "target": {"ref": "@e1"}})
        for status, code, retry in (
            (400, "invalid_request", True), (422, "validation_error", True),
            (409, "visual_focus_precondition_failed", True),
            (401, "invalid_bearer", False), (403, "scope_required", False),
            (403, "policy_refused", False), (429, "rate_limited", False),
            (409, "idempotency_conflict", False), (400, "unknown-private-code", False),
        ):
            with self.subTest(code=code):
                self.status = status
                self.response = {"ok": False, "error": {"code": code, "message": "secret"}}
                with self.assertRaises(ModelRetry if retry else ServiceError) as caught:
                    await self.clients.interaction.computer_action("state_test", [action])
                self.assertNotIn("secret", str(caught.exception))
                if not retry:
                    self.assertFalse(caught.exception.uncertain)
                    self.assertNotIn(code, str(caught.exception))
        for response in ({"detail": "proxy error"}, {"ok": False, "error": "malformed"}):
            self.status, self.response = 400, response
            with self.assertRaises(ServiceError) as caught:
                await self.clients.interaction.computer_action("state_test", [action])
            self.assertTrue(caught.exception.uncertain)


class SplitChordTests(unittest.TestCase):
    def actions(self, *items):
        return TypeAdapter(list[Action]).validate_python(list(items))

    def dumped(self, actions):
        from nemocua_agent.interaction_models import join_split_chords
        return [a.model_dump(by_alias=True) for a in join_split_chords(actions)]

    def test_lone_modifier_then_letter_becomes_one_hotkey(self):
        focused = {"focused": True}
        for first in ({"action": "key_press", "target": focused, "key": "ctrl"},
                      {"action": "hold_key", "target": focused, "key": "ctrl", "duration_ms": 500},
                      {"action": "hotkey", "target": focused, "keys": ["ctrl"]}):
            out = self.dumped(self.actions(first, {"action": "key_press", "target": focused, "key": "s"}))
            self.assertEqual(out, [{"action": "hotkey", "target": focused, "keys": ["ctrl", "s"]}])

    def test_two_modifiers_and_a_hotkey_are_joined_without_duplicates(self):
        focused = {"focused": True}
        out = self.dumped(self.actions({"action": "key_press", "target": focused, "key": "ctrl"},
                                       {"action": "key_press", "target": focused, "key": "shift"},
                                       {"action": "hotkey", "target": focused, "keys": ["ctrl", "z"]}))
        self.assertEqual(out, [{"action": "hotkey", "target": focused, "keys": ["ctrl", "shift", "z"]}])

    def test_other_sequences_are_unchanged(self):
        focused = {"focused": True}
        click = {"action": "click", "target": {"point": {"space": "capture_px", "x": 1, "y": 2}}}
        cases = [
            [{"action": "hotkey", "target": focused, "keys": ["ctrl", "s"]},
             {"action": "key_press", "target": focused, "key": "a"}],
            [{"action": "key_press", "target": focused, "key": "shift"}, click],
            [{"action": "key_press", "target": focused, "key": "ctrl"},
             {"action": "key_press", "target": focused, "key": "z", "presses": 3}],
            [{"action": "key_press", "target": focused, "key": "ctrl"}],
            [{"action": "type_text", "target": focused, "text": "ctrl"}],
        ]
        for case in cases:
            actions = self.actions(*case)
            self.assertEqual(self.dumped(actions), [a.model_dump(by_alias=True) for a in actions])
