# SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
# SPDX-License-Identifier: Apache-2.0

"""Agent tool schemas for the Computer Interaction v1 action contract.

Verified against nemocua-services main-ax (852fe1a). The service owns state validation,
capability checks, action admission and execution; these models describe inputs.
"""

import json
from typing import Annotated, Any, Literal, get_args, get_origin

from pydantic import BaseModel, ConfigDict, Field, model_validator


def _accepts_text(annotation: Any) -> bool:
    """Whether a field can hold a plain string (str, Literal strings, unions containing either)."""
    if annotation is str:
        return True
    origin = get_origin(annotation)
    if origin is Literal:
        return any(isinstance(value, str) for value in get_args(annotation))
    if origin is Annotated:
        return _accepts_text(get_args(annotation)[0])
    return any(_accepts_text(arg) for arg in get_args(annotation))


class Input(BaseModel):
    model_config = ConfigDict(extra="forbid", allow_inf_nan=False)

    @model_validator(mode="before")
    @classmethod
    def _decode_json_objects(cls, data: Any) -> Any:
        """Read an object sent as a JSON string where the schema expects an object.

        Without a decoding grammar (tool_choice=auto), Nemotron 3.5 Super VL sometimes writes a
        nested object as a string, e.g. "target": "{\"point\": {...}}"; strict validation then
        rejected every retry and the step failed. Only fields that are not strings are decoded.
        """
        if not isinstance(data, dict):
            return data
        decoded = dict(data)
        for name, value in data.items():
            field = cls.model_fields.get(name)
            if field is None or _accepts_text(field.annotation) or not isinstance(value, str):
                continue
            text = value.strip()
            if not text.startswith("{"):
                continue
            try:
                parsed = json.loads(text)
            except ValueError:
                continue
            if isinstance(parsed, dict):
                decoded[name] = parsed
        return decoded


class Point(Input):
    space: Literal["capture_px", "model_px", "desktop_px", "display_px"]
    x: float
    y: float


class PointTarget(Input):
    point: Point


class Region(Point):
    width: float = Field(gt=0, le=1_000_000_000)
    height: float = Field(gt=0, le=1_000_000_000)
    anchor: Literal["center", "top_left", "top", "top_right", "left", "right",
                    "bottom_left", "bottom", "bottom_right"] = "center"


class RegionTarget(Input):
    region: Region


class RefTarget(Input):
    ref: str = Field(max_length=128, pattern=r"^@e[1-9][0-9]*$")


class FocusedTarget(Input):
    focused: Literal[True]


PointerTarget = PointTarget | RegionTarget
Button = Literal["left", "right", "middle"]


class Click(Input):
    action: Literal["click"]
    target: RefTarget | PointerTarget
    button: Button = "left"
    count: int = Field(default=1, ge=1, le=3)
    interval_ms: int = Field(default=100, ge=0, le=10_000)


class Move(Input):
    action: Literal["move_pointer"]
    target: PointerTarget
    duration_ms: int = Field(default=0, ge=0, le=120_000)


class MouseDown(Input):
    action: Literal["mouse_down"]
    target: PointerTarget
    button: Button = "left"


class MouseUp(Input):
    action: Literal["mouse_up"]
    button: Button = "left"


class Drag(Input):
    action: Literal["drag"]
    from_: PointerTarget = Field(alias="from")
    to: PointerTarget
    button: Button = "left"
    duration_ms: int = Field(default=800, ge=0, le=120_000)
    steps: int = Field(default=20, ge=1, le=10_000)


class Scroll(Input):
    action: Literal["scroll"]
    target: RefTarget | PointerTarget
    direction: Literal["up", "down", "left", "right"]
    amount: int = Field(ge=1, le=10_000)


class ScrollDelta(Input):
    action: Literal["scroll_delta"]
    target: PointerTarget
    delta_x: int = Field(ge=-1_000_000, le=1_000_000)
    delta_y: int = Field(ge=-1_000_000, le=1_000_000)

    @model_validator(mode="after")
    def nonzero(self):
        if self.delta_x == self.delta_y == 0:
            raise ValueError("at least one scroll delta must be nonzero")
        return self


class TypeText(Input):
    action: Literal["type_text"]
    target: RefTarget | FocusedTarget
    text: str = Field(max_length=65_536)
    interval_ms: int = Field(default=0, ge=0, le=10_000)
    replace: bool = False


class KeyPress(Input):
    action: Literal["key_press"]
    target: FocusedTarget
    key: str = Field(min_length=1, max_length=64)
    presses: int = Field(default=1, ge=1, le=1_000)
    interval_ms: int = Field(default=0, ge=0, le=10_000)


class Hotkey(Input):
    action: Literal["hotkey"]
    target: FocusedTarget
    keys: list[Annotated[str, Field(min_length=1, max_length=64)]] = Field(min_length=1, max_length=32)


class HoldKey(Input):
    action: Literal["hold_key"]
    target: FocusedTarget
    key: str = Field(min_length=1, max_length=64)
    duration_ms: int = Field(ge=1, le=120_000)


class ClipboardText(Input):
    media_type: Literal["text/plain"] = "text/plain"
    encoding: Literal["utf8"] = "utf8"
    data: str = Field(max_length=65_536)
    decoded_bytes: int = Field(ge=0, le=67_108_864)

    @model_validator(mode="after")
    def valid_size(self):
        if len(self.data.encode("utf-8")) != self.decoded_bytes:
            raise ValueError("decoded_bytes must equal the UTF-8 byte length")
        return self


class ClipboardPaste(Input):
    action: Literal["clipboard_write_and_paste"]
    target: FocusedTarget
    content: ClipboardText


class SemanticAction(Input):
    action: Literal["press", "focus", "select", "expand", "collapse", "invoke"]
    target: RefTarget


class SetText(Input):
    action: Literal["set_text"]
    target: RefTarget
    text: str = Field(max_length=65_536)


class SetValue(Input):
    action: Literal["set_value"]
    target: RefTarget
    value: str | bool | int | float | None


class Increment(Input):
    action: Literal["increment", "decrement"]
    target: RefTarget
    amount: int = Field(default=1, ge=1, le=10_000)


Action = Annotated[
    Click | Move | MouseDown | MouseUp | Drag | Scroll | ScrollDelta | TypeText | KeyPress
    | Hotkey | HoldKey | ClipboardPaste | SemanticAction | SetText | SetValue | Increment,
    Field(discriminator="action"),
]
