# SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
# SPDX-License-Identifier: Apache-2.0

"""Local inspection of retained screenshots without desktop mutations."""
from __future__ import annotations

import base64
from io import BytesIO
from typing import Annotated

from PIL import Image
from pydantic import Field
from pydantic_ai import ModelRetry

from .interaction import grid_unit


def select_artifact(observation, index: int | None) -> tuple[int, str]:
    """One of an observation's images, in the order they were shown. An action batch
    can return several; by default use the last, which shows the latest state."""
    count = len(observation.artifacts)
    chosen = count - 1 if index is None else index
    if not 0 <= chosen < count:
        raise ModelRetry(f'artifact_index must be between 0 and {count - 1}: this observation has '
                         f'{count} image(s), numbered in the order they were shown.')
    return chosen, observation.artifacts[chosen]


def visual_tools(observations, coordinate_scale=None):
    """Screenshot tools for computer_use steps. With coordinate_scale N, the model gives and reads
    crop regions on the 0..N grid of the original screenshot instead of in pixels."""
    def source(identifier):
        observation = next((o for o in observations if o.id == identifier), None)
        if observation is None or not observation.artifacts:
            raise ModelRetry('Use an observation ID containing a saved screenshot.')
        return observation

    async def zoom_screenshot(
        observation_id: str,
        x: Annotated[float, Field(ge=0)], y: Annotated[float, Field(ge=0)],
        width: Annotated[float, Field(gt=0)], height: Annotated[float, Field(gt=0)],
        output_width: Annotated[int, Field(ge=1, le=2048)] = 1024,
        artifact_index: Annotated[int, Field(ge=0)] | None = None,
    ) -> dict:
        """Crop/enlarge an original saved screenshot locally; never capture or change the desktop.

        x/y/width/height use ORIGINAL screenshot pixels. Returned crop pixels must
        be mapped through coordinate_mapping before computer_action; the original
        state still requires freshness validation. Zooms cannot be zoomed again.
        artifact_index picks one image when the observation has several; default: the last.
        """
        observation = source(observation_id)
        if observation.tool == 'zoom_screenshot':
            raise ModelRetry('Crop the original screenshot observation, not an existing zoom.')
        index, path = select_artifact(observation, artifact_index)
        grid = (x, y, width, height)
        with Image.open(path) as image:
            original_width, original_height = image.size
            if coordinate_scale is not None:
                unit = grid_unit(coordinate_scale, x, y, width, height)
                sx, sy = original_width / unit, original_height / unit
                x, y = round(x * sx), round(y * sy)
                width, height = max(1, round(width * sx)), max(1, round(height * sy))
                # Rounding can overshoot the edge by a pixel; a region inside the grid stays in bounds.
                if x + width == original_width + 1:
                    width -= 1
                if y + height == original_height + 1:
                    height -= 1
            x, y, width, height = round(x), round(y), round(width), round(height)
            if x + width > original_width or y + height > original_height:
                raise ModelRetry(f'Crop exceeds the original {original_width}x{original_height} screenshot. Correct its bounds.')
            output_height = max(1, round(height * output_width / width))
            if output_height > 2048:
                raise ModelRetry('Zoom height would exceed 2048 pixels; reduce output_width or select a wider region.')
            crop = image.crop((x, y, x+width, y+height)).resize((output_width, output_height), Image.Resampling.LANCZOS)
            buffer = BytesIO()
            crop.save(buffer, format='PNG')
        if coordinate_scale is not None:
            unit = grid_unit(coordinate_scale, *grid)
            gx, gy, gw, gh = (value * coordinate_scale / unit for value in grid)
            return {'source_observation': observation_id, 'source_artifact_index': index,
                    'coordinate_mapping': {'origin_x': gx, 'origin_y': gy,
                                           'grid_units_per_crop_unit_x': gw / coordinate_scale,
                                           'grid_units_per_crop_unit_y': gh / coordinate_scale},
                    'note': (f'Points in this crop are on its own 0-{coordinate_scale} grid. Original grid '
                             'x = origin_x + crop_x * grid_units_per_crop_unit_x; y likewise. This is '
                             'retained evidence, not a fresh state.'),
                    'screenshot': base64.b64encode(buffer.getvalue()).decode('ascii')}
        return {'source_observation': observation_id, 'source_artifact_index': index,
                'original_size': {'width': original_width, 'height': original_height},
                'coordinate_mapping': {'origin_x': x, 'origin_y': y,
                                       'original_pixels_per_crop_pixel_x': width/output_width,
                                       'original_pixels_per_crop_pixel_y': height/output_height},
                'note': 'Original screenshot x = origin_x + crop_x * original_pixels_per_crop_pixel_x; y likewise. This is retained evidence, not a fresh state.',
                'screenshot': base64.b64encode(buffer.getvalue()).decode('ascii')}

    return [zoom_screenshot]
