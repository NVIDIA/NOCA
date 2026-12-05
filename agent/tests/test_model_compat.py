# SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
# SPDX-License-Identifier: Apache-2.0

"""Gemini sees computer_action's actions as one flat object; validation is unchanged."""
import asyncio
import json
import unittest
from types import SimpleNamespace

from pydantic import TypeAdapter
from pydantic_ai.tools import ToolDefinition

from nemocua_agent.interaction_models import Action
from nemocua_agent.model_compat import FlatActionSchema, flatten_actions, needs_flat_actions


def computer_action_schema():
    actions = TypeAdapter(list[Action]).json_schema()
    return {"type": "object", "$defs": actions.pop("$defs"),
            "properties": {"state_id": {"type": "string"}, "actions": actions}, "required": ["state_id", "actions"]}


class FlatActionTests(unittest.TestCase):
    def test_only_gemini_models_get_the_flat_schema(self):
        for name in ("gcp/google/gemini-3.8-flash", "Gemini-Pro"):
            self.assertTrue(needs_flat_actions(name))
        for name in ("openai/openai/gpt-6-astra", "azure/anthropic/claude-opus-5"):
            self.assertFalse(needs_flat_actions(name))

    def test_flat_schema_lists_every_action_and_no_union_in_items(self):
        schema = computer_action_schema()
        items = flatten_actions(schema)["properties"]["actions"]["items"]
        variants = schema["properties"]["actions"]["items"]["oneOf"]
        kinds = {k for v in variants for k in
                 (schema["$defs"][v["$ref"].rsplit("/", 1)[-1]]["properties"]["action"].get("enum")
                  or [schema["$defs"][v["$ref"].rsplit("/", 1)[-1]]["properties"]["action"]["const"]])}
        self.assertEqual(set(items["properties"]["action"]["enum"]), kinds)
        self.assertNotIn("oneOf", items)
        self.assertEqual(items["required"], ["action"])
        self.assertIn("click:", items["description"])
        self.assertIn("hotkey: target*", items["description"])  # Required fields are marked.
        # Fields that differ between actions accept every variant's form.
        self.assertIn("anyOf", items["properties"]["target"])
        self.assertNotIn("default", items["properties"]["duration_ms"])
        # The original schema is untouched; validation still uses it.
        self.assertIn("oneOf", schema["properties"]["actions"]["items"])

    def test_arguments_from_the_flat_schema_still_validate_as_exact_actions(self):
        capability = FlatActionSchema()
        call = SimpleNamespace(tool_name="computer_action")
        raw = {"state_id": "s1", "actions": [
            {"action": "click", "target": {"point": {"space": "capture_px", "x": 1, "y": 2}},
             "count": 2, "text": None, "keys": None},
            json.dumps({"action": "hotkey", "keys": ["ctrl", "s"], "target": {"focused": True}})]}
        args = asyncio.run(capability.before_tool_validate(None, call=call, tool_def=None, args=json.dumps(raw)))
        actions = TypeAdapter(list[Action]).validate_python(args["actions"])
        self.assertEqual([type(a).__name__ for a in actions], ["Click", "Hotkey"])
        # Other tools are left alone.
        other = SimpleNamespace(tool_name="computer")
        self.assertEqual(asyncio.run(capability.before_tool_validate(None, call=other, tool_def=None, args=raw)), raw)

    def test_prepare_tools_changes_only_computer_action(self):
        tools = [ToolDefinition(name="computer_action", parameters_json_schema=computer_action_schema()),
                 ToolDefinition(name="computer", parameters_json_schema={"type": "object", "properties": {}})]
        prepared = asyncio.run(FlatActionSchema().prepare_tools(None, tools))
        advertised = prepared[0].parameters_json_schema
        self.assertNotIn("oneOf", advertised["properties"]["actions"]["items"])
        # Vertex rejects nested length limits; validation still enforces them.
        for limit in ("minLength", "maxLength", "minItems", "maxItems"):
            self.assertNotIn(f'"{limit}"', json.dumps(advertised))
        self.assertIn("maxItems", json.dumps(tools[0].parameters_json_schema))
        self.assertIs(prepared[1], tools[1])


if __name__ == "__main__":
    unittest.main()


class JsonStringArgsTests(unittest.TestCase):
    """Without a decoding grammar, a model may send nested objects or lists as JSON strings."""

    def _decode(self, args):
        from nemocua_agent.model_compat import decode_json_strings
        return decode_json_strings(args, computer_action_schema())

    def test_actions_list_sent_as_json_string_is_decoded(self):
        actions = [{"action": "hotkey", "target": {"focused": True}, "keys": ["ctrl", "s"]}]
        args, repaired = self._decode({"state_id": "s1", "actions": json.dumps(actions)})
        self.assertEqual(repaired, ["$.actions"])
        self.assertEqual(type(TypeAdapter(list[Action]).validate_python(args["actions"])[0]).__name__, "Hotkey")

    def test_nested_target_sent_as_json_string_is_decoded(self):
        args, repaired = self._decode({"state_id": "s1", "actions": [
            {"action": "click", "target": '{"point": {"space": "capture_px", "x": 91, "y": 67}}'}]})
        self.assertEqual(repaired, ["$.actions[0].target"])
        self.assertEqual(TypeAdapter(list[Action]).validate_python(args["actions"])[0].target.point.x, 91)

    def test_text_fields_keep_json_text(self):
        raw = {"state_id": '{"a": 1}', "actions": [
            {"action": "type_text", "target": {"focused": True}, "text": '{"a": 1}'}]}
        args, repaired = self._decode(raw)
        self.assertEqual((args, repaired), (raw, []))

    def test_strings_that_are_not_json_are_left_for_validation(self):
        from pydantic import ValidationError
        args, repaired = self._decode({"state_id": "s1", "actions": [{"action": "click", "target": "the File menu"}]})
        self.assertEqual(repaired, [])
        with self.assertRaises(ValidationError):
            TypeAdapter(list[Action]).validate_python(args["actions"])

    def test_any_tool_schema_is_followed_through_refs(self):
        from nemocua_agent.model_compat import decode_json_strings
        schema = {"type": "object", "$defs": {"Step": {"type": "object", "properties": {
                      "id": {"type": "string"}, "deps": {"type": "array", "items": {"type": "string"}}}}},
                  "properties": {"steps": {"type": "array", "items": {"$ref": "#/$defs/Step"}},
                                 "note": {"anyOf": [{"type": "string"}, {"type": "null"}]}}}
        args, repaired = decode_json_strings(
            {"steps": '[{"id": "a", "deps": "[\\"b\\"]"}]', "note": "[1]"}, schema)
        self.assertEqual(args, {"steps": [{"id": "a", "deps": ["b"]}], "note": "[1]"})
        self.assertEqual(repaired, ["$.steps", "$.steps[0].deps"])

    def test_audit_hooks_repair_and_record_it(self):
        from nemocua_agent.audit import AuditHooks
        events = []
        hooks = AuditHooks(audit=events.append)
        call = SimpleNamespace(tool_name="computer_action", tool_call_id="c1")
        tool_def = ToolDefinition(name="computer_action", parameters_json_schema=computer_action_schema())
        actions = [{"action": "hotkey", "target": {"focused": True}, "keys": ["ctrl", "s"]}]
        args = asyncio.run(hooks.before_tool_validate(
            None, call=call, tool_def=tool_def, args=json.dumps({"state_id": "s1", "actions": json.dumps(actions)})))
        self.assertEqual(args["actions"], actions)
        self.assertEqual([(e["event"], e["paths"]) for e in events], [("tool_args_repaired", ["$.actions"])])
        valid = json.dumps({"state_id": "s1", "actions": actions})
        self.assertIs(asyncio.run(hooks.before_tool_validate(None, call=call, tool_def=tool_def, args=valid)), valid)
        self.assertEqual(len(events), 1)


class LeakedFieldsTests(unittest.TestCase):
    """A model may close one field's array, then write the object's later fields inside the same string."""

    SCHEMA = {"type": "object", "properties": {
        "steps": {"type": "array", "items": {"type": "object", "properties": {"id": {"type": "string"}}}},
        "requirements": {"type": "array", "items": {"type": "string"}},
        "note": {"type": "string"}}}

    def decode(self, args):
        from nemocua_agent.model_compat import decode_json_strings
        return decode_json_strings(args, self.SCHEMA)

    def test_later_fields_inside_a_list_string_are_recovered(self):
        leaked = '[{"id": "a"}, {"id": "b"}],\n"requirements": ["r1", "r2"]'
        fixed, paths = self.decode({"steps": leaked})
        self.assertEqual(fixed, {"steps": [{"id": "a"}, {"id": "b"}], "requirements": ["r1", "r2"]})
        self.assertEqual(paths, ["$.steps+requirements"])
        # A closing brace the model added for the object is tolerated.
        fixed, _ = self.decode({"steps": leaked + "}"})
        self.assertEqual(fixed["requirements"], ["r1", "r2"])

    def test_left_alone_when_unsafe(self):
        # Text fields and unparsable text stay as sent.
        for args in ({"note": '[1], "requirements": ["x"]'},
                     {"steps": '[{"id": "a"}, "requirements": ["x"]'}):
            fixed, paths = self.decode(args)
            self.assertEqual((fixed, paths), (args, []), args)

    def test_leading_list_is_kept_when_the_rest_cannot_be_recovered(self):
        # A trailing separator, unknown later fields, or a later field that conflicts with one the
        # object already has: the list the string starts with is kept, the leftovers are dropped.
        for args, expected in (
                ({"steps": '[{"id": "a"}],'}, {"steps": [{"id": "a"}]}),
                ({"steps": '[{"id": "a"}], "other": [1]'}, {"steps": [{"id": "a"}]}),
                ({"steps": '[{"id": "a"}], "requirements": ["x"]', "requirements": ["y"]},
                 {"steps": [{"id": "a"}], "requirements": ["y"]})):
            fixed, paths = self.decode(args)
            self.assertEqual(fixed, expected, args)
            self.assertEqual(paths, ["$.steps"], args)
        # Anything but a separator after the list is not a complete value: left alone.
        fixed, paths = self.decode({"steps": '[{"id": "a"}] trailing words'})
        self.assertEqual(paths, [])

    def test_same_value_already_present_is_not_a_conflict(self):
        fixed, paths = self.decode({"steps": '[{"id": "a"}], "requirements": ["x"]', "requirements": ["x"]})
        self.assertEqual(fixed, {"steps": [{"id": "a"}], "requirements": ["x"]})
        self.assertEqual(len(paths), 1)
