# SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
# SPDX-License-Identifier: Apache-2.0

"""Computer Interaction v1 tools, including retained image materialization."""

from __future__ import annotations

import base64
import hashlib
from typing import Annotated, Literal
from urllib.parse import quote

import httpx2
from pydantic import Field
from pydantic_ai import ModelRetry

from .clients import ServiceError, required
from .interaction_models import Action, join_split_chords


def grid_unit(scale: int, *values: float) -> float:
    """The unit a grid model's numbers are in. Nemotron VL answers on its 0-1000 grid, but with
    decimal fields often as fractions of 1 (Minimise at the top right as 0.94, 0.04): when every
    value is at most 1 they are fractions. Only a point within 1/scale of the top-left corner is
    ambiguous, and nothing is clicked there on purpose."""
    return 1.0 if scale > 1 and all(0 <= value <= 1 for value in values) else scale


class ComputerInteraction:
    def __init__(self, clients):
        self.clients = clients
        # Screenshot size per state, for models that point on a fixed grid (coordinate_scale).
        self.geometry: dict[str, tuple[int, int]] = {}

    @property
    def coordinate_scale(self) -> int | None:
        try:
            return self.clients.settings.model_for("computer_use").coordinate_scale
        except Exception:
            return None

    def _remember_geometry(self, data) -> None:
        state = data.get("state") if isinstance(data, dict) else None
        if not isinstance(state, dict):
            return
        state_id = (state.get("header") or {}).get("state_id")
        geometry = state.get("geometry") or {}
        width, height = geometry.get("image_width_px"), geometry.get("image_height_px")
        if isinstance(state_id, str) and type(width) is int and type(height) is int:
            self.geometry[state_id] = (width, height)
            if len(self.geometry) > 256:
                del self.geometry[next(iter(self.geometry))]

    def _to_pixels(self, state_id: str, actions: list[dict]) -> list[dict]:
        """Grid points (0..coordinate_scale) of the state's screenshot as capture pixels."""
        scale = self.coordinate_scale
        if scale is None:
            return actions
        # Only screenshot points need converting: ref, focused and desktop_px targets pass as they are,
        # including on accessibility snapshot states, which carry no screenshot size.
        def on_grid(target):
            return isinstance(target, dict) and any(
                isinstance(target.get(kind), dict) and target[kind].get("space") == "capture_px"
                for kind in ("point", "region"))
        if not any(on_grid(action.get(key)) for action in actions for key in ("target", "from", "to")):
            return actions
        if state_id not in self.geometry:
            # Accessibility states have no screenshot; their element bounds are desktop pixels.
            raise ModelRetry(f"capture_px points are read on the 0-{scale} grid of a computer screenshot's "
                             "state, and this state has none. To act on an element from an accessibility "
                             "snapshot, act on its ref or click its bounds with desktop_px (bounds are "
                             "desktop pixels); otherwise use the state_id of a computer screenshot.")
        width, height = self.geometry[state_id]

        def convert(target):
            if not isinstance(target, dict):
                return target
            for kind in ("point", "region"):
                spec = target.get(kind)
                if isinstance(spec, dict) and spec.get("space") == "capture_px":
                    spec = dict(spec)
                    unit = grid_unit(scale, spec["x"], spec["y"], *(
                        (spec["width"], spec["height"]) if kind == "region" else ()))
                    spec["x"] = min(round(spec["x"] * width / unit), width - 1)
                    spec["y"] = min(round(spec["y"] * height / unit), height - 1)
                    if kind == "region":
                        spec["width"] = max(1, round(spec["width"] * width / unit))
                        spec["height"] = max(1, round(spec["height"] * height / unit))
                    target = {**target, kind: spec}
            return target

        return [{**action, **{key: convert(action[key]) for key in ("target", "from", "to") if key in action}}
                for action in actions]

    async def _image(self, payload: dict) -> str:
        if payload.get("media_type") != "image/png":
            raise ServiceError("unsupported_screenshot_format")
        size = payload.get("decoded_bytes")
        if type(size) is not int or not 0 < size <= 96 * 1024 * 1024:
            raise ServiceError("invalid_screenshot_size")
        if payload.get("disposition") == "inline":
            try:
                raw = base64.b64decode(payload["base64"], validate=True)
            except (KeyError, TypeError, ValueError):
                raise ServiceError("invalid_screenshot") from None
        elif payload.get("disposition") == "artifact":
            artifact_id = payload.get("artifact_id")
            if not isinstance(artifact_id, str) or not artifact_id:
                raise ServiceError("invalid_screenshot_artifact")
            # Fetch only from the configured authenticated service, never a response URL.
            url = self.clients.settings.services.computer_use_url
            try:
                async with self.clients.http.stream(
                    "GET", url + "/artifacts/" + quote(artifact_id, safe="")
                ) as response:
                    if response.status_code != 200:
                        raise ServiceError(f"service_http_{response.status_code}")
                    chunks = bytearray()
                    async for chunk in response.aiter_bytes():
                        chunks.extend(chunk)
                        if len(chunks) > size:
                            raise ServiceError("invalid_screenshot_size")
                    raw = bytes(chunks)
            except httpx2.HTTPError:
                raise ServiceError("screenshot_artifact_failed") from None
        else:
            raise ServiceError("invalid_screenshot")
        if (len(raw) != size or hashlib.sha256(raw).hexdigest() != payload.get("sha256")
                or not raw.startswith(b"\x89PNG\r\n\x1a\n")):
            raise ServiceError("invalid_screenshot")
        return base64.b64encode(raw).decode("ascii")

    async def _materialize(self, value):
        if isinstance(value, list):
            return [await self._materialize(item) for item in value]
        if not isinstance(value, dict):
            return value
        result = {}
        for key, item in value.items():
            if key == "image" and isinstance(item, dict):
                result[key] = {k: v for k, v in item.items() if k != "base64"}
                try:
                    result["screenshot"] = await self._image(item)
                except ServiceError as error:
                    # Preserve action execution/verification facts even if evidence expired.
                    result["observation_error"] = error.code
            else:
                result[key] = await self._materialize(item)
        return result

    async def _request(self, method, route, *, data=None, params=None, mutating=False):
        envelope = await self.clients.request(
            "computer", method, route, data=data, params=params, mutating=mutating,
            interaction_errors=True,
        )
        if envelope.get("ok") is not True or not isinstance(envelope.get("data"), dict):
            raise ServiceError("invalid_interaction_response", uncertain=mutating)
        self._remember_geometry(envelope["data"])
        return await self._materialize(envelope)

    async def computer(
        self,
        action: Literal["screenshot", "screen", "capabilities"] = "screenshot",
        root_id: str | None = None,
        display_id: str | None = None,
    ) -> dict:
        """Observe the desktop. Screenshot returns data.state.header.state_id and geometry.

        Use that state_id with computer_action; choose capture_px for screenshot pixels
        or desktop_px for absolute desktop coordinates. root_id and display_id are exclusive.
        A window/root capture is needed for focused keyboard input. Discover roots with
        accessibility. Refresh observations after actions or expired-state errors.
        """
        if root_id and display_id:
            raise ModelRetry("Supply root_id or display_id, not both")
        routes = {"screenshot": "/screenshot/", "screen": "/screenshot/screen",
                  "capabilities": "/screenshot/capabilities"}
        if action not in routes:
            raise ModelRetry("Unknown computer observation")
        params = {k: v for k, v in {"root_id": root_id, "display_id": display_id}.items()
                  if v is not None} if action == "screenshot" else None
        return await self._request("GET", routes[action], params=params)

    async def computer_action(
        self,
        state_id: str,
        actions: Annotated[list[Action], Field(min_length=1, max_length=20)],
        idempotency_key: str | None = None,
        deadline_ms: Annotated[int, Field(ge=100, le=120_000)] = 30_000,
    ) -> dict:
        """Execute explicit actions against an observed state, all in one lane.

        Each action is an object, e.g. {"action":"click","target":{"point":
        {"space":"capture_px","x":30,"y":14}}}. Visual targets are
        {"point":{space,x,y}}, {"region":{space,x,y,width,height}} or
        {"focused":true} (keyboard); semantic targets are {"ref":...} from a
        retained accessibility snapshot. Never mix lanes in a batch. Click count 1/2/3 selects single/double/triple click. hold_key is a
        bounded press/release; mouse_down/up must balance within the same batch.
        Inspect every result's execution, verification, cleanup and successor.
        HTTP success is not proof of action success. Use final_successor_state_id
        for the next action only with its returned evidence, or observe again.
        Never blindly repeat an uncertain action. An explicit idempotency_key must
        be reused only with the identical request, never for a different action.
        """
        required(state_id=state_id, actions=actions)
        actions = join_split_chords(actions)
        data = {"state_id": state_id,
                "actions": self._to_pixels(state_id, [a.model_dump(by_alias=True) for a in actions]),
                "deadline_ms": deadline_ms}
        if idempotency_key is not None:
            data["idempotency_key"] = idempotency_key
        return await self._request("POST", "/actions", data=data, mutating=True)

    async def accessibility(
        self,
        command: Literal["roots", "windows", "capabilities", "snapshot", "search",
                         "expand", "inspect", "read_text"],
        state_id: str | None = None,
        ref: str | None = None,
        root_id: str | None = None,
        scope: Literal["active_window", "root", "desktop"] = "active_window",
        view: Literal["actionable", "tree"] = "actionable",
        query: str | None = None,
        limit: Annotated[int, Field(ge=1, le=200)] = 100,
        depth: Annotated[int, Field(ge=1, le=100)] = 1,
        fields: list[Literal["name", "description", "role", "value", "text", "states",
                             "actions", "bounds", "children", "selection", "focus"]] | None = None,
        cursor: str | None = None,
        refresh: bool = False,
        offset: Annotated[int, Field(ge=0)] = 0,
        length: Annotated[int, Field(ge=1, le=65_536)] = 4096,
        source: Literal["snapshot", "live"] = "snapshot",
    ) -> dict:
        """Discover windows/roots and inspect retained accessibility evidence.

        snapshot returns data.state.header.state_id and nodes with refs/actions.
        Use these refs with computer_action on that semantic state. search requires
        query; expand/inspect/read_text require ref; inspect also requires fields.
        Pagination uses cursor. Refreshed reads can return a new result_state_id.
        Protected or unsupported fields are not evidence that a value is absent.
        """
        if command in ("roots", "windows", "capabilities"):
            params = {"limit": limit} if command != "capabilities" else {}
            if query is not None and command != "capabilities":
                params["query"] = query
            return await self._request("GET", "/accessibility/" + command, params=params)
        if command == "snapshot":
            if root_id is not None:
                scope = "root"
            scope_data = {"type": scope}
            if scope == "root":
                scope_data.update(required(root_id=root_id))
            data = {"scope": scope_data, "view": view, "retain": True, "max_nodes": limit}
            if query is not None:
                data["query"] = query
        else:
            data = required(state_id=state_id)
            if command == "search":
                data.update(required(query=query), limit=limit)
            elif command in ("expand", "inspect", "read_text"):
                data.update(required(ref=ref))
                if command == "expand":
                    data.update(depth=depth, max_nodes=limit, refresh=refresh)
                elif command == "inspect":
                    data.update(required(fields=fields), refresh=refresh)
                else:
                    data.update(offset=offset, length=length, source=source)
            else:
                raise ModelRetry("Unknown accessibility command")
            if cursor is not None and command in ("search", "expand"):
                data["cursor"] = cursor
        route = "read-text" if command == "read_text" else command
        return await self._request("POST", "/accessibility/" + route, data=data)
