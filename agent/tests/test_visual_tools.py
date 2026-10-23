# SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
# SPDX-License-Identifier: Apache-2.0

import base64
from io import BytesIO
from pathlib import Path
import tempfile
import unittest

from PIL import Image
from pydantic_ai import ModelRetry

from nemocua_agent.executor import Observation
from nemocua_agent.visual_tools import visual_tools


class VisualToolsTests(unittest.IsolatedAsyncioTestCase):
    def setUp(self):
        self.temp = tempfile.TemporaryDirectory()
        self.addCleanup(self.temp.cleanup)
        self.path = Path(self.temp.name) / 'screen.png'
        Image.new('RGB', (200, 100), 'red').save(self.path)
        self.observation = Observation('obs-1', 'computer', 'call-1', {}, [str(self.path)])
        self.observations = [self.observation]
        self.zoom, = visual_tools(self.observations)

    async def test_zoom_is_local_and_maps_back_to_original(self):
        result = await self.zoom('obs-1', 20, 10, 40, 30, 80)
        image = Image.open(BytesIO(base64.b64decode(result['screenshot'])))
        self.assertEqual(image.size, (80, 60))
        self.assertEqual(result['source_observation'], 'obs-1')
        self.assertEqual(result['coordinate_mapping'], {'origin_x':20, 'origin_y':10,
            'original_pixels_per_crop_pixel_x':.5, 'original_pixels_per_crop_pixel_y':.5})

    async def test_grid_zoom_reads_and_maps_on_the_grid(self):
        zoom, = visual_tools(self.observations, 1000)
        result = await zoom('obs-1', 100, 100, 200, 300, 80)  # pixels 20,10 40x30 of the 200x100 image
        image = Image.open(BytesIO(base64.b64decode(result['screenshot'])))
        self.assertEqual(image.size, (80, 60))
        self.assertEqual(result['coordinate_mapping'], {'origin_x': 100, 'origin_y': 100,
            'grid_units_per_crop_unit_x': .2, 'grid_units_per_crop_unit_y': .3})
        full = await zoom('obs-1', 0, 0, 1000, 1000, 100)
        self.assertEqual(Image.open(BytesIO(base64.b64decode(full['screenshot']))).size, (100, 50))

    async def test_grid_zoom_reads_fractions_too(self):
        zoom, = visual_tools(self.observations, 1000)
        result = await zoom('obs-1', 0.1, 0.1, 0.2, 0.3, 80)  # the same 20,10 40x30 pixel crop
        self.assertEqual(Image.open(BytesIO(base64.b64decode(result['screenshot']))).size, (80, 60))
        self.assertEqual(result['coordinate_mapping']['origin_x'], 100)

    async def test_zoom_bounds_missing_source_and_oversize(self):
        for args in [('missing',0,0,10,10,100), ('obs-1',190,0,20,10,100), ('obs-1',0,0,1,100,2048)]:
            with self.assertRaises(ModelRetry): await self.zoom(*args)

    async def test_nested_zoom_rejected(self):
        self.observation.tool = 'zoom_screenshot'
        with self.assertRaises(ModelRetry): await self.zoom('obs-1',0,0,10,10)

    async def test_batch_images_are_selected_by_index_and_default_to_latest(self):
        # An action batch can return several images; the last shows the latest state.
        later = Path(self.temp.name) / 'later.png'
        Image.new('RGB', (300, 150), 'blue').save(later)
        self.observation.artifacts.append(str(later))
        latest = await self.zoom('obs-1', 0, 0, 10, 10)
        first = await self.zoom('obs-1', 0, 0, 10, 10, artifact_index=0)
        self.assertEqual((latest['source_artifact_index'], latest['original_size']['width']), (1, 300))
        self.assertEqual((first['source_artifact_index'], first['original_size']['width']), (0, 200))
        with self.assertRaisesRegex(ModelRetry, 'between 0 and 1'):
            await self.zoom('obs-1', 0, 0, 10, 10, artifact_index=2)
