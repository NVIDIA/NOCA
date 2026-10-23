# SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
# SPDX-License-Identifier: Apache-2.0

"""Opt-in schema compatibility for OpenAI-compatible model endpoints."""

from __future__ import annotations

from pydantic_ai.profiles.openai import OpenAIJsonSchemaTransformer


def whole_string_pattern(pattern: str) -> str:
    """The same constraint for decoders that match a pattern against the whole string.

    JSON Schema searches for a pattern anywhere in the string, but some grammar-constrained
    decoders (tool_choice="required" on Nemotron's serving stack) match the whole string, so
    "\\S" (not blank) allowed exactly one character and every such field came back as "N". Padding
    an unanchored side with [\\s\\S]* means the same under either reading.
    """
    start = "" if pattern.startswith("^") else r"^[\s\S]*"
    end = "" if pattern.endswith("$") and not pattern.endswith(r"\$") else r"[\s\S]*$"
    if not start and not end:
        return pattern
    return f"{start}(?:{pattern}){end}" if start and end else (
        f"{start}(?:{pattern})" if start else f"(?:{pattern}){end}")


class TaggedUnionJsonSchemaTransformer(OpenAIJsonSchemaTransformer):
    """Adapt distinctly tagged unions and string patterns without dropping validation constraints.

    The SDK owns schema traversal and its normal provider transformations. This
    additional compatibility mode retains references and array bounds; local
    Pydantic validation always uses the original models.
    """

    def _tag_values(self, branch, name):
        visited = set()
        while isinstance(branch, dict) and "$ref" in branch:
            ref = branch["$ref"]
            if (set(branch) - {"$ref", "title", "description"}
                    or not isinstance(ref, str) or not ref.startswith("#/$defs/")
                    or "/" in ref.removeprefix("#/$defs/") or ref in visited):
                return None
            visited.add(ref)
            key = ref.removeprefix("#/$defs/").replace("~1", "/").replace("~0", "~")
            branch = self.defs.get(key)
        if (not isinstance(branch, dict) or branch.get("type") != "object"
                or name not in branch.get("required", [])):
            return None
        tag = branch.get("properties", {}).get(name)
        if not isinstance(tag, dict):
            return None
        values = [tag["const"]] if "const" in tag else tag.get("enum")
        if (not isinstance(values, list) or not values
                or not all(isinstance(value, str) for value in values)):
            return None
        if "const" in tag and "enum" in tag and tag["const"] not in tag["enum"]:
            return None
        return set(values)

    def _distinct_tags(self, schema):
        discriminator = schema.get("discriminator")
        branches = schema.get("oneOf")
        if ("anyOf" in schema or not isinstance(discriminator, dict)
                or not isinstance(discriminator.get("propertyName"), str)
                or not isinstance(branches, list) or len(branches) < 2):
            return False
        seen = set()
        for branch in branches:
            values = self._tag_values(branch, discriminator["propertyName"])
            if not values or seen & values:
                return False
            seen.update(values)
        return True

    def transform(self, schema):
        pattern = schema.get("pattern")
        if isinstance(pattern, str):
            schema["pattern"] = whole_string_pattern(pattern)
        if self._distinct_tags(schema):
            schema["anyOf"] = schema.pop("oneOf")
        # Avoid overwriting an existing enum: both constraints must still hold.
        if "const" in schema and "enum" not in schema:
            schema["enum"] = [schema.pop("const")]
        return super().transform(schema)
