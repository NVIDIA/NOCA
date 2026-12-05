# SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
# SPDX-License-Identifier: Apache-2.0

"""Per-model adjustments to how tools are presented, and generic repair of tool arguments."""

from __future__ import annotations

from copy import deepcopy
from dataclasses import replace
import json

from pydantic_ai.capabilities import AbstractCapability


def needs_flat_actions(model_name: str) -> bool:
    """Gemini behind an OpenAI-compatible gateway drops large unions inside arrays,
    so it never sees the action types and sends strings instead of objects."""
    return "gemini" in model_name.lower()


def _merge(forms: list[dict]) -> dict:
    """One property schema accepting what any action variant accepts for it."""
    unique = list({json.dumps(f, sort_keys=True): f for f in forms}.values())
    if len(unique) == 1:
        return unique[0]
    if all(f.get("type") in ("integer", "number") for f in unique):
        merged = {k: v for k, v in unique[0].items() if k not in ("default", "minimum", "maximum")}
        if all("minimum" in f for f in unique):
            merged["minimum"] = min(f["minimum"] for f in unique)
        if all("maximum" in f for f in unique):
            merged["maximum"] = max(f["maximum"] for f in unique)
        return merged
    options = []
    for form in unique:
        for option in form.get("anyOf", [form]):
            if option not in options:
                options.append({k: v for k, v in option.items() if k not in ("title", "default")})
    return {"anyOf": options}


def flatten_actions(schema: dict) -> dict:
    """Present computer_action's actions as one object type keyed by `action`.

    The discriminated union is unchanged for validation, which still applies each
    action's exact fields and limits; only the advertised schema is flattened.
    """
    items = schema.get("properties", {}).get("actions", {}).get("items", {})
    variants = items.get("oneOf") or items.get("anyOf")
    if not variants:
        return schema
    defs = schema.get("$defs", {})
    resolve = lambda s: defs[s["$ref"].rsplit("/", 1)[-1]] if "$ref" in s else s
    kinds, fields, usage = [], {}, []
    for variant in map(resolve, variants):
        names = []
        for name, prop in variant.get("properties", {}).items():
            if name == "action":
                values = prop.get("enum") or ([prop["const"]] if "const" in prop else [])
                kinds += values
                label = "/".join(values)
                continue
            fields.setdefault(name, []).append(prop)
            names.append(name + ("*" if name in variant.get("required", ()) else ""))
        usage.append(f"{label}: {', '.join(names) or 'no fields'}")
    flattened = deepcopy(schema)
    flattened["properties"]["actions"]["items"] = {
        "type": "object",
        "properties": {"action": {"type": "string", "enum": list(dict.fromkeys(kinds))},
                       **{name: _merge(forms) for name, forms in fields.items()}},
        "required": ["action"],
        "description": "One action object. Include only the fields its action uses "
                       "(* = required): " + "; ".join(usage),
    }
    return flattened


# Vertex rejects tool schemas with length limits nested in this one (HTTP 400).
_UNSUPPORTED = {"minLength", "maxLength", "minItems", "maxItems"}


def without_length_limits(schema):
    """Drop length limits from the advertised schema; validation still enforces them."""
    if isinstance(schema, dict):
        return {k: without_length_limits(v) for k, v in schema.items() if k not in _UNSUPPORTED}
    if isinstance(schema, list):
        return [without_length_limits(v) for v in schema]
    return schema


class FlatActionSchema(AbstractCapability):
    async def prepare_tools(self, ctx, tool_defs):
        return [replace(t, parameters_json_schema=without_length_limits(flatten_actions(t.parameters_json_schema)))
                if t.name == "computer_action" else t for t in tool_defs]

    async def before_tool_validate(self, ctx, *, call, tool_def, args):
        if call.tool_name != "computer_action":
            return args
        decoded = json.loads(args) if isinstance(args, str) else args
        if not isinstance(decoded, dict) or not isinstance(decoded.get("actions"), list):
            return args
        actions = []
        for action in decoded["actions"]:
            if isinstance(action, str):
                try:
                    action = json.loads(action)
                except ValueError:
                    pass  # Validation reports it.
            if isinstance(action, dict):
                # Flattened fields a model fills with null are not part of that action.
                action = {k: v for k, v in action.items() if v is not None}
            actions.append(action)
        return {**decoded, "actions": actions}


def _options(schema, defs) -> list[dict]:
    """The concrete schemas a value may match: $ref resolved, anyOf/oneOf/allOf expanded."""
    options, pending = [], [schema]
    while pending and len(options) + len(pending) < 200:
        current = pending.pop(0)
        if not isinstance(current, dict):
            continue
        if "$ref" in current:
            target = defs.get(current["$ref"].rsplit("/", 1)[-1])
            if target is not None:
                pending.append(target)
            continue
        branches = current.get("anyOf") or current.get("oneOf") or current.get("allOf")
        if branches:
            pending.extend(branches)
            continue
        options.append(current)
    return options


def _accepts_text(options: list[dict]) -> bool:
    for option in options:
        kind = option.get("type")
        kinds = kind if isinstance(kind, list) else [kind] if kind else []
        if "string" in kinds or isinstance(option.get("const"), str):
            return True
        if any(isinstance(value, str) for value in option.get("enum", ())):
            return True
        if not kinds and not any(key in option for key in
                                 ("properties", "items", "const", "enum", "additionalProperties")):
            return True  # Unconstrained: any value, text included.
    return False


def _matches(option: dict, value: dict) -> bool:
    """Whether an object branch fits the value's discriminator-like fields (const/enum)."""
    for name, prop in option.get("properties", {}).items():
        if name not in value or not isinstance(prop, dict):
            continue
        if "const" in prop and value[name] != prop["const"]:
            return False
        if "enum" in prop and value[name] not in prop["enum"]:
            return False
    return True


def _recover_leaked_fields(value: dict, objects: list[dict], defs, path, repaired) -> dict:
    """Split a string field that also holds the object's later fields.

    Observed: "steps": '[...], "requirements": [...]' -- the model closed the steps array, then
    wrote the remaining fields inside the same string. Read as the object's own text
    ('{"steps": <string>}'), it parses into fields the schema defines. Applied only to fields that
    cannot hold text, only when every recovered name is a property of the object, and never over a
    different value the object already has.
    """
    names = {name for o in objects for name in o.get("properties", {})}
    for key, item in list(value.items()):
        if not isinstance(item, str) or item.strip()[:1] not in ("{", "["):
            continue
        forms = [o["properties"][key] for o in objects if key in o.get("properties", {})]
        if not forms or _accepts_text(_options({"anyOf": forms}, defs)):
            continue
        try:
            json.loads(item)
            continue  # Plain JSON text: the decoder below handles it.
        except ValueError:
            pass
        text = "{%s: %s}" % (json.dumps(key), item.strip())
        try:
            merged, end = json.JSONDecoder().raw_decode(text)
        except ValueError:
            continue
        if (not isinstance(merged, dict) or len(merged) < 2 or not set(merged) <= names
                or text[end:].strip("} \t\r\n")):
            continue
        if any(name != key and value.get(name) not in (None, "", [], {}) and value[name] != merged[name]
               for name in merged):
            continue
        value = {**value, **merged}
        repaired.append(f"{path}.{key}+{'+'.join(n for n in merged if n != key)}")
    return value


def _leading_json(text: str):
    """The JSON object or list a string starts with, when only a separator and leftovers follow.

    Observed (Nemotron): "steps": '[...],' or '[...], "requirements": [...]' -- the model closed
    the list, then kept writing the enclosing object's separator or later fields inside the same
    string. The leading value is complete; what follows a comma is dropped (later fields the
    object already has are recovered separately when they do not conflict).
    """
    try:
        parsed, end = json.JSONDecoder().raw_decode(text.strip())
    except ValueError:
        return None
    rest = text.strip()[end:].lstrip()
    return parsed if isinstance(parsed, (dict, list)) and (not rest or rest.startswith(",")) else None


def _decode(value, schema, defs, path, repaired):
    options = _options(schema, defs)
    if not options:
        return value
    if isinstance(value, str) and not _accepts_text(options) and value.strip()[:1] in ("{", "["):
        try:
            parsed = json.loads(value)
        except ValueError:
            parsed = _leading_json(value)
        if isinstance(parsed, (dict, list)):
            repaired.append(path)
            value = parsed
    if isinstance(value, dict):
        objects = [o for o in options if "properties" in o or "additionalProperties" in o]
        objects = [o for o in objects if _matches(o, value)] or objects
        value = _recover_leaked_fields(value, objects, defs, path, repaired)
        result = {}
        for name, item in value.items():
            forms = [o["properties"][name] for o in objects if name in o.get("properties", {})]
            forms = forms or [o["additionalProperties"] for o in objects
                              if isinstance(o.get("additionalProperties"), dict)]
            result[name] = _decode(item, {"anyOf": forms}, defs, f"{path}.{name}", repaired) if forms else item
        return result
    if isinstance(value, list):
        forms = [o["items"] for o in options if isinstance(o.get("items"), dict)]
        if forms:
            return [_decode(item, {"anyOf": forms}, defs, f"{path}[{index}]", repaired)
                    for index, item in enumerate(value)]
    return value


def decode_json_strings(args: dict, schema: dict) -> tuple[dict, list[str]]:
    """Replace JSON text with the object or list it encodes where the schema cannot hold text.

    Without a decoding grammar some models (Nemotron 3.5 Super VL under tool_choice=auto) write a
    nested object or array as a JSON string, e.g. "actions": "[{...}]". Strict validation then
    rejects every retry. Guided only by the tool's own schema, so it applies to every tool and
    depth; fields that accept text keep their text. Returns the arguments and the repaired paths.
    """
    repaired: list[str] = []
    return _decode(args, schema, schema.get("$defs", {}), "$", repaired), repaired
